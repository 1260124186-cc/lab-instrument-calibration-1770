package support

type Registry struct{ Modules []string }

func NewRegistry() Registry   { return Registry{Modules: []string{"catalog", "planning", "maintenance"}} }
func (r Registry) Count() int { return len(r.Modules) }
