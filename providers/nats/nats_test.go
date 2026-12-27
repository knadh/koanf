//go:build go1.19
// +build go1.19

package nats

import (
	"testing"
	"time"

	"github.com/knadh/koanf/v2"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
)

func TestNats(t *testing.T) {
	nc, err := nats.Connect(testNatsURL)
	require.NoError(t, err)
	defer nc.Close()

	js, err := nc.JetStream()
	require.NoError(t, err)
	for _, cfg := range []Config{
		{URL: testNatsURL, Bucket: "prefixed", Prefix: "some.test"},
		{URL: testNatsURL, Bucket: "all"},
	} {
		t.Run(cfg.Bucket, func(t *testing.T) {
			kv, err := js.CreateKeyValue(&nats.KeyValueConfig{Bucket: cfg.Bucket})
			require.NoError(t, err)
			defer js.DeleteKeyValue(cfg.Bucket)

			const key = "some.test.color"
			_, err = kv.Put(key, []byte("blue"))
			require.NoError(t, err)
			provider, err := Provider(cfg)
			require.NoError(t, err)
			k := koanf.NewWithConf(koanf.Conf{})
			require.NoError(t, k.Load(provider, nil))
			require.Equal(t, []string{key}, k.Keys())
			require.Equal(t, "blue", k.Get(key))

			reloaded := make(chan error, 1)
			require.NoError(t, provider.Watch(func(_ any, err error) {
				if err == nil {
					err = k.Load(provider, nil)
				}
				reloaded <- err
			}))
			_, err = kv.Put(key, []byte("yellow"))
			require.NoError(t, err)
			select {
			case err := <-reloaded:
				require.NoError(t, err)
				require.Equal(t, "yellow", k.Get(key))
			case <-time.After(5 * time.Second):
				t.Fatal("timed out waiting for a reload")
			}
		})
	}
}

func TestNatsWatchPrefix(t *testing.T) {
	nc, err := nats.Connect(testNatsURL)
	require.NoError(t, err)
	defer nc.Close()

	js, err := nc.JetStream()
	require.NoError(t, err)
	kv, err := js.CreateKeyValue(&nats.KeyValueConfig{Bucket: "prefixes"})
	require.NoError(t, err)
	defer js.DeleteKeyValue("prefixes")

	keys := []string{"other.name", "app_env", "app.name", "app.db.host"}
	put := func() {
		for _, key := range keys {
			_, err := kv.Put(key, []byte("value"))
			require.NoError(t, err)
		}
	}
	put()

	for prefix, want := range map[string][]string{
		"app":    {"app_env", "app.name", "app.db.host"},
		"app.":   {"app.name", "app.db.host"},
		"app_":   {"app_env"},
		"app.db": {"app.db.host"},
	} {
		t.Run(prefix, func(t *testing.T) {
			provider, err := Provider(Config{URL: testNatsURL, Bucket: "prefixes", Prefix: prefix})
			require.NoError(t, err)

			mp, err := provider.Read()
			require.NoError(t, err)
			require.Len(t, mp, len(want))

			// Every key that Read returns should be reported.
			updates := make(chan string, len(keys))
			require.NoError(t, provider.Watch(func(event any, _ error) {
				updates <- event.(nats.KeyValueEntry).Key()
			}))
			put()
			for _, key := range want {
				require.Contains(t, mp, key)
				select {
				case got := <-updates:
					require.Equal(t, key, got)
				case <-time.After(5 * time.Second):
					t.Fatalf("timed out waiting for an update of %s", key)
				}
			}
		})
	}
}
