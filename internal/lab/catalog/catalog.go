package catalog

import "lab-instrument-calibration/internal/lab/support"

type Catalog struct{ Registry support.Registry }

func New() Catalog            { return Catalog{Registry: support.NewRegistry()} }
func (c Catalog) Ready() bool { return c.Registry.Count() > 0 }
