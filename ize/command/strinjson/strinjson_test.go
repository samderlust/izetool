package strinjson

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const dartSrc = `import 'package:flutter/material.dart';

class Home extends StatelessWidget {
  static const routeName = '/home';

  Widget build(BuildContext context) {
    return Column(children: [
      Text("Sign in", key: ValueKey('k')),
      Text('my_key_like', ), Text("Save changes"),
      Text("Hello $name"),
      Image.asset('assets/logo.png'),
      Text('Save Changes'), // a comment
      Text("Delete account"), Text("Delete Account"),
      log('debug output'),
    ]);
  }
}
`

func TestExtractStrings(t *testing.T) {
	got, err := extractStrings(strings.NewReader(dartSrc))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		// A skipped string on the same line must not hide the next one.
		"saveChanges":    "Save changes",
		"deleteAccount":  "Delete account",
		"deleteAccount2": "Delete Account",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestExtractStringsTruncatesKeys(t *testing.T) {
	got, err := extractStrings(strings.NewReader(`Text("This is a very long sentence that keeps going on")`))
	if err != nil {
		t.Fatal(err)
	}
	for k := range got {
		if len(k) > maxKeyLen {
			t.Fatalf("key %q is longer than %d", k, maxKeyLen)
		}
	}
}

func TestCollectDir(t *testing.T) {
	root := t.TempDir()
	write := func(rel, src string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("auth/login.dart", `Text("Sign in")`)
	write("user_profile/view.dart", `Text("Edit profile")`)
	write("notes.txt", `"Ignored"`)

	flat, err := collectDir(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"signIn": "Sign in", "editProfile": "Edit profile"}; !reflect.DeepEqual(flat, want) {
		t.Fatalf("flat: got %v, want %v", flat, want)
	}

	grouped, err := collectDir(root, true)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"auth":        map[string]any{"signIn": "Sign in"},
		"userProfile": map[string]any{"editProfile": "Edit profile"},
	}
	if !reflect.DeepEqual(grouped, want) {
		t.Fatalf("grouped: got %v, want %v", grouped, want)
	}

	out := filepath.Join(t.TempDir(), "out.json")
	if err := writeJSON(grouped, out); err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	data, _ := os.ReadFile(out)
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, want) {
		t.Fatalf("round trip: got %v", back)
	}
}
