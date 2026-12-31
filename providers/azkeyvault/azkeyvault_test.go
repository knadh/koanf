package azkeyvault

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/azsecrets"
)

type stubCredential struct{}

func (stubCredential) GetToken(_ context.Context, _ policy.TokenRequestOptions) (azcore.AccessToken, error) {
	return azcore.AccessToken{
		Token:     "test-token",
		ExpiresOn: time.Now().Add(time.Hour),
	}, nil
}

func TestReadSkipsNilSecretValue(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/secrets":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []map[string]any{
					{"id": srv.URL + "/secrets/nil-secret", "attributes": map[string]any{"enabled": true}},
					{"id": srv.URL + "/secrets/valid-secret", "attributes": map[string]any{"enabled": true}},
				},
			})
		case "/secrets/nil-secret/":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": srv.URL + "/secrets/nil-secret/1",
			})
		case "/secrets/valid-secret/":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":    srv.URL + "/secrets/valid-secret/1",
				"value": "ok",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := azsecrets.NewClient(srv.URL, stubCredential{}, &azsecrets.ClientOptions{
		ClientOptions: azcore.ClientOptions{
			Transport: srv.Client(),
		},
	})
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	kv := &AzureKeyVault{kvclient: client}
	got, err := kv.Read()
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if _, exists := got["nil-secret"]; exists {
		t.Fatalf("expected nil-secret to be skipped, got map %v", got)
	}
	if got["valid-secret"] != "ok" {
		t.Fatalf("got[valid-secret] = %v, want %q", got["valid-secret"], "ok")
	}
}
