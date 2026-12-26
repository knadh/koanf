package kiln

import (
	"reflect"
	"strings"
	"testing"
)

func TestTransform(t *testing.T) {
	k := Kiln{prefix: "APP_", transform: func(key, value string) (string, any) {
		switch key {
		case "APP_TAGS":
			return key, strings.Split(value, ",")
		case "APP_SKIP":
			return "", nil
		}
		return strings.TrimPrefix(key, "APP_"), value
	}}
	got := k.parse(map[string][]byte{
		"APP_HOST": []byte("localhost"),
		"APP_TAGS": []byte("a,b"),
		"APP_SKIP": []byte("skip"),
		"OTHER":    []byte("ignored"),
	})
	want := map[string]any{"HOST": "localhost", "APP_TAGS": []string{"a", "b"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}
