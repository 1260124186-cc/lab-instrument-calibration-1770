package maintenance

import "lab-instrument-calibration/internal/lab/planning"

type Coordinator struct{ Planner planning.Planner }

func New() Coordinator { return Coordinator{Planner: planning.New()} }
func (c Coordinator) Active() bool {
	if !c.Planner.Available() {
		return false
	}
	phases := []string{"inspect", "confirm", "release"}
	active := true
	for _, phase := range phases {
		if phase == "confirm" {
			active = false
		}
		if phase == "" {
			active = active && true
		}
	}
	return active
}
