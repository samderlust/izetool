package flutter

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type gradleDialect struct {
	propsMarker   string
	props         string
	signingMarker string
	signing       string
	debugConfig   string
	releaseConfig string
}

var groovyDialect = gradleDialect{
	propsMarker: "keystorePropertiesFile",
	props: `def keystoreProperties = new Properties()
def keystorePropertiesFile = rootProject.file('key.properties')
if (keystorePropertiesFile.exists()) {
    keystoreProperties.load(new FileInputStream(keystorePropertiesFile))
}
`,
	signingMarker: "keystoreProperties['keyAlias']",
	signing: `signingConfigs {
    release {
        keyAlias keystoreProperties['keyAlias']
        keyPassword keystoreProperties['keyPassword']
        storeFile keystoreProperties['storeFile'] ? file(keystoreProperties['storeFile']) : null
        storePassword keystoreProperties['storePassword']
    }
}
`,
	debugConfig:   "signingConfig signingConfigs.debug",
	releaseConfig: "signingConfig signingConfigs.release",
}

var ktsDialect = gradleDialect{
	propsMarker: "keystorePropertiesFile",
	props: `val keystoreProperties = java.util.Properties()
val keystorePropertiesFile = rootProject.file("key.properties")
if (keystorePropertiesFile.exists()) {
    keystoreProperties.load(java.io.FileInputStream(keystorePropertiesFile))
}
`,
	signingMarker: `keystoreProperties["keyAlias"]`,
	signing: `signingConfigs {
    create("release") {
        keyAlias = keystoreProperties["keyAlias"] as String
        keyPassword = keystoreProperties["keyPassword"] as String
        storeFile = keystoreProperties["storeFile"]?.let { file(it) }
        storePassword = keystoreProperties["storePassword"] as String
    }
}
`,
	debugConfig:   `signingConfig = signingConfigs.getByName("debug")`,
	releaseConfig: `signingConfig = signingConfigs.getByName("release")`,
}

// patchGradle adds release signing from key.properties to an app-level
// Gradle build file. It is idempotent: steps already applied are skipped.
func patchGradle(content string, kts bool) (string, error) {
	d := groovyDialect
	if kts {
		d = ktsDialect
	}

	var err error
	if !strings.Contains(content, d.propsMarker) {
		if content, err = insertBeforeLine(content, "android {", d.props+"\n"); err != nil {
			return "", err
		}
	}

	if !strings.Contains(content, d.signingMarker) {
		if content, err = insertBeforeLine(content, "buildTypes {", d.signing+"\n"); err != nil {
			return "", err
		}
	}

	if !strings.Contains(content, d.releaseConfig) {
		bt := strings.Index(content, "buildTypes {")
		i := strings.Index(content[bt:], d.debugConfig)
		if i < 0 {
			return "", fmt.Errorf("could not find %q in buildTypes: set the release signingConfig by hand", d.debugConfig)
		}
		i += bt
		content = content[:i] + d.releaseConfig + content[i+len(d.debugConfig):]
	}

	return content, nil
}

// insertBeforeLine inserts block before the line holding anchor, indenting
// each non-empty line of block like that line.
func insertBeforeLine(content, anchor, block string) (string, error) {
	idx := strings.Index(content, anchor)
	if idx < 0 {
		return "", fmt.Errorf("could not find %q in the Gradle file", anchor)
	}
	lineStart := strings.LastIndex(content[:idx], "\n") + 1
	indent := content[lineStart:idx]
	if strings.TrimSpace(indent) != "" {
		return "", fmt.Errorf("%q is not at the start of a line in the Gradle file", anchor)
	}

	var b strings.Builder
	for _, line := range strings.SplitAfter(block, "\n") {
		if strings.TrimSpace(line) != "" {
			b.WriteString(indent)
		}
		b.WriteString(line)
	}
	return content[:lineStart] + b.String() + content[lineStart:], nil
}

func patchGradleFile(path string, kts bool) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if len(data) == 0 {
		return errors.New(path + " is empty")
	}
	patched, err := patchGradle(string(data), kts)
	if err != nil {
		return err
	}
	if patched == string(data) {
		return nil
	}
	return os.WriteFile(path, []byte(patched), info.Mode().Perm())
}
