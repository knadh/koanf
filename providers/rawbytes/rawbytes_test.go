package rawbytes

import "testing"

func TestReadBytesReturnsCopy(t *testing.T) {
	provider := Provider([]byte("original"))

	got, err := provider.ReadBytes()
	if err != nil {
		t.Fatal(err)
	}
	got[0] = 'c'

	again, err := provider.ReadBytes()
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != "original" {
		t.Fatalf("ReadBytes() = %q after caller mutation, want %q", again, "original")
	}
}
