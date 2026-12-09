// Package analytics yönetici paneli istatistiklerini (GET /api/analytics/usage) hesaplar.
// Tüm hesaplar oturumların ilgili zaman aralığıyla çakışan süresi üzerinden yapılır;
// devam eden oturumlar "şu an"a kadar sayılır.
package analytics

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	FirstHour = 8  // hourly grafiği 08:00'de başlar
	LastHour  = 22 // ... ve 22:00 dilimiyle biter (dahil)
	NoData    = "—"
)

var DayLabels = [7]string{"Pzt", "Sal", "Çar", "Per", "Cum", "Cmt", "Paz"}

type Summary struct {
	TotalUsageHours   float64 `json:"total_usage_hours"`
	PeakHour          string  `json:"peak_hour"`
	AvgSessionMinutes int     `json:"avg_session_minutes"`
	BusiestZone       string  `json:"busiest_zone"`
	LeastBusyZone     string  `json:"least_busy_zone"`
}

type HourlyOccupancy struct {
	Hour      string `json:"hour"`
	Occupancy int    `json:"occupancy"`
}

type ZoneUsage struct {
	Zone  string  `json:"zone"`
	Hours float64 `json:"hours"`
}

type DailyUsage struct {
	Day   string  `json:"day"`
	Hours float64 `json:"hours"`
}

type Usage struct {
	Summary Summary           `json:"summary"`
	Hourly  []HourlyOccupancy `json:"hourly"`
	Zones   []ZoneUsage       `json:"zones"`
	Weekly  []DailyUsage      `json:"weekly"`
}

type Service struct {
	pool *pgxpool.Pool
	loc  *time.Location
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool, loc *time.Location) *Service {
	return &Service{pool: pool, loc: loc, now: time.Now}
}

// Bucket [Start, End) zaman dilimi.
type Bucket struct{ Start, End time.Time }

func (s *Service) Usage(ctx context.Context) (Usage, error) {
	now := s.now().In(s.loc)
	dayStart := StartOfDay(now)
	dayEnd := dayStart.AddDate(0, 0, 1)

	var deskCount int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM desks`).Scan(&deskCount); err != nil {
		return Usage{}, err
	}

	// Saatlik doluluk
	hours := HourBuckets(dayStart)
	hourSecs, err := s.overlapSeconds(ctx, hours, now)
	if err != nil {
		return Usage{}, err
	}
	hourly := make([]HourlyOccupancy, len(hours))
	for i, b := range hours {
		hourly[i] = HourlyOccupancy{
			Hour:      b.Start.Format("15:04"),
			Occupancy: occupancyPercent(hourSecs[i], deskCount, b, now),
		}
	}

	// Haftalık kullanım
	days := WeekBuckets(now)
	daySecs, err := s.overlapSeconds(ctx, days, now)
	if err != nil {
		return Usage{}, err
	}
	weekly := make([]DailyUsage, len(days))
	for i := range days {
		weekly[i] = DailyUsage{Day: DayLabels[i], Hours: toHours(daySecs[i])}
	}

	// Bölgeler
	zones, err := s.zoneUsage(ctx, dayStart, dayEnd, now)
	if err != nil {
		return Usage{}, err
	}
	busiest, least := BusiestAndLeast(zones)

	var total float64
	for _, z := range zones {
		total += z.Hours
	}

	var avgSecs *float64
	if err := s.pool.QueryRow(ctx, `
		SELECT avg(EXTRACT(EPOCH FROM COALESCE(ended_at, $2) - started_at))::float8
		FROM sessions WHERE started_at >= $1 AND started_at < $2`,
		dayStart, now).Scan(&avgSecs); err != nil {
		return Usage{}, err
	}
	avgMinutes := 0
	if avgSecs != nil {
		avgMinutes = int(math.Round(*avgSecs / 60))
	}

	return Usage{
		Summary: Summary{
			TotalUsageHours:   round1(total),
			PeakHour:          PeakHour(hourly),
			AvgSessionMinutes: avgMinutes,
			BusiestZone:       busiest,
			LeastBusyZone:     least,
		},
		Hourly: hourly,
		Zones:  zones,
		Weekly: weekly,
	}, nil
}

// Not: GREATEST/LEAST NULL'ları yok saydığından, LEFT JOIN'de eşleşmeyen satırlar
// FILTER ile dışlanmalı; yoksa boş dilim "now - dilim başı" kadar süre alır.

// overlapSeconds her zaman dilimi için tüm oturumların o dilimle çakışan toplam süresini (sn) verir.
func (s *Service) overlapSeconds(ctx context.Context, buckets []Bucket, now time.Time) ([]float64, error) {
	starts := make([]time.Time, len(buckets))
	ends := make([]time.Time, len(buckets))
	for i, b := range buckets {
		starts[i], ends[i] = b.Start, b.End
	}
	rows, err := s.pool.Query(ctx, `
		SELECT COALESCE(sum(EXTRACT(EPOCH FROM
		           LEAST(COALESCE(s.ended_at, $3), b.e) - GREATEST(s.started_at, b.s)))
		         FILTER (WHERE s.id IS NOT NULL), 0)::float8
		FROM unnest($1::timestamptz[], $2::timestamptz[]) WITH ORDINALITY AS b(s, e, idx)
		LEFT JOIN sessions s
		       ON s.started_at < b.e AND COALESCE(s.ended_at, $3) > b.s
		GROUP BY b.idx
		ORDER BY b.idx`, starts, ends, now)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[float64])
	if err != nil {
		return nil, err
	}
	if len(out) != len(buckets) {
		return nil, fmt.Errorf("beklenmeyen satır sayısı: %d", len(out))
	}
	return out, nil
}

func (s *Service) zoneUsage(ctx context.Context, from, to, now time.Time) ([]ZoneUsage, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.zone,
		       COALESCE(sum(EXTRACT(EPOCH FROM
		           LEAST(COALESCE(s.ended_at, $3), $2) - GREATEST(s.started_at, $1)))
		         FILTER (WHERE s.id IS NOT NULL), 0)::float8
		FROM desks d
		LEFT JOIN sessions s
		       ON s.desk_id = d.id AND s.started_at < $2 AND COALESCE(s.ended_at, $3) > $1
		GROUP BY d.zone
		ORDER BY d.zone`, from, to, now)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (ZoneUsage, error) {
		var z ZoneUsage
		var secs float64
		err := row.Scan(&z.Zone, &secs)
		z.Hours = toHours(secs)
		return z, err
	})
}

