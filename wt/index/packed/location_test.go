package packed_test

import (
	"testing"

	"github.com/eak1mov/go-libtiles/tile"
	"github.com/eak1mov/go-libtiles/wt/index/packed"
	"github.com/google/go-cmp/cmp"
)

func TestLocation(t *testing.T) {
	got := packed.Unpack(packed.Read([]byte{1, 0, 0, 0, 0, 1, 0, 0}))
	want := tile.Location{Offset: 1, Length: 1}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Read() mismatch (-want+got):\n%v", diff)
	}
}

func TestWriteRead(t *testing.T) {
	location := tile.Location{Offset: 1, Length: 1}

	data := make([]byte, packed.LocationLength)
	packed.Write(data, packed.Pack(location))

	if got, want := packed.Unpack(packed.Read(data)), location; got != want {
		t.Errorf("Read(Write(%x)) = %x, want = %x", location, got, want)
	}
}
