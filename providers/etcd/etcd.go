package etcd

import (
	"context"
	"errors"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type Config struct {
	// etcd endpoints
	Endpoints []string

	// DialTimeout is passed to clientv3 as the dial timeout and also bounds
	// each Read(). 0 means no timeout: Read() waits until etcd answers.
	DialTimeout time.Duration

	// prefix request option
	Prefix bool

	// limit request option
	Limit bool

	// number of limited pairs
	NLimit int64

	// key, key with prefix, etc.
	Key string
}

// Etcd implements the etcd config provider.
type Etcd struct {
	client *clientv3.Client
	cfg    Config
}

// Provider returns a provider that takes etcd config.
func Provider(cfg Config) (*Etcd, error) {
	eCfg := clientv3.Config{
		Endpoints:   cfg.Endpoints,
		DialTimeout: cfg.DialTimeout,
	}

	c, err := clientv3.New(eCfg)
	if err != nil {
		return nil, err
	}

	return &Etcd{client: c, cfg: cfg}, nil
}

// ReadBytes is not supported by etcd provider.
func (e *Etcd) ReadBytes() ([]byte, error) {
	return nil, errors.New("etcd provider does not support this method")
}

// Read returns a nested config map.
func (e *Etcd) Read() (map[string]any, error) {
	// A zero DialTimeout means no timeout, as in clientv3.Config.
	ctx := context.Background()
	if e.cfg.DialTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, e.cfg.DialTimeout)
		defer cancel()
	}

	var resp *clientv3.GetResponse
	if e.cfg.Prefix {
		if e.cfg.Limit {
			r, err := e.client.Get(ctx, e.cfg.Key, clientv3.WithPrefix(), clientv3.WithLimit(e.cfg.NLimit))
			if err != nil {
				return nil, err
			}

			resp = r
		} else {
			r, err := e.client.Get(ctx, e.cfg.Key, clientv3.WithPrefix())
			if err != nil {
				return nil, err
			}

			resp = r
		}
	} else {
		r, err := e.client.Get(ctx, e.cfg.Key)
		if err != nil {
			return nil, err
		}

		resp = r
	}

	mp := make(map[string]any, len(resp.Kvs))
	for _, r := range resp.Kvs {
		mp[string(r.Key)] = string(r.Value)
	}

	return mp, nil
}

func (e *Etcd) Watch(cb func(event any, err error)) error {
	var w clientv3.WatchChan

	go func() {
		if e.cfg.Prefix {
			w = e.client.Watch(context.Background(), e.cfg.Key, clientv3.WithPrefix())
		} else {
			w = e.client.Watch(context.Background(), e.cfg.Key)
		}

		for wresp := range w {
			for _, ev := range wresp.Events {
				cb(ev, nil)
			}
		}
	}()

	return nil
}
