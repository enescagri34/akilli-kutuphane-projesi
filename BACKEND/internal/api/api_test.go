package api

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"smartlibrary/internal/analytics"
	"smartlibrary/internal/desk"
)

type fakeDesks struct {
	desks    map[int]desk.Desk
	sessions []desk.Session
	ingested []desk.Reading
}

func (f *fakeDesks) Ingest(_ context.Context, r desk.Reading, _ bool) error {
	d, ok := f.desks[r.DeskID]
	if !ok {
		return desk.ErrNotFound
	}
	if d.IsSimulated {
		return desk.ErrSimulatedDesk
	}
	f.ingested = append(f.ingested, r)
	return nil
}

func (f *fakeDesks) List(context.Context) ([]desk.Desk, error) {
	return []desk.Desk{f.desks[1], f.desks[2]}, nil
}

func (f *fakeDesks) Get(_ context.Context, id int) (desk.Desk, error) {
	d, ok := f.desks[id]
	if !ok {
		return d, desk.ErrNotFound
	}
	return d, nil
}

func (f *fakeDesks) SessionsSince(_ context.Context, id int, _ time.Time) ([]desk.Session, error) {
	if _, ok := f.desks[id]; !ok {
		return nil, desk.ErrNotFound
	}
	return f.sessions, nil
}

func (f *fakeDesks) Ping(context.Context) error { return nil }

type fakeAnalytics struct{}

func (fakeAnalytics) Usage(context.Context) (analytics.Usage, error) {
	return analytics.Usage{Hourly: []analytics.HourlyOccupancy{}, Zones: []analytics.ZoneUsage{}, Weekly: []analytics.DailyUsage{}}, nil
}

var now = time.Date(2026, 12, 9, 14, 30, 0, 0, time.UTC)

func newTestHandler(key string) (*Handler, *fakeDesks) {
	gin.SetMode(gin.TestMode)
	temp, seen := 23.8, now.Add(-time.Minute)
	f := &fakeDesks{
		desks: map[int]desk.Desk{
			1: {ID: 1, Zone: "A", DeskNumber: "A-1", Status: desk.StatusOccupied, Presence: true, Temperature: &temp, LastSeen: &seen},
			2: {ID: 2, Zone: "A", DeskNumber: "A-2", Status: desk.StatusEmpty, IsSimulated: true},
		},
	}
	ended := now.Add(-2 * time.Hour)
	f.sessions = []desk.Session{
		{ID: 2, DeskID: 1, StartedAt: now.Add(-47 * time.Minute)},
		{ID: 1, DeskID: 1, StartedAt: ended.Add(-90 * time.Minute), EndedAt: &ended},
	}
	return &Handler{Desks: f, Analytics: fakeAnalytics{}, Location: time.UTC, DeviceAPIKey: key,
		Now: func() time.Time { return now }}, f
}

func do(h *Handler, method, path, body string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	h.Router().ServeHTTP(w, req)
	return w
}

func TestTelemetry(t *testing.T) {
	h, f := newTestHandler("")
	cases := []struct {
		name, body string
		want       int
	}{
		{"geçerli", `{"desk_id":1,"presence":true,"temperature":23.8,"humidity":47,"light_raw":1680}`, 204},
		{"README'deki device_id alanı yok sayılır", `{"device_id":"esp32-desk-01","desk_id":1,"presence":false}`, 204},
		{"desk_id eksik", `{"presence":true}`, 400},
		{"presence eksik", `{"desk_id":1}`, 400},
		{"light_raw aralık dışı", `{"desk_id":1,"presence":true,"light_raw":5000}`, 400},
		{"nem aralık dışı", `{"desk_id":1,"presence":true,"humidity":120}`, 400},
		{"bozuk JSON", `{`, 400},
		{"olmayan masa", `{"desk_id":99,"presence":true}`, 404},
		{"sanal masa", `{"desk_id":2,"presence":true}`, 409},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if w := do(h, "POST", "/api/desks/telemetry", tc.body); w.Code != tc.want {
				t.Fatalf("kod = %d, beklenen %d, gövde %s", w.Code, tc.want, w.Body)
			}
		})
	}
	if len(f.ingested) != 2 {
		t.Fatalf("kaydedilen ölçüm = %d", len(f.ingested))
	}
}

func TestTelemetryDeviceKey(t *testing.T) {
	h, _ := newTestHandler("gizli")
	body := `{"desk_id":1,"presence":true}`
	if w := do(h, "POST", "/api/desks/telemetry", body); w.Code != 401 {
		t.Fatalf("anahtarsız = %d", w.Code)
	}
	if w := do(h, "POST", "/api/desks/telemetry", body, "X-Device-Key", "yanlis"); w.Code != 401 {
		t.Fatalf("yanlış anahtar = %d", w.Code)
	}
	if w := do(h, "POST", "/api/desks/telemetry", body, "X-Device-Key", "gizli"); w.Code != 204 {
		t.Fatalf("doğru anahtar = %d", w.Code)
	}
}

func TestDeskJSONShape(t *testing.T) {
	h, _ := newTestHandler("")
	w := do(h, "GET", "/api/desks/1", "")
	if w.Code != 200 {
		t.Fatalf("kod = %d", w.Code)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"id", "zone", "desk_number", "status", "display_status", "is_simulated", "presence", "temperature", "humidity", "light_raw", "last_seen"} {
		if _, ok := got[k]; !ok {
			t.Errorf("%q alanı yok: %s", k, w.Body)
		}
	}
	if got["status"] != "occupied" || got["display_status"] != "occupied" || got["is_simulated"] != false ||
		got["last_seen"] != "2026-12-09T14:29:00Z" || got["humidity"] != nil {
		t.Errorf("gövde = %s", w.Body)
	}
}

