package sparse

import (
	"testing"

	"github.com/eak1mov/go-libtiles/tile"
	"github.com/eak1mov/go-libtiles/wt/fbs"
	"github.com/eak1mov/go-libtiles/wt/index/packed"
)

func TestFbsLocation(t *testing.T) {
	location := packed.Pack(tile.Location{Offset: 1, Length: 1})

	fbsData := make([]byte, packed.LocationLength)
	fbsLocation := fbs.Location{}
	fbsLocation.Init(fbsData, 0)

	packed.Write(fbsData, location)
	if got, want := readLocation(fbsLocation), location; got != want {
		t.Errorf("readLocation(packed.Write(%x)) = %x, want = %x", location, got, want)
	}

	v0, v1 := writeLocation(location)
	fbsLocation.MutateV0(v0)
	fbsLocation.MutateV1(v1)
	if got, want := packed.Read(fbsData), location; got != want {
		t.Errorf("packed.Read(writeLocation(%x)) = %x, want = %x", location, got, want)
	}
	if got, want := readLocation(fbsLocation), location; got != want {
		t.Errorf("readLocation(writeLocation(%x)) = %x, want = %x", location, got, want)
	}
}
