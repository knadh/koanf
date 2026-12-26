package appconfig

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/appconfig"
)

type testClient struct {
	versions []string
	times    []time.Time
}

func (c *testClient) Do(r *http.Request) (*http.Response, error) {
	c.versions = append(c.versions, r.URL.Query().Get("client_configuration_version"))
	c.times = append(c.times, time.Now())

	// Return the initial config and one update, then fail any reload and the next poll.
	if len(c.versions) > 2 {
		return &http.Response{StatusCode: http.StatusBadRequest, Body: http.NoBody}, nil
	}
	version := "1"
	if len(c.versions) == 2 {
		version = "2"
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Configuration-Version": {version}},
		Body:       io.NopCloser(strings.NewReader("config")),
	}, nil
}

func TestWatchInterval(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reload bool
		want   []string
	}{
		{"notify only", false, []string{"", "1", "2"}},
		{"failed reload", true, []string{"", "1", "", ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const interval = 30 * time.Millisecond
			c := &testClient{}
			client := appconfig.New(appconfig.Options{
				Region: "us-east-1", HTTPClient: c, Credentials: aws.AnonymousCredentials{},
			})
			p := ProviderWithClient(Config{
				Application: "app", ClientID: "client", Environment: "env",
				Configuration: "config", WatchInterval: interval,
			}, client)
			if _, err := p.ReadBytes(); err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			err := p.Watch(func(_ any, err error) {
				if err != nil {
					close(done)
					return
				}
				if tc.reload {
					if _, err := p.ReadBytes(); err == nil {
						t.Error("expected a reload error")
					}
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("watch did not stop")
			}
			if !slices.Equal(c.versions, tc.want) {
				t.Fatalf("request versions %q, want %q", c.versions, tc.want)
			}
			last := len(c.times) - 1
			if gap := c.times[last].Sub(c.times[last-1]); gap < interval {
				t.Errorf("poll after %v, want at least %v", gap, interval)
			}
		})
	}
}
