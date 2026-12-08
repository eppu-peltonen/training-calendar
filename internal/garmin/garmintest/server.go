// Package garmintest is a fake Garmin Personal API for tests. It serves saved activities and
// counts the requests it gets.
package garmintest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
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
	tokenRequests int
	listRequests  int
	failStatus    int           // when not 0, the list answers with this status
	gate          chan struct{} // when not nil, list requests wait until it is closed
	inFlight      int
	maxInFlight   int
}

// NewServer starts a fake API serving activities, newest first, until the test ends.
func NewServer(t testing.TB, activities []json.RawMessage) *Server {
	s := &Server{activities: activities}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /personalapitoken-service/personal-api/personal-api-key/token", s.token)
	mux.HandleFunc("GET /activitylist-service/activities/search/activities", s.list)
	s.Server = httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

// LoadActivities reads a saved activity-list response.
func LoadActivities(t testing.TB, path string) []json.RawMessage {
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
	var req struct {
		APIKey string `json:"apiKey"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.APIKey != Key {
		http.Error(w, `{"message":"invalid key"}`, http.StatusUnauthorized)
		return
	}
	writeJSON(w, map[string]any{"accessToken": Token, "expiresIn": 86400})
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

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
