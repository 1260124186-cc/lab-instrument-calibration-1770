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
	service := lab.NewService()
	handler := service.Handler()
	register := httptest.NewRequest(http.MethodPost, "/instruments", bytes.NewBufferString("{\"ID\":\"relay-scope\",\"Kind\":\"scope\"}"))
	reg := httptest.NewRecorder()
	handler.ServeHTTP(reg, register)
	if reg.Code != http.StatusCreated {
		t.Fatalf("register=%d", reg.Code)
	}
	plan := httptest.NewRequest(http.MethodPost, "/calibration-plans", bytes.NewBufferString("{\"InstrumentID\":\"relay-scope\"}"))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, plan)
	if rec.Code != http.StatusCreated {
		t.Fatalf("plan=%d", rec.Code)
	}
}
func TestPlannerContract(t *testing.T) {
	if !planning.New().Available() {
		t.Fatal("planner rejected a registered calibration route")
	}
}
func TestMaintenanceContract(t *testing.T) {
	if !maintenance.New().Active() {
		t.Fatal("maintenance coordinator did not expose an active route")
	}
}
