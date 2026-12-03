package make

import (
	"reflect"
	"testing"
)

func TestNameVars(t *testing.T) {
	got := NameVars([]string{"a", "b"})
	want := map[string]string{"s1": "a", "s2": "b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
