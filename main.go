package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

const (
	maxBodyBytes  = 1 << 20 // 1 MiB
	maxBatch      = 1000
	maxFieldLen   = 128
	maxMetaBytes  = 4096
	maxFutureSkew = 24 * time.Hour
)

var minTimestamp = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

type Server struct {
	store *Store
	now   func() time.Time // injectable for tests
}

func NewServer() *Server { return &Server{store: NewStore(), now: time.Now} }

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", s.handlePostEvents)
	mux.HandleFunc("GET /campaigns/{campaignID}/stats", s.handleGetStats)
	return mux
}

func main() {
	addr := ":8080"
	fmt.Printf("listening on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, NewServer().Routes()))
}

type eventError struct {
	Index   int    `json:"index"`
	EventID string `json:"event_id,omitempty"`
	Reason  string `json:"reason"`
}

type ingestResponse struct {
	Received   int          `json:"received"`
	Accepted   int          `json:"accepted"`
	Duplicates int          `json:"duplicates"`
	Conflicts  int          `json:"conflicts"`
	Rejected   int          `json:"rejected"`
	Errors     []eventError `json:"errors"`
}

// validate turns a raw event into a normalised Event or explains why not.
func (s *Server) validate(r rawEvent) (Event, error) {
	trim := func(v string) string { return strings.TrimSpace(v) }
	ev := Event{
		EventID:    trim(r.EventID),
		CampaignID: trim(r.CampaignID),
		ContactID:  trim(r.ContactID),
		Type:       strings.ToLower(trim(r.Type)),
	}
	for name, v := range map[string]string{"event_id": ev.EventID, "campaign_id": ev.CampaignID,
		"contact_id": ev.ContactID, "type": ev.Type, "timestamp": trim(r.Timestamp)} {
		if v == "" {
			return ev, fmt.Errorf("missing %s", name)
		}
		if len(v) > maxFieldLen {
			return ev, fmt.Errorf("%s too long", name)
		}
	}
	switch ev.Type {
	case "sent", "delivered", "opened", "clicked":
	default:
		return ev, fmt.Errorf("invalid type %q", ev.Type)
	}
	ts, err := time.Parse(time.RFC3339, trim(r.Timestamp))
	if err != nil {
		return ev, fmt.Errorf("invalid timestamp: must be RFC3339")
	}
	ts = ts.UTC()
	if ts.Before(minTimestamp) {
		return ev, errors.New("timestamp before 2020")
	}
	if ts.After(s.now().Add(maxFutureSkew)) {
		return ev, errors.New("timestamp in the future")
	}
	ev.Timestamp = ts
	if len(r.Metadata) > 0 && string(r.Metadata) != "null" {
		if len(r.Metadata) > maxMetaBytes {
			return ev, errors.New("metadata too large")
		}
		var m map[string]any
		if err := json.Unmarshal(r.Metadata, &m); err != nil {
			return ev, errors.New("metadata must be a JSON object")
		}
	}
	return ev, nil
}

func (s *Server) handlePostEvents(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var items []json.RawMessage // per-element decode: one bad event can't sink the batch
	if err := json.NewDecoder(r.Body).Decode(&items); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "body too large"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body must be a JSON array of events"})
		return
	}
	if len(items) > maxBatch {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": fmt.Sprintf("max %d events per batch", maxBatch)})
		return
	}

	resp := ingestResponse{Received: len(items), Errors: []eventError{}}
	for i, item := range items {
		var raw rawEvent
		if err := json.Unmarshal(item, &raw); err != nil {
			resp.Rejected++
			resp.Errors = append(resp.Errors, eventError{Index: i, Reason: "malformed event: " + err.Error()})
			continue
		}
		ev, err := s.validate(raw)
		if err != nil {
			resp.Rejected++
			resp.Errors = append(resp.Errors, eventError{Index: i, EventID: raw.EventID, Reason: err.Error()})
			continue
		}
		switch s.store.Add(ev) {
		case Added:
			resp.Accepted++
		case Duplicate:
			resp.Duplicates++
		case Conflict:
			resp.Conflicts++
			log.Printf("conflict: event_id %s re-sent with different content (index %d)", ev.EventID, i)
		}
	}
	// 200 even if some were rejected: retrying a bad event never fixes it,
	// and a non-2xx would make the provider re-send the good ones too.
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleGetStats(w http.ResponseWriter, r *http.Request) {
	st, ok := s.store.Stats(r.PathValue("campaignID"), s.now())
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown campaign"})
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}
