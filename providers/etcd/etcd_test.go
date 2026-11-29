package etcd

import (
	"testing"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// Watch must report a closed watch channel to the callback instead of
// silently ending, so that callers know hot-reload has stopped.
func TestWatchReportsClosedChannel(t *testing.T) {
	c, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"127.0.0.1:1"},
		DialTimeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	e := &Etcd{client: c, cfg: Config{Key: "k"}}

	// Closing the client closes every watch channel.
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}

	errs := make(chan error, 1)
	if err := e.Watch(func(_ any, err error) { errs <- err }); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-errs:
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("callback was never invoked after the watch channel closed")
	}
}

func TestWatchResponsesReportsOneError(t *testing.T) {
	compacted := clientv3.WatchResponse{Canceled: true, CompactRevision: 1}
	for _, tt := range []struct {
		name      string
		responses []clientv3.WatchResponse
		want      string
	}{
		{name: "closed channel", want: "etcd watch channel closed"},
		{name: "compacted", responses: []clientv3.WatchResponse{compacted}, want: compacted.Err().Error()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := make(chan clientv3.WatchResponse, len(tt.responses))
			for _, response := range tt.responses {
				w <- response
			}
			close(w)

			var errs []error
			watchResponses(w, func(event any, err error) {
				if event != nil {
					t.Errorf("unexpected watch event: %v", event)
				}
				errs = append(errs, err)
			})

			if len(errs) != 1 || errs[0] == nil || errs[0].Error() != tt.want {
				t.Fatalf("got callback errors %v, want one error %q", errs, tt.want)
			}
		})
	}
}
