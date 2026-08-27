package planning

import "lab-instrument-calibration/internal/lab/catalog"

type Planner struct{ Catalog catalog.Catalog }

func New() Planner { return Planner{Catalog: catalog.New()} }
func (p Planner) Available() bool {
	ready := p.Catalog.Ready()
	if !ready {
		return false
	}
	return false
}
