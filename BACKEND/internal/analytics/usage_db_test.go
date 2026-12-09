package analytics

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"smartlibrary/internal/database"
)

// testPool geçici bir şemada migration'ları uygulanmış bir bağlantı havuzu döndürür.
// TEST_DATABASE_URL ayarlı değilse test atlanır (örn. `make db` sonrası
// TEST_DATABASE_URL=$DATABASE_URL go test ./...).
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL ayarlı değil")
	}
	ctx := context.Background()
	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())

	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE") //nolint:errcheck
		admin.Close()
	})

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestUsageAgainstDatabase(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	ist, _ := time.LoadLocation("Europe/Istanbul")
	now := time.Date(2026, 12, 9, 15, 30, 0, 0, ist) // Çarşamba

	// Masa 1 (A): 10:00–12:00 biten oturum. Masa 11 (B): 15:00'ten beri devam ediyor.
	_, err := pool.Exec(ctx, `
		INSERT INTO sessions (desk_id, started_at, ended_at, is_simulated) VALUES
		(1,  $1, $2, false),
		(11, $3, NULL, true)`,
		time.Date(2026, 12, 9, 10, 0, 0, 0, ist), time.Date(2026, 12, 9, 12, 0, 0, 0, ist),
		time.Date(2026, 12, 9, 15, 0, 0, 0, ist))
	if err != nil {
		t.Fatal(err)
	}

	s := NewService(pool, ist)
	s.now = func() time.Time { return now }
	u, err := s.Usage(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if u.Summary.TotalUsageHours != 2.5 {
		t.Errorf("total = %v, beklenen 2.5", u.Summary.TotalUsageHours)
	}
	if u.Summary.AvgSessionMinutes != 75 { // (120 + 30) / 2
		t.Errorf("avg = %v, beklenen 75", u.Summary.AvgSessionMinutes)
	}
	if u.Summary.BusiestZone != "A" || u.Summary.LeastBusyZone != "C" {
		t.Errorf("bölgeler = %s / %s", u.Summary.BusiestZone, u.Summary.LeastBusyZone)
	}
	wantZones := map[string]float64{"A": 2, "B": 0.5, "C": 0}
	for _, z := range u.Zones {
		if z.Hours != wantZones[z.Zone] {
			t.Errorf("bölge %s = %v, beklenen %v", z.Zone, z.Hours, wantZones[z.Zone])
		}
	}

	wantHourly := map[string]int{
		"10:00": 3, // 30 masanın 1'i → %3
		"11:00": 3,
		"15:00": 3, // devam eden saat: geçen 30 dk boyunca 1 masa
	}
	for _, h := range u.Hourly {
		if h.Occupancy != wantHourly[h.Hour] {
			t.Errorf("saat %s = %d, beklenen %d (oturumsuz saatler 0 olmalı)", h.Hour, h.Occupancy, wantHourly[h.Hour])
		}
	}

	// Gelecek günler ve oturumsuz günler 0 olmalı (NULL/GREATEST regresyonu).
	for i, d := range u.Weekly {
		want := 0.0
		if d.Day == "Çar" {
			want = 2.5
		}
		if d.Hours != want {
			t.Errorf("weekly[%d] %s = %v, beklenen %v", i, d.Day, d.Hours, want)
		}
	}
}
