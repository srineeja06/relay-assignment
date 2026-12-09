package main

import (
	"sort"
	"sync"
	"time"
)

// Event is a validated, normalised event (UTC timestamp, trimmed fields).
type Event struct {
	EventID    string
	CampaignID string
	ContactID  string
	Type       string
	Timestamp  time.Time
}

type AddResult int

const (
	Added AddResult = iota
	Duplicate
	Conflict // same event_id, different content; first write wins
)

type campaign struct {
	total  map[string]int                 // type -> event count
	unique map[string]map[string]struct{} // type -> set of contact_ids
	last   time.Time                      // latest event timestamp
}

// Store is an in-memory store. One mutex guards everything, so
// "check if exists -> insert -> update counters" is a single atomic step.
type Store struct {
	mu        sync.RWMutex
	events    map[string]Event
	campaigns map[string]*campaign
}

func NewStore() *Store {
	return &Store{events: map[string]Event{}, campaigns: map[string]*campaign{}}
}

func (s *Store) Add(ev Event) AddResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	if old, ok := s.events[ev.EventID]; ok {
		if old == ev { // all fields comparable; time.Time compared after UTC normalisation
			return Duplicate
		}
		return Conflict
	}
	s.events[ev.EventID] = ev

	c := s.campaigns[ev.CampaignID]
	if c == nil {
		c = &campaign{total: map[string]int{}, unique: map[string]map[string]struct{}{}}
		s.campaigns[ev.CampaignID] = c
	}
	c.total[ev.Type]++
	if c.unique[ev.Type] == nil {
		c.unique[ev.Type] = map[string]struct{}{}
	}
	c.unique[ev.Type][ev.ContactID] = struct{}{}
	if ev.Timestamp.After(c.last) {
		c.last = ev.Timestamp
	}
	return Added
}

type Stats struct {
	CampaignID     string              `json:"campaign_id"`
	AsOf           time.Time           `json:"as_of"`
	Totals         map[string]int      `json:"totals"`
	UniqueContacts map[string]int      `json:"unique_contacts"`
	Rates          map[string]*float64 `json:"rates"`
	LastEventAt    time.Time           `json:"last_event_at"`
}

var eventTypes = []string{"sent", "delivered", "opened", "clicked"}

func ratio(n, d int) *float64 {
	if d == 0 {
		return nil // JSON null: "not defined yet", not 0%
	}
	v := float64(n) / float64(d)
	return &v
}

func (s *Store) Stats(id string, now time.Time) (Stats, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.campaigns[id]
	if !ok {
		return Stats{}, false
	}
	st := Stats{CampaignID: id, AsOf: now.UTC(), LastEventAt: c.last,
		Totals: map[string]int{}, UniqueContacts: map[string]int{}}
	for _, t := range eventTypes {
		st.Totals[t] = c.total[t]
		st.UniqueContacts[t] = len(c.unique[t])
	}
	u := st.UniqueContacts
	st.Rates = map[string]*float64{
		"delivery_rate": ratio(u["delivered"], u["sent"]),
		"open_rate":     ratio(u["opened"], u["delivered"]),
		"click_rate":    ratio(u["clicked"], u["delivered"]),
	}
	return st, true
}

func (s *Store) CampaignIDs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.campaigns))
	for id := range s.campaigns {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
