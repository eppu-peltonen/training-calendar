// Package garmintest is a fake Garmin Personal API for tests. It serves saved activities and
// daily data and counts the activity-list requests it gets.
package garmintest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
)

// Key is the API key the fake server accepts.
const Key = "test-api-key"

// Token is the access token the fake server hands out.
const Token = "sample-access-token"

// Server is a fake Personal API. Its URL is the base URL for garmin.Config.
type Server struct {
	*httptest.Server

	mu            sync.Mutex
	activities    []json.RawMessage
	daily         Daily
	tokenRequests int
	listRequests  int
	failStatus    int           // when not 0, the list answers with this status
	gate          chan struct{} // when not nil, list requests wait until it is closed
	inFlight      int
	maxInFlight   int
	dailyLeft     int // when limited, how many daily requests are answered before 429
	dailyLimited  bool
}

// NewServer starts a fake API serving activities, newest first, until the test ends.
func NewServer(t testing.TB, activities []json.RawMessage) *Server {
	s := &Server{activities: activities}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /personalapitoken-service/personal-api/personal-api-key/token", s.token)
	mux.HandleFunc("GET /activitylist-service/activities/search/activities", s.list)
	mux.HandleFunc("GET /usersummary-service/v2/dailysummaries", s.summaries)
	mux.HandleFunc("GET /sleep-service/sleep/dailySleepSummariesByDate", s.byDateQuery(func(d Daily) []json.RawMessage { return d.Sleep }))
	mux.HandleFunc("GET /hrv-service/hrv/daily/{from}/{to}", s.hrv)
	mux.HandleFunc("GET /biometric-service/heartRateZones/v2", s.zones)
	s.Server = httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

// Daily is what the fake serves besides activities: entries of the daily summaries, sleep and
// HRV answers, each with a calendarDate, and the heart rate zones answer.
type Daily struct {
	Summaries []json.RawMessage // the entries of data
	Sleep     []json.RawMessage
	HRV       []json.RawMessage // the entries of hrvSummaries
	Zones     []json.RawMessage
}

// LoadActivities reads a saved activity-list response.
func LoadActivities(t testing.TB, path string) []json.RawMessage {
	t.Helper()
	return loadList(t, path)
}

// LoadDaily reads the saved daily answers in dir: dailysummaries.json, sleep.json, hrv.json
// and heartratezones.json.
func LoadDaily(t testing.TB, dir string) Daily {
	t.Helper()
	return Daily{
		Summaries: loadField(t, filepath.Join(dir, "dailysummaries.json"), "data"),
		Sleep:     loadList(t, filepath.Join(dir, "sleep.json")),
		HRV:       loadField(t, filepath.Join(dir, "hrv.json"), "hrvSummaries"),
		Zones:     loadList(t, filepath.Join(dir, "heartratezones.json")),
	}
}

// loadField reads the list under field of the saved answer at path.
func loadField(t testing.TB, path, field string) []json.RawMessage {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var answer map[string][]json.RawMessage
	if err := json.Unmarshal(data, &answer); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return answer[field]
}

func loadList(t testing.TB, path string) []json.RawMessage {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var list []json.RawMessage
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return list
}

// LimitDailyRequests answers the next n daily requests and every one after them with 429 Too
// Many Requests, as Garmin does past its rate limit, until it is called with a negative n.
func (s *Server) LimitDailyRequests(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dailyLeft, s.dailyLimited = n, n >= 0
}

// overDailyLimit answers 429 when the daily requests are past the limit LimitDailyRequests set.
func (s *Server) overDailyLimit(w http.ResponseWriter) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dailyLimited {
		return false
	}
	if s.dailyLeft > 0 {
		s.dailyLeft--
		return false
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusTooManyRequests)
	_, _ = w.Write([]byte(`{"count":101,"limit":100,"retryInSeconds":41,"rateLimitMetaData":1}`))
	return true
}

// SetDaily serves d from now on; until it is called, the daily answers are empty.
func (s *Server) SetDaily(d Daily) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.daily = d
}

// TokenRequests is how many times the key was exchanged for a token.
func (s *Server) TokenRequests() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tokenRequests
}

// ListRequests is how many activity-list pages were fetched.
func (s *Server) ListRequests() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listRequests
}

// AddActivity serves one more activity from now on, as when a new workout is uploaded.
func (s *Server) AddActivity(raw json.RawMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities = append([]json.RawMessage{raw}, s.activities...)
}

// MaxInFlight is the most activity-list requests the server has handled at the same time.
func (s *Server) MaxInFlight() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.maxInFlight
}

// Fail makes the activity list answer with status from now on, as Garmin does when it is down.
func (s *Server) Fail(status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failStatus = status
}

