package consul

import (
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"

	"github.com/hashicorp/consul/api"
)

func TestWatchUsesConfiguredClient(t *testing.T) {
	token := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token <- r.Header.Get("X-Consul-Token")
		w.Header().Set("X-Consul-Index", "1")
		io.WriteString(w, `[{"Key":"app","Value":"MQ==","ModifyIndex":1}]`)
	}))
	defer server.Close()

	c, err := Provider(Config{Key: "app", Cfg: &api.Config{Address: server.URL, Token: "test-token"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Watch(func(any, error) {
		// Stop the watch goroutine after the first response.
		runtime.Goexit()
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-token:
		if got != "test-token" {
			t.Errorf("unexpected token %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for watch request")
	}
}
