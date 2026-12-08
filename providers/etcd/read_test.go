package etcd

import (
	"testing"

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
