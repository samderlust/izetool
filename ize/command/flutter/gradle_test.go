package flutter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const groovyGradle = `plugins {
    id "com.android.application"
}

android {
    namespace "com.example.app"

    buildTypes {
        release {
            signingConfig signingConfigs.debug
        }
    }
}
`

const ktsGradle = `plugins {
    id("com.android.application")
}

android {
    namespace = "com.example.app"

    buildTypes {
        release {
            signingConfig = signingConfigs.getByName("debug")
        }
    }
}
`

func TestPatchGradle(t *testing.T) {
	for name, tc := range map[string]struct {
		src  string
		kts  bool
		want []string
	}{
		"groovy": {groovyGradle, false, []string{
			"def keystorePropertiesFile = rootProject.file('key.properties')\n",
			"    signingConfigs {\n        release {\n            keyAlias keystoreProperties['keyAlias']",
			"signingConfig signingConfigs.release",
		}},
		"kts": {ktsGradle, true, []string{
			`val keystorePropertiesFile = rootProject.file("key.properties")`,
			"    signingConfigs {\n        create(\"release\") {",
			`signingConfig = signingConfigs.getByName("release")`,
		}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := patchGradle(tc.src, tc.kts)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("patched file is missing %q:\n%s", w, got)
				}
			}
			if strings.Contains(got, "signingConfigs.debug") || strings.Contains(got, `getByName("debug")`) {
				t.Errorf("debug signing config is still used:\n%s", got)
			}
			if strings.Index(got, "keystorePropertiesFile") > strings.Index(got, "android {") {
				t.Errorf("properties block must come before android {}:\n%s", got)
			}

			again, err := patchGradle(got, tc.kts)
			if err != nil {
				t.Fatal(err)
			}
			if again != got {
				t.Errorf("second patch changed the file again:\n%s", again)
			}
		})
	}
}

func TestPatchGradleMissingAnchors(t *testing.T) {
	if _, err := patchGradle("plugins {}\n", false); err == nil {
		t.Fatal("want error when android {} is missing")
	}
	noDebug := strings.Replace(groovyGradle, "signingConfig signingConfigs.debug", "", 1)
	if _, err := patchGradle(noDebug, false); err == nil {
		t.Fatal("want error when the release signingConfig line is missing")
	}
}

func TestPatchGradleFileKeepsContentOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "build.gradle")
	orig := "plugins {}\n"
	if err := os.WriteFile(path, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := patchGradleFile(path, false); err == nil {
		t.Fatal("want error")
	}
	if got, _ := os.ReadFile(path); string(got) != orig {
		t.Fatalf("file changed after a failed patch: %q", got)
	}
}
