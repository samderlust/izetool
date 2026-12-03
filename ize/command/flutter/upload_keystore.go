package flutter

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/samderlust/izetool/ize/utils"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const (
	keystoreFlag   = "keystore"
	keyAlias       = "upload"
	passwordEnv    = "IZE_KEYSTORE_PASSWORD"
	minPasswordLen = 6
	maxAttempts    = 3
)

// UploadKeystore creates an upload keystore and wires it into the Android
// build.
func UploadKeystore() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "uploadkeystore",
		Short: "create upload keystore for android",
		Long: `Create an Android upload keystore (unless it already exists), write
android/key.properties and configure release signing in
android/app/build.gradle or build.gradle.kts. Run it from the root of a
Flutter project.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			keystoreArg, _ := cmd.Flags().GetString(keystoreFlag)
			keystorePath, err := expandHome(keystoreArg)
			if err != nil {
				return err
			}

			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}
			androidDir := filepath.Join(cwd, "android")
			gradlePath, kts, err := findAppGradle(androidDir)
			if err != nil {
				return err
			}

			var password string
			switch _, statErr := os.Stat(keystorePath); {
			case statErr == nil:
				utils.LogDone(fmt.Sprintf("keystore already exists at %s, skip creating (alias %q is assumed)", keystorePath, keyAlias))
				if password, err = readPassword("Enter the password of your keystore: "); err != nil {
					return err
				}
			case errors.Is(statErr, fs.ErrNotExist):
				if password, err = promptNewPassword(); err != nil {
					return err
				}
				dname, err := promptDName(bufio.NewReader(os.Stdin), os.Stdout)
				if err != nil {
					return err
				}
				if err := createKeystore(keystorePath, password, dname); err != nil {
					return err
				}
				utils.LogDone("keystore created at " + keystorePath)
			default:
				return fmt.Errorf("check keystore %s: %w", keystorePath, statErr)
			}

			if err := writeKeyProperties(androidDir, password, keystorePath); err != nil {
				return err
			}
			utils.LogDone("android/key.properties created")

			if err := ensureGitignored(androidDir, "key.properties"); err != nil {
				return err
			}

			return utils.TaskWrapper(
				"Configure release signing in "+filepath.Base(gradlePath),
				func() error { return patchGradleFile(gradlePath, kts) },
			)
		},
	}
	cmd.Flags().StringP(keystoreFlag, "s", "~/upload-keystore.jks", "where to store the keystore")
	return cmd
}

// expandHome turns "~" or "~/x" into a path in the home directory and makes
// the result absolute.
func expandHome(p string) (string, error) {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find home directory: %w", err)
		}
		p = filepath.Join(home, strings.TrimPrefix(p, "~"))
	}
	return filepath.Abs(p)
}

func findAppGradle(androidDir string) (path string, kts bool, err error) {
	for _, c := range []struct {
		name string
		kts  bool
	}{{"build.gradle.kts", true}, {"build.gradle", false}} {
		p := filepath.Join(androidDir, "app", c.name)
		if _, err := os.Stat(p); err == nil {
			return p, c.kts, nil
		}
	}
	return "", false, errors.New("android/app/build.gradle(.kts) not found: run this from the root of a Flutter project")
}

func readPassword(prompt string) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", errors.New("reading a password needs an interactive terminal")
	}
	fmt.Print(prompt)
	b, err := term.ReadPassword(fd)
	fmt.Println()
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	return string(b), nil
}

func promptNewPassword() (string, error) {
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		p1, err := readPassword("Enter a new keystore password: ")
		if err != nil {
			return "", err
		}
		if len(p1) < minPasswordLen {
			fmt.Printf("Password must have at least %d characters\n", minPasswordLen)
			continue
		}
		p2, err := readPassword("Re-enter the password: ")
		if err != nil {
			return "", err
		}
		if p1 != p2 {
			fmt.Println("Passwords don't match")
			continue
		}
		return p1, nil
	}
	return "", errors.New("too many failed attempts, try again later")
}

var dnFields = []struct{ key, prompt string }{
	{"CN", "Your name"},
	{"OU", "Organizational unit"},
	{"O", "Organization"},
	{"L", "City or locality"},
	{"S", "State or province"},
	{"C", "Two-letter country code"},
}

func promptDName(in *bufio.Reader, out io.Writer) (string, error) {
	values := make([]string, len(dnFields))
	for i, f := range dnFields {
		fmt.Fprintf(out, "%s: ", f.prompt)
		line, err := in.ReadString('\n')
		if err != nil && (!errors.Is(err, io.EOF) || line == "") {
			return "", fmt.Errorf("read %s: %w", strings.ToLower(f.prompt), err)
		}
		values[i] = strings.TrimSpace(line)
	}
	return buildDName(values)
}

// buildDName builds an X.500 distinguished name from values ordered as
// dnFields. Empty values are left out; the name (CN) is required.
func buildDName(values []string) (string, error) {
	if len(values) == 0 || values[0] == "" {
		return "", errors.New("your name is required for the keystore certificate")
	}
	parts := make([]string, 0, len(dnFields))
	for i, v := range values {
		if i < len(dnFields) && v != "" {
			parts = append(parts, dnFields[i].key+"="+escapeDNValue(v))
		}
	}
	return strings.Join(parts, ", "), nil
}

func escapeDNValue(v string) string {
	var b strings.Builder
	for _, r := range v {
		if strings.ContainsRune(`,+"\<>;=`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func createKeystore(path, password, dname string) error {
	if _, err := exec.LookPath("keytool"); err != nil {
		return errors.New("keytool not found: install a JDK (or Android Studio) and put its bin folder on PATH")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}

	// The password goes through the environment so it never shows up in the
	// process list.
	c := exec.Command(
		"keytool", "-genkeypair", "-v",
		"-keystore", path,
		"-keyalg", "RSA",
		"-keysize", "2048",
		"-validity", "10000",
		"-alias", keyAlias,
		"-storepass:env", passwordEnv,
		"-keypass:env", passwordEnv,
		"-dname", dname,
	)
	c.Env = append(os.Environ(), passwordEnv+"="+password)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("keytool: %w", err)
	}
	return nil
}

func writeKeyProperties(androidDir, password, keystorePath string) error {
	esc := strings.NewReplacer(`\`, `\\`).Replace
	content := fmt.Sprintf(
		"storePassword=%s\nkeyPassword=%s\nkeyAlias=%s\nstoreFile=%s\n",
		esc(password), esc(password), keyAlias, esc(keystorePath),
	)
	path := filepath.Join(androidDir, "key.properties")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// ensureGitignored adds entry to dir/.gitignore unless it is already listed.
func ensureGitignored(dir, entry string) error {
	path := filepath.Join(dir, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read %s: %w", path, err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if l := strings.TrimSpace(line); l == entry || l == "/"+entry {
			return nil
		}
	}
	prefix := ""
	if len(data) > 0 && !strings.HasSuffix(string(data), "\n") {
		prefix = "\n"
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	if _, err := f.WriteString(prefix + entry + "\n"); err != nil {
		_ = f.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	return f.Close()
}
