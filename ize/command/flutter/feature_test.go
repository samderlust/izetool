package flutter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateFeatureFolders(t *testing.T) {
	root := t.TempDir()
	if err := createFeatureFolders(root, "user_profile"); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{
		"domain/user_profile.dart",
		"domain/user_profile_facade.dart",
		"presentation/user_profile_screen.dart",
		"application/user_profile_providers.dart",
		"infrastructure/user_profile_repo.dart",
	} {
		if _, err := os.Stat(filepath.Join(root, "lib", "features", "user_profile", rel)); err != nil {
			t.Error(err)
		}
	}
}

func TestCreateFeatureFoldersRejectsBadNames(t *testing.T) {
	for _, name := range []string{"", "../evil", "UserProfile", "a/b", "1abc"} {
		if err := createFeatureFolders(t.TempDir(), name); err == nil {
			t.Errorf("name %q was accepted", name)
		}
	}
}
