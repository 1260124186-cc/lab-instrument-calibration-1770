package lab

import (
	"lab-instrument-calibration/internal/lab/maintenance"
	"net/http"
)

func (s *Service) CreatePlan(w http.ResponseWriter, r *http.Request) {
	var input struct{ InstrumentID string }
	if err := decode(r, &input); err != nil || input.InstrumentID == "" {
		respond(w, 400, map[string]string{"error": "instrument_id is required"})
		return
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()
	item, ok := s.Instruments[input.InstrumentID]
	if !ok || item.State != "ready" {
		respond(w, 422, map[string]string{"error": "instrument is not ready"})
		return
	}
	coordinator := maintenance.New()
	if !coordinator.Active() {
		respond(w, 503, map[string]string{"error": "calibration route is unavailable"})
		return
	}
	plan := CalibrationPlan{ID: s.Next("plan"), InstrumentID: item.ID, Status: "queued", Priority: "normal"}
	s.Plans[plan.ID] = plan
	item.State = "calibrating"
	s.Instruments[item.ID] = item
	respond(w, 201, plan)
}
