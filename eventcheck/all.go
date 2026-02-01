package eventcheck

import (
	"github.com/panoptisDev/lachesis-base-pano/eventcheck/basiccheck"
	"github.com/panoptisDev/lachesis-base-pano/eventcheck/epochcheck"
	"github.com/panoptisDev/lachesis-base-pano/eventcheck/parentscheck"
	"github.com/panoptisDev/lachesis-base-pano/inter/dag"
)

// Checkers is collection of all the checkers
type Checkers struct {
	Basiccheck   *basiccheck.Checker
	Epochcheck   *epochcheck.Checker
	Parentscheck *parentscheck.Checker
}

// Validate runs all the checks except Lachesis-related
func (v *Checkers) Validate(e dag.Event, parents dag.Events) error {
	if err := v.Basiccheck.Validate(e); err != nil {
		return err
	}
	if err := v.Epochcheck.Validate(e); err != nil {
		return err
	}
	if err := v.Parentscheck.Validate(e, parents); err != nil {
		return err
	}
	return nil
}