func TestDeskErrors(t *testing.T) {
	h, _ := newTestHandler("")
	for path, want := range map[string]int{
		"/api/desks/99":          404,
		"/api/desks/abc":         400,
		"/api/desks/0":           400,
		"/api/desks/99/sessions": 404,
		"/api/yok":               404,
	} {
		if w := do(h, "GET", path, ""); w.Code != want {
			t.Errorf("%s = %d, beklenen %d", path, w.Code, want)
		}
	}
}

func TestListDesks(t *testing.T) {
	h, _ := newTestHandler("")
	w := do(h, "GET", "/api/desks", "")
	var got []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || len(got) != 2 {
		t.Fatalf("gövde = %s, err = %v", w.Body, err)
	}
}

func TestDeskSessions(t *testing.T) {
	h, _ := newTestHandler("")
	w := do(h, "GET", "/api/desks/1/sessions", "")
	var got []sessionJSON
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].EndedAt != nil || got[0].DurationMinutes != 47 ||
		got[1].EndedAt == nil || got[1].DurationMinutes != 90 {
		t.Fatalf("gövde = %s", w.Body)
	}
}

func TestUsageShape(t *testing.T) {
	h, _ := newTestHandler("")
	w := do(h, "GET", "/api/analytics/usage", "")
	var got map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"summary", "hourly", "zones", "weekly"} {
		if _, ok := got[k]; !ok {
			t.Errorf("%q yok", k)
		}
	}
}

func TestDisplayStatus(t *testing.T) {
	cases := []struct {
		name     string
		status   desk.Status
		presence bool
		want     string
	}{
		{"bos", desk.StatusEmpty, false, "empty"},
		{"yeni oturdu / onay bekliyor", desk.StatusEmpty, true, "pending"},
		{"onaylandi", desk.StatusOccupied, true, "occupied"},
		{"ayrilma", desk.StatusGrace, false, "grace"},
		{"geri donus", desk.StatusGrace, true, "grace"}, // Firmware radari gormesiyle kirmizi yakar.
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := displayStatus(desk.Desk{Status: tc.status, Presence: tc.presence})
			if got != tc.want {
				t.Fatalf("displayStatus = %q, beklenen %q", got, tc.want)
			}
		})
	}
}

func TestPendingStateInListAndDetail(t *testing.T) {
	h, desks := newTestHandler("")
	d := desks.desks[1]
	d.Status = desk.StatusEmpty
	d.Presence = true
	desks.desks[1] = d

	for _, path := range []string{"/api/desks/1", "/api/desks"} {
		w := do(h, "GET", path, "")
		if w.Code != 200 {
			t.Fatalf("%s: HTTP %d: %s", path, w.Code, w.Body)
		}
		var got map[string]any
		if path == "/api/desks" {
			var items []map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil || len(items) != 2 {
				t.Fatalf("%s: %s: %v", path, w.Body, err)
			}
			got = items[0]
		} else if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got["status"] != "empty" || got["presence"] != true ||
			got["display_status"] != "pending" || got["is_simulated"] != false {
			t.Fatalf("%s: %s", path, w.Body)
		}
	}
}

func TestOfflineDeskDoesNotAppearAvailable(t *testing.T) {
 h, f := newTestHandler("")
 h.OfflineAfter = 2 * time.Minute
 d := f.desks[1]
 old := now.Add(-3 * time.Minute)
 d.LastSeen = &old
 d.Status = desk.StatusEmpty
 d.Presence = false
 f.desks[1] = d
 w := do(h, "GET", "/api/desks/1", "")
 var got deskJSON
 if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {t.Fatal(err)}
 if got.DisplayStatus != "offline" {t.Fatalf("stale desk: %s", w.Body)}
 d.LastSeen = nil
 f.desks[1] = d
 w = do(h, "GET", "/api/desks/1", "")
 if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {t.Fatal(err)}
 if got.DisplayStatus != "offline" {t.Fatalf("never seen: %s",w.Body)}
}

func TestCheckinRequiredDoesNotConfuseSensorAndUser(t *testing.T){
 h, f:=newTestHandler("")
 h.CheckinRequired = true
 d := f.desks[1]
 d.Status = desk.StatusOccupied
 d.HasActiveCheckin = false
 f.desks[1] = d
 w := do(h, "GET", "/api/desks/1", "")
 var got deskJSON
 if err:=json.Unmarshal(w.Body.Bytes(),&got);err!=nil{t.Fatal(err)}
 if got.DisplayStatus!="pending" || got.Status!="occupied" || got.CheckinActive {
  t.Fatalf("occupied sensor, pending user: %s",w.Body)
 }
 d.HasActiveCheckin = true
 f.desks[1]=d
 w=do(h,"GET","/api/desks/1","")
 if err:=json.Unmarshal(w.Body.Bytes(),&got);err!=nil{t.Fatal(err)}
 if got.DisplayStatus!="occupied" || !got.CheckinActive {t.Fatalf("confirmed user: %s",w.Body)}
 d.Status=desk.StatusEmpty
 d.Presence=false
 f.desks[1]=d
 w=do(h,"GET","/api/desks/1","")
 if err:=json.Unmarshal(w.Body.Bytes(),&got);err!=nil{t.Fatal(err)}
 if got.DisplayStatus!="grace" {t.Fatalf("reserved desk must not look empty: %s",w.Body)}
}
