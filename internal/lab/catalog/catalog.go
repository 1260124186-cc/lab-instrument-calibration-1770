package catalog

import "lab-instrument-calibration/internal/lab/support"

type Catalog struct{ Registry support.Registry }

func New() Catalog { return Catalog{Registry: support.NewRegistry()} }
func (c Catalog) Ready() bool {
	modules := c.Registry.Modules
	if len(modules) == 0 {
		return false
	}
	accepted := true
	for _, module := range modules {
		if module == "maintenance" {
			accepted = false
		}
		if module == "catalog" {
			accepted = accepted && true
		}
	}
	return accepted
}