// StartOfDay t'nin kendi saat dilimindeki gün başlangıcı.
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// HourBuckets gün içindeki FirstHour..LastHour saat dilimleri.
func HourBuckets(dayStart time.Time) []Bucket {
	var out []Bucket
	y, m, d := dayStart.Date()
	for h := FirstHour; h <= LastHour; h++ {
		start := time.Date(y, m, d, h, 0, 0, 0, dayStart.Location())
		out = append(out, Bucket{start, start.Add(time.Hour)})
	}
	return out
}

// WeekBuckets t'nin içinde bulunduğu haftanın Pazartesi–Pazar gün dilimleri.
func WeekBuckets(t time.Time) []Bucket {
	day := StartOfDay(t)
	offset := (int(day.Weekday()) + 6) % 7 // Pazartesi = 0
	monday := day.AddDate(0, 0, -offset)
	out := make([]Bucket, 7)
	for i := range out {
		start := monday.AddDate(0, 0, i)
		out[i] = Bucket{start, start.AddDate(0, 0, 1)}
	}
	return out
}

// occupancyPercent: dilimin geçmiş kısmında masaların yüzde kaçının kullanıldığı.
// Devam eden saat için yalnızca geçen süre paydaya girer; gelecek saatler 0'dır.
func occupancyPercent(secs float64, deskCount int, b Bucket, now time.Time) int {
	end := b.End
	if now.Before(end) {
		end = now
	}
	elapsed := end.Sub(b.Start).Seconds()
	if deskCount == 0 || elapsed <= 0 {
		return 0
	}
	p := int(math.Round(secs / (float64(deskCount) * elapsed) * 100))
	return max(0, min(100, p))
}

// PeakHour en yoğun saati "14:00 – 15:00" biçiminde döndürür; hiç kullanım yoksa NoData.
func PeakHour(hourly []HourlyOccupancy) string {
	best := -1
	for i, h := range hourly {
		if h.Occupancy > 0 && (best < 0 || h.Occupancy > hourly[best].Occupancy) {
			best = i
		}
	}
	if best < 0 {
		return NoData
	}
	var h int
	fmt.Sscanf(hourly[best].Hour, "%d", &h) //nolint:errcheck
	return fmt.Sprintf("%02d:00 – %02d:00", h, (h+1)%24)
}

// BusiestAndLeast en çok ve en az kullanılan bölgeleri döndürür; hiç kullanım yoksa NoData.
func BusiestAndLeast(zones []ZoneUsage) (string, string) {
	var total float64
	for _, z := range zones {
		total += z.Hours
	}
	if len(zones) == 0 || total == 0 {
		return NoData, NoData
	}
	sorted := append([]ZoneUsage(nil), zones...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Hours > sorted[j].Hours })
	return sorted[0].Zone, sorted[len(sorted)-1].Zone
}

func toHours(secs float64) float64 { return round1(secs / 3600) }
func round1(x float64) float64     { return math.Round(x*10) / 10 }
