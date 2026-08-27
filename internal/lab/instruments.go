package lab

import (
	"net/http"
	"time"
)

func (s *Service) RegisterInstrument(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID   string
		Kind string
	}
	if err := decode(r, &input); err != nil || input.ID == "" || input.Kind == "" {
		respond(w, 400, map[string]string{"error": "instrument id and kind are required"})
		return
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()
	if _, ok := s.Instruments[input.ID]; ok {
		respond(w, 409, map[string]string{"error": "instrument already exists"})
		return
	}
	item := Instrument{ID: input.ID, Kind: input.Kind, State: "ready", LastCalibrated: time.Now().UTC()}
	s.Instruments[item.ID] = item
	respond(w, 201, item)
}
