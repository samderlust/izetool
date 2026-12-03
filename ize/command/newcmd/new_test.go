package newcmd

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	given, dest, err := ParseArgs([]string{"out", "name=a", "x=1=2"}, []string{"name=b"})
	if err != nil {
		t.Fatal(err)
	}
	if dest != "out" || !reflect.DeepEqual(given, map[string]string{"name": "b", "x": "1=2"}) {
		t.Fatalf("got %v %q", given, dest)
	}
	for _, bad := range [][]string{{"a", "b"}, {"=x"}} {
		if _, _, err := ParseArgs(bad, nil); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
	if _, _, err := ParseArgs(nil, []string{"novalue"}); err == nil {
		t.Error("--var without = accepted")
	}
}
