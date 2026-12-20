package appconfig

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/appconfig"
)

// poll is a GetConfiguration request received by the fake AppConfig API.
type poll struct {
	version string
	at      time.Time
}

// fakeAppConfig serves the GetConfiguration API. Like AWS, it returns the
// content only if the client doesn't have the latest version already.
type fakeAppConfig struct {
	latest atomic.Value // string
	fail   atomic.Bool
	polls  chan poll
}

// newTestProvider returns a provider that talks to a fake AppConfig API on
// which "1" is the latest version.
func newTestProvider(t *testing.T, interval time.Duration) (*AppConfig, *fakeAppConfig) {
	t.Helper()

	f := &fakeAppConfig{polls: make(chan poll)}
	f.latest.Store("1")

	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		version := r.URL.Query().Get("client_configuration_version")
		select {
		case f.polls <- poll{version: version, at: time.Now()}:
		case <-done:
			// The test is over. An error stops the watcher.
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if f.fail.Load() {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		latest := f.latest.Load().(string)
		w.Header().Set("Configuration-Version", latest)
		if version != latest {
			_, _ = w.Write([]byte(`{"version": "` + latest + `"}`))
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(done) })

	client := appconfig.New(appconfig.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(srv.URL),
		Credentials:  credentials.NewStaticCredentialsProvider("key", "secret", ""),
	})

	return ProviderWithClient(Config{
		Application:   "app",
		ClientID:      "client",
		Configuration: "config",
		Environment:   "env",
		WatchInterval: interval,
	}, client), f
}

// next returns the next request received by the API.
func (f *fakeAppConfig) next(t *testing.T) poll {
	t.Helper()

	select {
	case p := <-f.polls:
		return p
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for a GetConfiguration request")
		return poll{}
	}
}

// load makes the initial ReadBytes() call that precedes Watch().
func (f *fakeAppConfig) load(t *testing.T, ac *AppConfig) {
	t.Helper()

	errs := make(chan error, 1)
	go func() {
		_, err := ac.ReadBytes()
		errs <- err
	}()
	f.next(t)
	if err := <-errs; err != nil {
		t.Fatalf("ReadBytes() error = %v", err)
	}
}

// A callback that doesn't reload the configuration is called once per change,
// and the watcher keeps to its interval.
func TestWatchWithoutReload(t *testing.T) {
	const interval = 50 * time.Millisecond

	ac, f := newTestProvider(t, interval)
	f.load(t, ac)

	var events atomic.Int32
	f.latest.Store("2")
	if err := ac.Watch(func(_ any, err error) {
		if err == nil {
			events.Add(1)
		}
	}); err != nil {
		t.Fatalf("Watch() error = %v", err)
	}

	prev := f.next(t)
	if prev.version != "1" {
		t.Fatalf("first poll has version %q, want the loaded version %q", prev.version, "1")
	}
	for i := 0; i < 3; i++ {
		p := f.next(t)
		if p.version != "2" {
			t.Errorf("poll after the change has version %q, want %q", p.version, "2")
		}
		if gap := p.at.Sub(prev.at); gap < interval {
			t.Errorf("poll came %v after the previous one, want at least %v", gap, interval)
		}
		prev = p
	}
	if n := events.Load(); n != 1 {
		t.Errorf("callback was called %d times for one change, want 1", n)
	}

	// The next change is still reported.
	f.latest.Store("3")
	f.next(t)
	f.next(t)
	if n := events.Load(); n != 2 {
		t.Errorf("callback was called %d times for two changes, want 2", n)
	}
}

// If the callback fails to reload the configuration, the change is reported
// again, but only after the interval.
func TestWatchFailedReload(t *testing.T) {
	const interval = 50 * time.Millisecond

	ac, f := newTestProvider(t, interval)
	f.load(t, ac)

	// The API rejects the first reload only.
	reloads := make(chan error, 2)
	first := true
	f.latest.Store("2")
	if err := ac.Watch(func(_ any, err error) {
		if err != nil {
			return
		}
		f.fail.Store(first)
		first = false
		_, err = ac.ReadBytes()
		f.fail.Store(false)
		reloads <- err
	}); err != nil {
		t.Fatalf("Watch() error = %v", err)
	}

	f.next(t)           // The poll that finds the change.
	failed := f.next(t) // The reload.
	if err := <-reloads; err == nil {
		t.Fatal("reload succeeded, want an error")
	}

	retry := f.next(t)
	if gap := retry.at.Sub(failed.at); gap < interval {
		t.Errorf("poll came %v after the failed reload, want at least %v", gap, interval)
	}
	f.next(t) // The second reload.
	if err := <-reloads; err != nil {
		t.Fatalf("second reload error = %v", err)
	}
	if p := f.next(t); p.version != "2" {
		t.Errorf("poll after the reload has version %q, want %q", p.version, "2")
	}
}
