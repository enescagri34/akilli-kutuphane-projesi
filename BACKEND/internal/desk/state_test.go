package desk

import (
	"testing"
	"time"
)

var rules = Rules{OccupyConfirm: 30 * time.Second, GracePeriod: 10 * time.Minute, StaleAfter: 2 * time.Minute}

var t0 = time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC)

func at(d time.Duration) time.Time { return t0.Add(d) }

// sim bir ölçüm dizisini uygular ve oluşan olayları toplar.
type sim struct {
	t      *testing.T
	st     State
	events []Event
}

func newSim(t *testing.T) *sim { return &sim{t: t, st: State{Status: StatusEmpty}} }

func (s *sim) read(d time.Duration, presence bool) *sim {
	s.st = ApplyReading(s.st, presence, at(d), rules)
	return s.tick(d)
}

func (s *sim) tick(d time.Duration) *sim {
	var ev []Event
	s.st, ev = Evaluate(s.st, at(d), rules)
	s.events = append(s.events, ev...)
	return s
}

func (s *sim) want(status Status) *sim {
	s.t.Helper()
	if s.st.Status != status {
		s.t.Fatalf("durum = %s, beklenen %s", s.st.Status, status)
	}
	return s
}

func (s *sim) wantEvents(want ...Event) {
	s.t.Helper()
	if len(s.events) != len(want) {
		s.t.Fatalf("olaylar = %+v, beklenen %+v", s.events, want)
	}
	for i := range want {
		if s.events[i].Kind != want[i].Kind || !s.events[i].At.Equal(want[i].At) {
			s.t.Fatalf("olay %d = %+v, beklenen %+v", i, s.events[i], want[i])
		}
	}
}

func TestOccupiedOnlyAfterConfirm(t *testing.T) {
	s := newSim(t).
		read(0, true).want(StatusEmpty).
		read(20*time.Second, true).want(StatusEmpty).
		read(30*time.Second, true).want(StatusOccupied)
	// Oturum, varlığın ilk algılandığı andan başlar.
	s.wantEvents(Event{SessionStarted, at(0)})
}

func TestOccupiedViaTickWithoutNewReading(t *testing.T) {
	newSim(t).read(0, true).tick(31 * time.Second).want(StatusOccupied).
		wantEvents(Event{SessionStarted, at(0)})
}

func TestFlickerResetsConfirmTimer(t *testing.T) {
	newSim(t).
		read(0, true).
		read(20*time.Second, false).
		read(25*time.Second, true).
		read(50*time.Second, true).want(StatusEmpty). // 25 sn: henüz değil
		read(55*time.Second, true).want(StatusOccupied).
		wantEvents(Event{SessionStarted, at(25 * time.Second)})
}

func TestShortBreakKeepsSession(t *testing.T) {
	newSim(t).
		read(0, true).read(30*time.Second, true).
		read(time.Minute, false).want(StatusGrace).
		read(5*time.Minute, false).want(StatusGrace).
		read(6*time.Minute, true).want(StatusOccupied).
		wantEvents(Event{SessionStarted, at(0)}) // oturum bitmedi
}

func TestGraceExpiryEndsSessionAtLeaveTime(t *testing.T) {
	s := newSim(t).
		read(0, true).read(30*time.Second, true).
		read(time.Minute, false).want(StatusGrace).
		read(10*time.Minute, false).want(StatusGrace)
	s.tick(11 * time.Minute).want(StatusEmpty)
	s.wantEvents(Event{SessionStarted, at(0)}, Event{SessionEnded, at(time.Minute)})
}

func TestStaleDataReleasesDesk(t *testing.T) {
	s := newSim(t).read(0, true).read(30*time.Second, true).want(StatusOccupied)
	// Cihaz susarsa: 2 dk sonra grace (ayrılma = son görülme), 10 dk sonra boş.
	s.tick(2 * time.Minute).want(StatusOccupied)
	s.tick(3 * time.Minute).want(StatusGrace)
	if !s.st.GraceSince.Equal(at(30 * time.Second)) {
		t.Fatalf("grace_since = %v, beklenen son görülme", s.st.GraceSince)
	}
	s.tick(11 * time.Minute).want(StatusEmpty)
	s.wantEvents(Event{SessionStarted, at(0)}, Event{SessionEnded, at(30 * time.Second)})
}

