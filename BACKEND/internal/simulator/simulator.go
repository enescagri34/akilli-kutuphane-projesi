// Package simulator gerçek donanımı olmayan sanal masalar için sensör verisi üretir.
// Üretilen veri, gerçek ESP32 verisiyle aynı servis fonksiyonundan geçer ama
// veritabanında is_simulated = true olarak işaretlenir. Gerçek masalara asla dokunmaz.
package simulator

import (
	"context"
	"log/slog"
	"math"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"smartlibrary/internal/analytics"
	"smartlibrary/internal/desk"
)

const meanSessionMinutes = 75.0

type deskSim struct {
	id          int
	present     bool
	breakUntil  time.Time // kısa mola: bu zamana kadar varlık yok ama oturum sürüyor
	temperature float64
	humidity    float64
	light       float64
}

type Simulator struct {
	pool     *pgxpool.Pool
	desks    *desk.Service
	loc      *time.Location
	interval time.Duration
	rng      *rand.Rand
	sims     []*deskSim
}

func New(pool *pgxpool.Pool, desks *desk.Service, loc *time.Location, interval time.Duration) *Simulator {
	return &Simulator{
		pool:     pool,
		desks:    desks,
		loc:      loc,
		interval: interval,
		rng:      rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 313)),
	}
}

// Run ctx iptal edilene kadar her interval'da tüm sanal masalar için bir ölçüm gönderir.
func (s *Simulator) Run(ctx context.Context) {
	if err := s.load(ctx); err != nil {
		slog.Error("simülatör başlatılamadı", "err", err)
		return
	}
	slog.Info("simülatör çalışıyor", "masa", len(s.sims), "aralık", s.interval)

	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		s.step(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (s *Simulator) load(ctx context.Context) error {
	all, err := s.desks.List(ctx)
	if err != nil {
		return err
	}
	now := time.Now().In(s.loc)
	target := TargetOccupancy(now)
	for _, d := range all {
		if !d.IsSimulated {
			continue
		}
		present := d.Status != desk.StatusEmpty
		if d.LastSeen == nil || now.Sub(*d.LastSeen) > 5*time.Minute {
			// İlk açılış veya uzun kesinti: doluluk sıfırdan yavaşça tırmanmasın,
			// masalar saatin beklenen doluluğuyla başlasın.
			present = s.rng.Float64() < target
		}
		sim := &deskSim{
			id:          d.ID,
			present:     present,
			temperature: 21 + s.rng.Float64()*3,
			humidity:    40 + s.rng.Float64()*15,
			light:       1500 + s.rng.Float64()*1500,
		}
		if d.Temperature != nil {
			sim.temperature = *d.Temperature
		}
		if d.Humidity != nil {
			sim.humidity = *d.Humidity
		}
		if d.LightRaw != nil {
			sim.light = float64(*d.LightRaw)
		}
		s.sims = append(s.sims, sim)
	}
	return nil
}

func (s *Simulator) step(ctx context.Context) {
	now := time.Now().In(s.loc)
	target := TargetOccupancy(now)
	stepMin := s.interval.Minutes()
	pLeave := stepMin / meanSessionMinutes
	pArrive := pLeave * target / math.Max(1-target, 0.05)

	for _, d := range s.sims {
		switch {
		case d.present && now.Before(d.breakUntil):
			// molada
		case d.present:
			r := s.rng.Float64()
			if r < pLeave {
				d.present = false
			} else if r < pLeave*2 {
				// Kısa mola (1–8 dk): masa "grace" olur, sonra kişi geri döner.
				d.breakUntil = now.Add(time.Duration(1+s.rng.IntN(8)) * time.Minute)
			}
		default:
			if s.rng.Float64() < pArrive {
				d.present = true
				d.breakUntil = time.Time{}
			}
		}

		d.temperature = clamp(d.temperature+s.rng.NormFloat64()*0.1+(22.5-d.temperature)*0.02, 18, 28)
		d.humidity = clamp(d.humidity+s.rng.NormFloat64()*0.5+(48-d.humidity)*0.02, 30, 70)
		d.light = clamp(d.light+s.rng.NormFloat64()*40+(daylight(now)-d.light)*0.05, 0, 4095)

		temp := math.Round(d.temperature*10) / 10
		hum := math.Round(d.humidity)
		light := int(math.Round(d.light))
		present := d.present && !now.Before(d.breakUntil)

		err := s.desks.Ingest(ctx, desk.Reading{
			DeskID: d.id, Presence: present,
			Temperature: &temp, Humidity: &hum, LightRaw: &light,
		}, true)
		if err != nil && ctx.Err() == nil {
			slog.Warn("simülatör verisi yazılamadı", "masa", d.id, "err", err)
		}
	}
}

// TargetOccupancy saate göre beklenen doluluk oranı (0–1): öğleden sonra zirve, gece boş,
// hafta sonu daha sakin.
func TargetOccupancy(t time.Time) float64 {
	h := float64(t.Hour()) + float64(t.Minute())/60
	if h < 8 || h >= 23 {
		return 0.02
	}
	p := 0.2 + 0.65*math.Exp(-math.Pow(h-15, 2)/18)
	if wd := t.Weekday(); wd == time.Saturday || wd == time.Sunday {
		p *= 0.6
	}
	return p
}

func daylight(t time.Time) float64 {
	h := float64(t.Hour()) + float64(t.Minute())/60
	return 1200 + 1800*math.Max(0, math.Sin((h-6)/14*math.Pi))
}

func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }

// Backfill, hiç sanal oturum yoksa bu haftanın geçmiş sanal oturumlarını üretir;
// böylece yönetici grafikleri sunucu ilk açıldığında da dolu görünür.
func Backfill(ctx context.Context, pool *pgxpool.Pool, loc *time.Location) error {
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sessions WHERE is_simulated)`).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}

	rows, err := pool.Query(ctx, `SELECT id FROM desks WHERE is_simulated ORDER BY id`)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return err
	}

	now := time.Now().In(loc)
	// Canlı simülasyonla çakışmasın diye geçmiş oturumlar biraz önce biter.
	cutoff := now.Add(-5 * time.Minute)
	rng := rand.New(rand.NewPCG(uint64(now.UnixNano()), 7))

	var out [][]any
	for _, b := range analytics.WeekBuckets(now) {
		if !b.Start.Before(cutoff) {
			break
		}
		dayEnd := b.Start.Add(22 * time.Hour)
		for _, id := range ids {
			t := b.Start.Add(8*time.Hour + time.Duration(rng.IntN(60))*time.Minute)
			for {
				// Hedef doluluk yüksekken boşluklar kısalır.
				target := TargetOccupancy(t)
				gapMean := meanSessionMinutes * (1 - target) / math.Max(target, 0.05)
				t = t.Add(time.Duration(rng.ExpFloat64()*gapMean) * time.Minute)
				dur := time.Duration(20+rng.IntN(130)) * time.Minute
				end := t.Add(dur)
				if end.After(dayEnd) || !t.Before(cutoff) {
					break
				}
				if end.After(cutoff) {
					// "Şu an"a uzanan oturum kesilir; grafikte boşluk oluşmaz.
					end = cutoff
				}
				out = append(out, []any{id, t, end, true})
				t = end
			}
		}
	}

	n, err := pool.CopyFrom(ctx, pgx.Identifier{"sessions"},
		[]string{"desk_id", "started_at", "ended_at", "is_simulated"}, pgx.CopyFromRows(out))
	if err != nil {
		return err
	}
	slog.Info("bu hafta için sanal geçmiş oturumlar üretildi", "adet", n)
	return nil
}
