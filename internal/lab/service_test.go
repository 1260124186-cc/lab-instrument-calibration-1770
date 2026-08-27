package lab

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWorkflows(t *testing.T) {
	s := NewService()
	h := s.Handler()
	cases := []struct {
		p, b string
		w    int
	}{{"/instruments", "{\"ID\":\"scope\",\"Kind\":\"scope\"}", 201}, {"/calibration-plans", "{\"InstrumentID\":\"scope\"}", 201}, {"/maintenance-events", "{\"InstrumentID\":\"scope\",\"Engineer\":\"mei\",\"Resolved\":true}", 201}}
	for _, c := range cases {
		q := httptest.NewRequest(http.MethodPost, c.p, bytes.NewBufferString(c.b))
		r := httptest.NewRecorder()
		h.ServeHTTP(r, q)
		if r.Code != c.w {
			t.Fatal(r.Code)
		}
	}
}