func TestLongOutageResolvesInOneEvaluate(t *testing.T) {
	// Sunucu saatlerce kapalı kaldıysa tek değerlendirmede occupied → grace → empty.
	s := newSim(t).read(0, true).read(30*time.Second, true)
	s.tick(5 * time.Hour).want(StatusEmpty)
	s.wantEvents(Event{SessionStarted, at(0)}, Event{SessionEnded, at(30 * time.Second)})
}

func TestPresenceAfterOutageRestartsConfirm(t *testing.T) {
	s := newSim(t).read(0, true).tick(10 * time.Second)
	// Veri kesildi, sonra 1 saat sonra tekrar varlık: sayaç baştan başlamalı.
	s.read(time.Hour, true).want(StatusEmpty)
	s.read(time.Hour+30*time.Second, true).want(StatusOccupied)
	s.wantEvents(Event{SessionStarted, at(time.Hour)})
}

func TestNoReadingsStaysEmpty(t *testing.T) {
	newSim(t).tick(time.Hour).want(StatusEmpty).wantEvents()
}

func TestStaleClearsPresenceEvenBeforeOccupied(t *testing.T) {
	s := newSim(t).read(0, true).want(StatusEmpty)
	s.tick(2*time.Minute + time.Second).want(StatusEmpty)
	if s.st.Presence || s.st.PresenceSince != nil {
		t.Fatalf("eski varlık bilgisi temizlenmedi: %+v", s.st)
	}
	s.wantEvents()
}

func TestStaleClearsPresenceForOccupiedDesk(t *testing.T) {
	s := newSim(t).read(0, true).read(30*time.Second, true).want(StatusOccupied)
	s.tick(3 * time.Minute).want(StatusGrace)
	if s.st.Presence || s.st.PresenceSince != nil {
		t.Fatalf("stale dolu masada varlık temizlenmedi: %+v", s.st)
	}
	s.wantEvents(Event{SessionStarted, at(0)})
}

func TestLongOutageDoesNotMergeOldAndNewSessions(t *testing.T) {
	s := State{Status: StatusEmpty}
	var events []Event
	s, events = ApplyTelemetry(s, true, at(0), rules)
	if s.Status != StatusEmpty || len(events) != 0 {
		t.Fatalf("ilk okuma = %s, %+v", s.Status, events)
	}
	s, events = ApplyTelemetry(s, true, at(30*time.Second), rules)
	if s.Status != StatusOccupied || len(events) != 1 || events[0].Kind != SessionStarted {
		t.Fatalf("ilk oturum acilmadi: %s, %+v", s.Status, events)
	}

	// 30 dakikalik kopus: once eski oturum ayrilma aninda bitmeli,
	// yeni true olcumu ise yeni 30 saniyelik dogrulama surecini baslatmali.
	s, events = ApplyTelemetry(s, true, at(30*time.Minute), rules)
	if s.Status != StatusEmpty || !s.Presence || len(events) != 1 ||
		events[0].Kind != SessionEnded || !events[0].At.Equal(at(30*time.Second)) {
		t.Fatalf("kopus sonrasi durum/olaylar = %s, %+v", s.Status, events)
	}
	s, events = ApplyTelemetry(s, true, at(30*time.Minute+30*time.Second), rules)
	if s.Status != StatusOccupied || len(events) != 1 ||
		events[0].Kind != SessionStarted || !events[0].At.Equal(at(30*time.Minute)) {
		t.Fatalf("yeni oturum = %s, %+v", s.Status, events)
	}
}

func TestShortOutageKeepsSameSessionWhenUserReturns(t *testing.T) {
	s := State{Status: StatusEmpty}
	s, _ = ApplyTelemetry(s, true, at(0), rules)
	s, _ = ApplyTelemetry(s, true, at(30*time.Second), rules)
	// Cihaz 2.5 dakika sonra yeniden veri gonderiyor; 10 dk grace dolmadi.
	var events []Event
	s, events = ApplyTelemetry(s, true, at(3*time.Minute), rules)
	if s.Status != StatusOccupied || len(events) != 0 {
		t.Fatalf("kisa kopusta oturum bolundu: %s, %+v", s.Status, events)
	}
}
