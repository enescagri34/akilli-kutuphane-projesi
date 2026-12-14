// Package desk masa durumlarını, sensör verisi alımını ve çalışma oturumlarını yönetir.
package desk

import "time"

type Status string

const (
	StatusEmpty    Status = "empty"    // boş
	StatusOccupied Status = "occupied" // dolu: varlık OccupyConfirm boyunca kesintisiz algılandı
	StatusGrace    Status = "grace"    // kişi kısa süreliğine ayrıldı, GracePeriod içinde
)

// Rules durum makinesinin süreleri.
type Rules struct {
	OccupyConfirm time.Duration
	GracePeriod   time.Duration
	StaleAfter    time.Duration
}

// State bir masanın durum makinesi için gereken alanları.
type State struct {
	Status        Status
	Presence      bool       // son ölçümde varlık var mıydı
	PresenceSince *time.Time // kesintisiz varlığın başladığı an (Presence=false ise nil)
	GraceSince    *time.Time // ayrılma anı (Status=grace ise dolu)
	LastSeen      *time.Time // son ölçüm zamanı
}

// EventKind oturum tablosuna yansıtılması gereken değişiklik.
type EventKind int

const (
	SessionStarted EventKind = iota + 1
	SessionEnded
)

type Event struct {
	Kind EventKind
	At   time.Time
}

// ApplyReading yeni bir sensör ölçümünü duruma işler. Geçişleri Evaluate yapar.
func ApplyReading(s State, presence bool, now time.Time, r Rules) State {
	switch {
	case !presence:
		s.PresenceSince = nil
	case !s.Presence || s.PresenceSince == nil || s.isStale(now, r.StaleAfter):
		// Varlık yeni başladı (veya önceki veri çok eskiydi): sayaç şimdi başlar.
		t := now
		s.PresenceSince = &t
	}
	s.Presence = presence
	t := now
	s.LastSeen = &t
	return s
}

// Evaluate zamana ve son ölçüme göre durumu ilerletir; gereken oturum olaylarını döndürür.
// Uzun bir kesintiden sonra (ör. sunucu kapalıyken) birden fazla geçiş gerekebilir,
// bu yüzden durum değişmeyene kadar tekrarlanır.
func Evaluate(s State, now time.Time, r Rules) (State, []Event) {
	// Cihaz StaleAfter boyunca veri göndermediyse eski "insan var"
	// bilgisini tutmayalım. last_seen korunur; son veri zamanı anlamını taşır.
	if s.isStale(now, r.StaleAfter) {
		s.Presence = false
		s.PresenceSince = nil
	}
	var events []Event
	for range 3 {
		next, ev, changed := step(s, now, r)
		s = next
		if ev != nil {
			events = append(events, *ev)
		}
		if !changed {
			break
		}
	}
	return s, events
}

func step(s State, now time.Time, r Rules) (State, *Event, bool) {
	stale := s.isStale(now, r.StaleAfter)
	present := s.Presence && !stale

	switch s.Status {
	case StatusEmpty:
		if present && s.PresenceSince != nil && now.Sub(*s.PresenceSince) >= r.OccupyConfirm {
			s.Status = StatusOccupied
			return s, &Event{Kind: SessionStarted, At: *s.PresenceSince}, true
		}

	case StatusOccupied:
		if !present {
			// Veri kesildiyse kişinin en son görüldüğü an, değilse şimdi ayrılma anıdır.
			left := now
			if stale && s.LastSeen != nil {
				left = *s.LastSeen
			}
			s.Status = StatusGrace
			s.GraceSince = &left
			return s, nil, true
		}

	case StatusGrace:
		if present {
			s.Status = StatusOccupied
			s.GraceSince = nil
			return s, nil, true
		}
		if s.GraceSince == nil || now.Sub(*s.GraceSince) >= r.GracePeriod {
			end := now
			if s.GraceSince != nil {
				end = *s.GraceSince
			}
			s.Status = StatusEmpty
			s.GraceSince = nil
			return s, &Event{Kind: SessionEnded, At: end}, true
		}
	}
	return s, nil, false
}

// ApplyTelemetry, uzun bağlantı kesintisinden sonra yeni veriyi eski oturuma
// eklememek için önce zaman aşımını değerlendirir, sonra yeni okumayı uygular.
func ApplyTelemetry(s State, presence bool, now time.Time, r Rules) (State, []Event) {
	var events []Event
	if s.isStale(now, r.StaleAfter) {
		s, events = Evaluate(s, now, r)
	}
	s = ApplyReading(s, presence, now, r)
	var newEvents []Event
	s, newEvents = Evaluate(s, now, r)
	return s, append(events, newEvents...)
}

// isStale son ölçüm staleAfter'dan eskiyse (veya hiç ölçüm yoksa) true döner.
func (s State) isStale(now time.Time, staleAfter time.Duration) bool {
	return s.LastSeen == nil || now.Sub(*s.LastSeen) > staleAfter
}
