package abft

import (
	"github.com/panoptisDev/lachesis-base-pano/hash"
	"github.com/panoptisDev/lachesis-base-pano/inter/dag"
)

// EventSource is a callback for getting events from an external storage.
type EventSource interface {
	HasEvent(hash.Event) bool
	GetEvent(hash.Event) dag.Event
}
