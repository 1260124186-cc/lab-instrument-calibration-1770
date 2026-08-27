package lab

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Instrument struct {
	ID             string
	Kind           string
	State          string
	LastCalibrated time.Time
}
type CalibrationPlan struct {
	ID           string
	InstrumentID string
	Status       string
	Priority     string
}
type MaintenanceEvent struct {
	ID           string
	InstrumentID string
	Engineer     string
	Resolved     bool
}
type Service struct {
	Mu          sync.Mutex
	Instruments map[string]Instrument
	Plans       map[string]CalibrationPlan
	Events      map[string]MaintenanceEvent
	Sequence    int
}

func NewService() *Service {
	return &Service{Instruments: map[string]Instrument{}, Plans: map[string]CalibrationPlan{}, Events: map[string]MaintenanceEvent{}}
}
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.Health)
	mux.HandleFunc("POST /instruments", s.RegisterInstrument)
	mux.HandleFunc("POST /calibration-plans", s.CreatePlan)
	mux.HandleFunc("POST /maintenance-events", s.ConfirmMaintenance)
	return mux
}
func (s *Service) Next(prefix string) string {
	s.Sequence++
	return fmt.Sprintf("%s-%d", prefix, s.Sequence)
}
func (s *Service) Health(w http.ResponseWriter, r *http.Request) {
	respond(w, 200, map[string]string{"status": "healthy"})
}
func decode(r *http.Request, target any) error { return json.NewDecoder(r.Body).Decode(target) }
func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
