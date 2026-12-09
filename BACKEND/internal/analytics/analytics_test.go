package analytics

import (
	"testing"
	"time"
)

func TestPeakHour(t *testing.T) {
	hourly := []HourlyOccupancy{{"08:00", 10}, {"14:00", 80}, {"15:00", 80}, {"22:00", 5}}
	if got := PeakHour(hourly); got != "14:00 – 15:00" {
		t.Fatalf("PeakHour = %q", got)
	}
	if got := PeakHour([]HourlyOccupancy{{"22:00", 5}}); got != "22:00 – 23:00" {
		t.Fatalf("PeakHour = %q", got)
	}
	if got := PeakHour([]HourlyOccupancy{{"08:00", 0}}); got != NoData {
		t.Fatalf("boş gün için %q, beklenen %q", got, NoData)
	}
}

func TestBusiestAndLeast(t *testing.T) {
	b, l := BusiestAndLeast([]ZoneUsage{{"A", 3}, {"B", 9}, {"C", 1}})
	if b != "B" || l != "C" {
		t.Fatalf("= %s, %s", b, l)
	}
	b, l = BusiestAndLeast([]ZoneUsage{{"A", 0}, {"B", 0}})
	if b != NoData || l != NoData {
		t.Fatalf("boş gün = %s, %s", b, l)
	}
}

func TestHourBuckets(t *testing.T) {
	ist, _ := time.LoadLocation("Europe/Istanbul")
	day := time.Date(2026, 12, 9, 0, 0, 0, 0, ist)
	b := HourBuckets(day)
	if len(b) != 15 {
		t.Fatalf("len = %d, beklenen 15 (08:00–22:00)", len(b))
	}
	if b[0].Start.Format("15:04") != "08:00" || b[14].Start.Format("15:04") != "22:00" {
		t.Fatalf("aralık = %s–%s", b[0].Start, b[14].Start)
	}
}

func TestWeekBucketsStartOnMonday(t *testing.T) {
	ist, _ := time.LoadLocation("Europe/Istanbul")
	for _, now := range []time.Time{
		time.Date(2026, 12, 9, 15, 0, 0, 0, ist),  // Çarşamba
		time.Date(2026, 12, 7, 0, 30, 0, 0, ist),  // Pazartesi
		time.Date(2026, 12, 13, 23, 0, 0, 0, ist), // Pazar
	} {
		w := WeekBuckets(now)
		if w[0].Start.Weekday() != time.Monday || !w[0].Start.Equal(time.Date(2026, 12, 7, 0, 0, 0, 0, ist)) {
			t.Fatalf("%v için hafta başı %v", now, w[0].Start)
		}
		if w[6].Start.Weekday() != time.Sunday {
			t.Fatalf("son gün %v", w[6].Start.Weekday())
		}
	}
}

func TestOccupancyPercent(t *testing.T) {
	start := time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC)
	b := Bucket{start, start.Add(time.Hour)}
	// 30 masa, tam saat boyunca 15 masa dolu → %50
	if got := occupancyPercent(15*3600, 30, b, start.Add(2*time.Hour)); got != 50 {
		t.Fatalf("= %d", got)
	}
	// Devam eden saat: 30 dk geçti, 15 masa boyunca dolu → yine %50
	if got := occupancyPercent(15*1800, 30, b, start.Add(30*time.Minute)); got != 50 {
		t.Fatalf("devam eden saat = %d", got)
	}
	// Gelecek saat → 0
	if got := occupancyPercent(0, 30, b, start.Add(-time.Hour)); got != 0 {
		t.Fatalf("gelecek saat = %d", got)
	}
}
