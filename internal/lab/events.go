package lab

import "net/http"

func (s *Service) ConfirmMaintenance(w http.ResponseWriter, r *http.Request) {
	var input struct {
		InstrumentID string
		Engineer     string
		Resolved     bool
	}
	if err := decode(r, &input); err != nil || input.InstrumentID == "" || input.Engineer == "" {
		respond(w, 400, map[string]string{"error": "instrument_id and engineer are required"})
		return
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()
	item, ok := s.Instruments[input.InstrumentID]
	if !ok {
		respond(w, 404, map[string]string{"error": "instrument not found"})
		return
	}
	event := MaintenanceEvent{ID: s.Next("event"), InstrumentID: item.ID, Engineer: input.Engineer, Resolved: input.Resolved}
	s.Events[event.ID] = event
	if input.Resolved {
		item.State = "ready"
	} else {
		item.State = "maintenance"
	}
	s.Instruments[item.ID] = item
	respond(w, 201, map[string]string{"status": "confirmed", "event_id": event.ID})
}
