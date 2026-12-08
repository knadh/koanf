package etcd

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"go.etcd.io/etcd/client/v3/mock/mockserver"
)

// Read must work when DialTimeout is left at zero, which clientv3 treats as
// "no timeout".
func TestReadZeroDialTimeout(t *testing.T) {
	ms, err := mockserver.StartMockServers(1)
	if err != nil {
		t.Fatal(err)
	}
	defer ms.Stop()

	p, err := Provider(Config{Endpoints: []string{ms.Servers[0].Address}, Key: "foo"})
	if err != nil {
		t.Fatal(err)
	}
	defer p.client.Close()

	mp, err := p.Read()
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if len(mp) != 0 {
		t.Fatalf("Read() = %v, want an empty map", mp)
	}
}

// A non-zero DialTimeout must still bound Read() when etcd does not answer.
func TestReadDialTimeout(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()

	p, err := Provider(Config{Endpoints: []string{addr}, DialTimeout: 100 * time.Millisecond, Key: "foo"})
	if err != nil {
		t.Fatal(err)
	}
	defer p.client.Close()

	errc := make(chan error, 1)
	go func() {
		_, err := p.Read()
		errc <- err
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Read() error = %v, want %v", err, context.DeadlineExceeded)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Read() did not return within 5s")
	}
}
