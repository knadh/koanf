package kiln

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"filippo.io/age"
	"github.com/thunderbottom/kiln/pkg/kiln"
)

func TestReadTransformFunc(t *testing.T) {
	dir := t.TempDir()

	id, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(dir, "kiln.key")
	if err := os.WriteFile(keyPath, []byte(id.String()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, "kiln.toml")
	cfgData := fmt.Sprintf("[recipients]\ntest = %q\n\n[files.default]\nfilename = %q\naccess = [\"*\"]\n",
		id.Recipient().String(), filepath.Join(dir, "default.env"))
	if err := os.WriteFile(cfgPath, []byte(cfgData), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := kiln.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	identity, err := kiln.NewIdentityFromKey(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	defer identity.Cleanup()
	if err := kiln.SetMultipleEnvironmentVars(identity, cfg, "default", map[string][]byte{
		"APP_DB_HOST": []byte("localhost"),
		"APP_TAGS":    []byte("a,b"),
		"APP_SKIP":    []byte("x"),
	}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		transform func(k, v string) (string, any)
		want      map[string]any
	}{
		{
			name: "key and value",
			transform: func(k, v string) (string, any) {
				k = strings.ToLower(strings.TrimPrefix(k, "APP_"))
				switch k {
				case "skip":
					return "", nil
				case "tags":
					return k, strings.Split(v, ",")
				}
				return k, v
			},
			want: map[string]any{"db_host": "localhost", "tags": []string{"a", "b"}},
		},
		{
			name: "value only",
			transform: func(k, v string) (string, any) {
				return k, strings.ToUpper(v)
			},
			want: map[string]any{"APP_DB_HOST": "LOCALHOST", "APP_TAGS": "A,B", "APP_SKIP": "X"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Provider(cfgPath, keyPath, "default", Opt{TransformFunc: tt.transform}).Read()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Read() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