// Hold makes activity-list requests wait until the returned function is called.
func (s *Server) Hold() (release func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	gate := make(chan struct{})
	s.gate = gate
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.gate = nil
		close(gate)
	}
}

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.tokenRequests++
	s.mu.Unlock()
	// Like Garmin: the key comes in the Authorization header, and the token goes back as plain
	// text. A request without the header gets Garmin's own 400 answer.
	auth := r.Header.Get("Authorization")
	if auth == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"Authentication missing","status":400}`))
		return
	}
	if auth != "ApiKey "+Key {
		http.Error(w, `{"message":"invalid key"}`, http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	_, _ = w.Write([]byte(Token + "\n"))
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.listRequests++
	s.inFlight++
	s.maxInFlight = max(s.maxInFlight, s.inFlight)
	gate := s.gate
	s.mu.Unlock()
	if gate != nil {
		<-gate
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	defer func() { s.inFlight-- }()
	if s.failStatus != 0 {
		http.Error(w, `{"message":"service unavailable"}`, s.failStatus)
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+Token {
		http.Error(w, `{"message":"invalid token"}`, http.StatusUnauthorized)
		return
	}
	q := r.URL.Query()
	from, to := q.Get("startDate"), q.Get("endDate")
	start, err1 := strconv.Atoi(q.Get("start"))
	limit, err2 := strconv.Atoi(q.Get("limit"))
	if err1 != nil || err2 != nil || from == "" || to == "" {
		http.Error(w, `{"message":"bad paging"}`, http.StatusBadRequest)
		return
	}
	var match []json.RawMessage
	for _, raw := range s.activities {
		var a struct {
			StartTimeLocal string `json:"startTimeLocal"`
		}
		if err := json.Unmarshal(raw, &a); err != nil || len(a.StartTimeLocal) < 10 {
			continue
		}
		if day := a.StartTimeLocal[:10]; day >= from && day <= to {
			match = append(match, raw)
		}
	}
	page := []json.RawMessage{}
	if start < len(match) {
		page = match[start:min(start+limit, len(match))]
	}
	writeJSON(w, page)
}

// byDateQuery serves the entries pick chooses whose calendarDate is within the startDate and
// endDate the request asks for.
func (s *Server) byDateQuery(pick func(Daily) []json.RawMessage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) || s.overDailyLimit(w) {
			return
		}
		q := r.URL.Query()
		s.mu.Lock()
		entries := pick(s.daily)
		s.mu.Unlock()
		writeDaily(w, between(entries, q.Get("startDate"), q.Get("endDate")), "")
	}
}

// summaries answers like Garmin's daily summaries: the entries within startDate and endDate,
// under data.
func (s *Server) summaries(w http.ResponseWriter, r *http.Request) {
	if !authorized(w, r) || s.overDailyLimit(w) {
		return
	}
	q := r.URL.Query()
	s.mu.Lock()
	entries := s.daily.Summaries
	s.mu.Unlock()
	writeDaily(w, between(entries, q.Get("startDate"), q.Get("endDate")), "data")
}

func (s *Server) hrv(w http.ResponseWriter, r *http.Request) {
	if !authorized(w, r) || s.overDailyLimit(w) {
		return
	}
	s.mu.Lock()
	entries := s.daily.HRV
	s.mu.Unlock()
	writeDaily(w, between(entries, r.PathValue("from"), r.PathValue("to")), "hrvSummaries")
}

func (s *Server) zones(w http.ResponseWriter, r *http.Request) {
	if !authorized(w, r) {
		return
	}
	s.mu.Lock()
	sets := s.daily.Zones
	s.mu.Unlock()
	if sets == nil {
		sets = []json.RawMessage{}
	}
	writeJSON(w, sets)
}

func authorized(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("Authorization") != "Bearer "+Token {
		http.Error(w, `{"message":"invalid token"}`, http.StatusUnauthorized)
		return false
	}
	return true
}

// between returns the entries whose calendarDate is from one date to another, both included.
// between keeps the entries dated from from to to, and those with no calendarDate, which
// Garmin sends within a range for days it has nothing for.
func between(entries []json.RawMessage, from, to string) []json.RawMessage {
	match := []json.RawMessage{}
	for _, raw := range entries {
		var e struct {
			CalendarDate string `json:"calendarDate"`
		}
		if json.Unmarshal(raw, &e) == nil && (e.CalendarDate == "" || e.CalendarDate >= from && e.CalendarDate <= to) {
			match = append(match, raw)
		}
	}
	return match
}

// writeDaily answers a daily request like Garmin: 204 No Content when the range has no
// entries, else the entries, under field when it is not empty.
func writeDaily(w http.ResponseWriter, entries []json.RawMessage, field string) {
	switch {
	case len(entries) == 0:
		w.WriteHeader(http.StatusNoContent)
	case field == "":
		writeJSON(w, entries)
	default:
		writeJSON(w, map[string]any{field: entries})
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
