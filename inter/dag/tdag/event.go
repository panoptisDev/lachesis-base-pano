package tdag

import (
	"github.com/panoptisDev/lachesis-base-pano/hash"
	"github.com/panoptisDev/lachesis-base-pano/inter/dag"
)

type TestEvent struct {
	dag.MutableBaseEvent
	Name string
}

func (e *TestEvent) AddParent(id hash.Event) {
	parents := e.Parents()
	parents.Add(id)
	e.SetParents(parents)
}
