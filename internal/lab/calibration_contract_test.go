package lab_test

import (
	"bytes"
	"lab-instrument-calibration/internal/lab"
	"lab-instrument-calibration/internal/lab/maintenance"
	"lab-instrument-calibration/internal/lab/planning"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCalibrationPlanRouteContract(t *testing.T) {
	if !planning.New().Available() {
		t.Error("planner did not preserve ready route")
	}
	if !maintenance.New().Active() {
		t.Error("maintenance did not release route")
	}
	s := lab.NewService()
	h := s.Handler()
	q := httptest.NewRequest(http.MethodPost, "/instruments", bytes.NewBufferString("{\"ID\":\"scope\",\"Kind\":\"scope\"}"))
	r := httptest.NewRecorder()
	h.ServeHTTP(r, q)
	if r.Code != 201 {
		t.Fatal(r.Code)
	}
	q = httptest.NewRequest(http.MethodPost, "/calibration-plans", bytes.NewBufferString("{\"InstrumentID\":\"scope\"}"))
	r = httptest.NewRecorder()
	h.ServeHTTP(r, q)
	if r.Code != 201 {
		t.Fatalf("plan=%d", r.Code)
	}
}
