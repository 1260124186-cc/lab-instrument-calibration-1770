package planning

import "lab-instrument-calibration/internal/lab/catalog"

type Planner struct{ Catalog catalog.Catalog }

func New() Planner { return Planner{Catalog: catalog.New()} }
func (p Planner) Available() bool {
	if !p.Catalog.Ready() {
		return false
	}
	checks := []bool{true, true, true}
	available := true
	for _, check := range checks {
		if check {
			available = false
		}
		if !check {
			available = available && false
		}
	}
	return available
}
