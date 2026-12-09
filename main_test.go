package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func newTestServer() *Server {
	s := NewServer()
	s.now = func() time.Time { return time.Date(2026, 8, 11, 0, 0, 0, 0, time.UTC) }
	return s
}

func post(t *testing.T, s *Server, body string) (int, ingestResponse) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, httptest.NewRequest("POST", "/events", strings.NewReader(body)))
	var resp ingestResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	return rec.Code, resp
}

func stats(t *testing.T, s *Server, id string) (int, Stats) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, httptest.NewRequest("GET", "/campaigns/"+id+"/stats", nil))
	var st Stats
	_ = json.Unmarshal(rec.Body.Bytes(), &st)
	return rec.Code, st
}

func ev(id, typ, contact string) string {
	return `{"event_id":"` + id + `","campaign_id":"c1","contact_id":"` + contact +
		`","type":"` + typ + `","timestamp":"2026-08-10T09:00:00Z"}`
}

func TestDuplicateNotDoubleCounted(t *testing.T) {
	s := newTestServer()
	post(t, s, "["+ev("e1", "opened", "u1")+"]")
	code, resp := post(t, s, "["+ev("e1", "opened", "u1")+"]")
	if code != 200 || resp.Duplicates != 1 || resp.Accepted != 0 {
		t.Fatalf("got %d %+v", code, resp)
	}
	_, st := stats(t, s, "c1")
	if st.Totals["opened"] != 1 {
		t.Fatalf("opened=%d want 1", st.Totals["opened"])
	}
}

func TestBadEventDoesNotSinkBatch(t *testing.T) {
	s := newTestServer()
	body := "[" + ev("e1", "sent", "u1") + `,{"event_id":5},"junk",` +
		ev("e2", "bogus", "u1") + "," + ev("e3", "delivered", "u1") + "]"
	code, resp := post(t, s, body)
	if code != 200 || resp.Accepted != 2 || resp.Rejected != 3 {
		t.Fatalf("got %d %+v", code, resp)
	}
}

func TestNotAnArrayIs400(t *testing.T) {
	if code, _ := post(t, newTestServer(), `{"a":1}`); code != 400 {
		t.Fatalf("got %d", code)
	}
}

func TestOpenedBeforeDeliveredStillCounted(t *testing.T) {
	s := newTestServer()
	post(t, s, "["+ev("e1", "opened", "u1")+"]")
	_, st := stats(t, s, "c1")
	if st.Totals["opened"] != 1 || st.Totals["delivered"] != 0 {
		t.Fatalf("%+v", st.Totals)
	}
	if st.Rates["open_rate"] != nil {
		t.Fatal("open_rate should be null when delivered=0")
	}
}

func TestConflictKeepsFirst(t *testing.T) {
	s := newTestServer()
	post(t, s, "["+ev("e1", "opened", "u1")+"]")
	_, resp := post(t, s, "["+ev("e1", "clicked", "u1")+"]")
	if resp.Conflicts != 1 {
		t.Fatalf("%+v", resp)
	}
	_, st := stats(t, s, "c1")
	if st.Totals["clicked"] != 0 || st.Totals["opened"] != 1 {
		t.Fatalf("%+v", st.Totals)
	}
}

func TestUniqueVsTotalOpens(t *testing.T) {
	s := newTestServer()
	post(t, s, "["+ev("e1", "opened", "u1")+","+ev("e2", "opened", "u1")+","+ev("e3", "opened", "u2")+"]")
	_, st := stats(t, s, "c1")
	if st.Totals["opened"] != 3 || st.UniqueContacts["opened"] != 2 {
		t.Fatalf("%+v %+v", st.Totals, st.UniqueContacts)
	}
}

func TestConcurrentSameEventCountsOnce(t *testing.T) {
	s := newTestServer()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			post(t, s, "["+ev("e1", "opened", "u1")+"]")
		}()
	}
	wg.Wait()
	_, st := stats(t, s, "c1")
	if st.Totals["opened"] != 1 {
		t.Fatalf("opened=%d want 1", st.Totals["opened"])
	}
}

func TestUnknownCampaign404(t *testing.T) {
	if code, _ := stats(t, newTestServer(), "nope"); code != http.StatusNotFound {
		t.Fatalf("got %d", code)
	}
}
