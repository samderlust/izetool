package scaffold

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

// SourceRemote marks a template fetched from a git repository.
const SourceRemote = "remote"

// Log receives progress messages such as "fetching ...".
var Log io.Writer = os.Stderr

// Remote is a template in a git repository.
type Remote struct {
	URL string
	// Subdir is the slash-separated template folder inside the
	// repository; "" is the repository root.
	Subdir string
	// Ref is a branch, tag or commit; "" is the default branch.
	Ref string
}

var shorthands = []struct{ prefix, base string }{
	{"gh:", "https://github.com/"},
	{"gl:", "https://gitlab.com/"},
}

var urlPrefixes = []string{"https://", "http://", "ssh://", "git://", "file://", "git@"}

// IsRemote reports whether s names a git template rather than a local one.
func IsRemote(s string) bool {
	for _, sh := range shorthands {
		if strings.HasPrefix(s, sh.prefix) {
			return true
		}
	}
	for _, p := range urlPrefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// ParseRemote parses
//
//	gh:owner/repo[/path/to/template][@ref]
//	gl:owner/repo[/path/to/template][@ref]
//	<git url>[//path/to/template][@ref]
func ParseRemote(s string) (Remote, error) {
	var r Remote
	for _, sh := range shorthands {
		rest, ok := strings.CutPrefix(s, sh.prefix)
		if !ok {
			continue
		}
		if i := strings.Index(rest, "@"); i >= 0 {
			rest, r.Ref = rest[:i], rest[i+1:]
		}
		parts := strings.Split(strings.Trim(rest, "/"), "/")
		if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
			return r, fmt.Errorf("%q: expected %sowner/repo[/path][@ref]", s, sh.prefix)
		}
		r.URL = sh.base + parts[0] + "/" + strings.TrimSuffix(parts[1], ".git") + ".git"
		r.Subdir = strings.Join(parts[2:], "/")
		return r, r.validate(s)
	}

	if !IsRemote(s) {
		return r, fmt.Errorf("%q is not a git template reference", s)
	}

	// Everything after the host is the path; a ref and a subdir can only
	// appear there.
	pathStart := 0
	if i := strings.Index(s, "://"); i >= 0 {
		pathStart = i + 3
		if j := strings.Index(s[pathStart:], "/"); j >= 0 {
			pathStart += j
		} else {
			pathStart = len(s)
		}
	} else if i := strings.Index(s, ":"); i >= 0 { // scp-like git@host:path
		pathStart = i + 1
	}

	rest := s
	if i := strings.Index(s[pathStart:], "@"); i >= 0 {
		rest, r.Ref = s[:pathStart+i], s[pathStart+i+1:]
	}
	r.URL = rest
	if i := strings.Index(rest[pathStart:], "//"); i >= 0 {
		r.URL = rest[:pathStart+i]
		r.Subdir = strings.Trim(rest[pathStart+i+2:], "/")
	}
	return r, r.validate(s)
}

func (r *Remote) validate(orig string) error {
	if r.URL == "" || strings.HasPrefix(r.URL, "-") {
		return fmt.Errorf("%q: invalid repository URL", orig)
	}
	if strings.HasPrefix(r.Ref, "-") || strings.ContainsAny(r.Ref, " \t\n") {
		return fmt.Errorf("%q: invalid ref %q", orig, r.Ref)
	}
	if r.Subdir != "" {
		c := path.Clean(r.Subdir)
		if !filepath.IsLocal(filepath.FromSlash(c)) {
			return fmt.Errorf("%q: path %q must stay inside the repository", orig, r.Subdir)
		}
		r.Subdir = c
	}
	return nil
}

// String returns the reference in URL form.
func (r Remote) String() string {
	s := r.URL
	if r.Subdir != "" {
		s += "//" + r.Subdir
	}
	if r.Ref != "" {
		s += "@" + r.Ref
	}
	return s
}

