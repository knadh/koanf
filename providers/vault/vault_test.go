package vault

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadExcludeMeta(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/secret/v2" {
			io.WriteString(w, `{"data":{"data":{"key":"value"}}}`)
			return
		}
		io.WriteString(w, `{"data":{"key":"value"}}`)
	}))
	defer srv.Close()

	p, err := Provider(Config{Address: srv.URL, Path: "secret/v2", ExcludeMeta: true})
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.Read()
	if err != nil || got["key"] != "value" {
		t.Fatalf("Read() = %v, %v", got, err)
	}
	p.cfg.Path = "secret/v1"
	if _, err := p.Read(); err == nil {
		t.Fatal("expected an error for missing nested data")
	}
}
