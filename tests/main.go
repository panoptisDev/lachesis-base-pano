package main

import (
	"fmt"
	"io"

	"github.com/panoptisDev/lachesis-base-pano/abft"
	"github.com/panoptisDev/lachesis-base-pano/inter/idx"
	"github.com/panoptisDev/lachesis-base-pano/kvdb"
	"github.com/panoptisDev/lachesis-base-pano/kvdb/memorydb"
	"github.com/panoptisDev/lachesis-base-pano/utils/adapters"
	"github.com/panoptisDev/lachesis-base-pano/vecfc"
)

func main() {
	openEDB := func(epoch idx.Epoch) kvdb.Store {
		return memorydb.New()
	}

	crit := func(err error) {
		panic(err)
	}

	store := abft.NewStore(memorydb.New(), openEDB, crit, abft.LiteStoreConfig())
	restored := abft.NewIndexedLachesis(store, nil, &adapters.VectorToDagIndexer{Index: vecfc.NewIndex(crit, vecfc.LiteConfig())}, crit, abft.LiteConfig())

	// prevent compiler optimizations
	fmt.Fprint(io.Discard, restored == nil)
}
