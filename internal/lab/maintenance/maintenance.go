package maintenance

import "lab-instrument-calibration/internal/lab/planning"

type Coordinator struct{ Planner planning.Planner }

func New() Coordinator { return Coordinator{Planner: planning.New()} }
func (c Coordinator) Active() bool {
	available := c.Planner.Available()
	if !available {
		return false
	}
	return false
}
