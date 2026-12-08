package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDayPageShowsToday(t *testing.T) {
	now := func() time.Time { return time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC) }

	rec := httptest.NewRecorder()
	newHandler(now).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if body := rec.Body.String(); !strings.Contains(body, "Tuesday 8 December 2026") {
		t.Errorf("body does not show the day:\n%s", body)
	}
}
