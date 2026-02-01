package utils

import (
	"fmt"

	"github.com/panoptisDev/lachesis-base-pano/hash"
	"github.com/panoptisDev/lachesis-base-pano/inter/idx"
)

// NameOf returns human readable string representation.
func NameOf(p idx.ValidatorID) string {
	if name := hash.GetNodeName(p); len(name) > 0 {
		return name
	}

	return fmt.Sprintf("%d", p)
}