// Name is the template name implied by the reference: the last folder of
// Subdir, or the repository name.
func (r Remote) Name() string {
	if r.Subdir != "" {
		return path.Base(r.Subdir)
	}
	s := strings.TrimRight(r.URL, "/")
	if i := strings.LastIndexAny(s, "/:"); i >= 0 {
		s = s[i+1:]
	}
	return strings.TrimSuffix(s, ".git")
}

// CacheDir returns where fetched repositories are kept: $IZE_CACHE_DIR, or
// ize/repos in the user cache folder.
func CacheDir() (string, error) {
	if d := os.Getenv("IZE_CACHE_DIR"); d != "" {
		return d, nil
	}
	d, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find cache folder: %w", err)
	}
	return filepath.Join(d, "ize", "repos"), nil
}

// Fetch makes a shallow copy of r in cacheRoot and returns the template
// folder. Each repository and ref gets its own cache entry; if updating an
// existing entry fails (for example offline), the cached copy is used.
func Fetch(r Remote, cacheRoot string) (string, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return "", errors.New("git is needed for remote templates: install git and put it on PATH")
	}
	sum := sha256.Sum256([]byte(r.URL + "\x00" + r.Ref))
	repo := filepath.Join(cacheRoot, hex.EncodeToString(sum[:8]))

	_, err := os.Stat(filepath.Join(repo, ".git"))
	cached := err == nil
	if !cached {
		if err := os.RemoveAll(repo); err != nil {
			return "", err
		}
		if err := os.MkdirAll(repo, 0o755); err != nil {
			return "", fmt.Errorf("create %s: %w", repo, err)
		}
		if err := git(repo, "init", "-q"); err != nil {
			return "", err
		}
		if err := git(repo, "remote", "add", "origin", r.URL); err != nil {
			return "", err
		}
	}

	ref := r.Ref
	if ref == "" {
		ref = "HEAD"
	}
	fmt.Fprintf(Log, "fetching %s\n", r)
	if err := git(repo, "fetch", "-q", "--depth", "1", "origin", ref); err != nil {
		if !cached {
			_ = os.RemoveAll(repo)
			return "", fmt.Errorf("fetch %s: %w%s", r, err, accessHint(err))
		}
		fmt.Fprintf(Log, "warning: could not update %s, using the cached copy\n", r)
	} else {
		if err := git(repo, "checkout", "-q", "--force", "--detach", "FETCH_HEAD"); err != nil {
			return "", err
		}
		if err := git(repo, "clean", "-q", "-ffdx"); err != nil {
			return "", err
		}
	}

	dir := filepath.Join(repo, filepath.FromSlash(r.Subdir))
	if _, err := os.Stat(dir); err != nil {
		return "", fmt.Errorf("%s: %q not found in the repository", r, r.Subdir)
	}
	return dir, nil
}

// accessHint explains git's messages for a repository that does not exist
// or needs credentials, which hosts like GitHub cannot tell apart.
func accessHint(err error) string {
	msg := err.Error()
	for _, s := range []string{"terminal prompts disabled", "could not read Username", "Repository not found", "Permission denied (publickey)", "Authentication failed"} {
		if strings.Contains(msg, s) {
			return "\n\nThe repository does not exist or is private. Check the name; for a private " +
				"repository use an SSH URL (git@github.com:owner/repo.git) or set up a git credential helper."
		}
	}
	return ""
}

func git(dir string, args ...string) error {
	cmd := exec.Command("git", append([]string{"-c", "advice.detachedHead=false"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",                      // fail instead of hanging on a password prompt
		"GIT_ALLOW_PROTOCOL=file:git:http:https:ssh", // no ext:: or other command transports
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %s: %w\n%s", args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}

func findRemote(name string) (*Template, error) {
	r, err := ParseRemote(name)
	if err != nil {
		return nil, err
	}
	root, err := CacheDir()
	if err != nil {
		return nil, err
	}
	dir, err := Fetch(r, root)
	if err != nil {
		return nil, err
	}
	t, err := templateAt(dir, SourceRemote)
	if err != nil {
		return nil, err
	}
	t.Name, t.Origin = r.Name(), r.String()
	return t, nil
}
