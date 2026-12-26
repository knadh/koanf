package etcd

import (
	"context"
	"errors"
	"testing"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type testKV struct {
	clientv3.KV
	hasDeadline bool
}

func (kv *testKV) Get(ctx context.Context, key string, opts ...clientv3.OpOption) (*clientv3.GetResponse, error) {
	_, kv.hasDeadline = ctx.Deadline()
	return &clientv3.GetResponse{}, ctx.Err()
}

func TestReadTimeout(t *testing.T) {
	for _, timeout := range []time.Duration{0, time.Second} {
		kv := &testKV{}
		e := Etcd{client: &clientv3.Client{KV: kv}, cfg: Config{DialTimeout: timeout}}
		if _, err := e.Read(); err != nil {
			t.Fatal(err)
		}
		if kv.hasDeadline != (timeout > 0) {
			t.Errorf("DialTimeout %v, got deadline = %v", timeout, kv.hasDeadline)
		}
	}
}

func TestWatchResponses(t *testing.T) {
	compacted := clientv3.WatchResponse{Canceled: true, CompactRevision: 1}
	for _, cancel := range []bool{false, true} {
		w := make(chan clientv3.WatchResponse, 2)
		event := &clientv3.Event{}
		w <- clientv3.WatchResponse{Events: []*clientv3.Event{event}}
		if cancel {
			w <- compacted
		}
		close(w)

		var calls int
		watchResponses(w, func(got any, err error) {
			calls++
			switch calls {
			case 1:
				if got != event || err != nil {
					t.Errorf("expected event, got %v, %v", got, err)
				}
			case 2:
				if got != nil || err == nil || (cancel && !errors.Is(err, compacted.Err())) {
					t.Errorf("unexpected terminal response: %v, %v", got, err)
				}
			}
		})
		if calls != 2 {
			t.Errorf("expected an event and one error, got %d callbacks", calls)
		}
	}
}
