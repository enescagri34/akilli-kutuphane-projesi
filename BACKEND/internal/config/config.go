// Package config ortam değişkenlerinden uygulama ayarlarını okur.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port        string
	DatabaseURL string
	Location    *time.Location // "bugün" / "bu hafta" hesapları bu saat diliminde yapılır

	OccupyConfirm time.Duration // varlık bu kadar kesintisiz sürerse masa "occupied" olur
	GracePeriod   time.Duration // ayrılınca bu kadar "grace" kalır, sonra oturum biter
	StaleAfter    time.Duration // bu kadar veri gelmezse varlık "yok" sayılır
	TickInterval  time.Duration // zaman aşımlarını kontrol eden döngünün aralığı

	DeviceAPIKey string // boş değilse POST /api/desks/telemetry için X-Device-Key zorunlu
	CheckinRequired bool // gerçek masada kırmızı onay için giriş gerekir
	WarningAfter time.Duration // kullanıcı panelinde ayrılma uyarısı

	SimulatorEnabled  bool
	SimulatorInterval time.Duration
	SimulatorBackfill bool
}

func Load() (Config, error) {
	var c Config
	var err error

	c.Port = getenv("PORT", "8080")
	c.DatabaseURL = getenv("DATABASE_URL", "postgres://smartlibrary:smartlibrary@localhost:5433/smartlibrary?sslmode=disable")
	c.DeviceAPIKey = os.Getenv("DEVICE_API_KEY")

	if c.Location, err = time.LoadLocation(getenv("TZ_NAME", "Europe/Istanbul")); err != nil {
		return c, fmt.Errorf("TZ_NAME: %w", err)
	}

	durations := []struct {
		dst *time.Duration
		key string
		def string
	}{
		{&c.OccupyConfirm, "OCCUPY_CONFIRM", "30s"},
		{&c.GracePeriod, "GRACE_PERIOD", "10m"},
		{&c.StaleAfter, "STALE_AFTER", "2m"},
		{&c.TickInterval, "TICK_INTERVAL", "5s"},
		{&c.SimulatorInterval, "SIMULATOR_INTERVAL", "10s"},
		{&c.WarningAfter, "WARNING_AFTER", "30m"},
	}
	for _, d := range durations {
		if *d.dst, err = time.ParseDuration(getenv(d.key, d.def)); err != nil {
			return c, fmt.Errorf("%s: %w", d.key, err)
		}
		if *d.dst <= 0 {
			return c, fmt.Errorf("%s pozitif olmalı", d.key)
		}
	}

	if c.CheckinRequired, err = strconv.ParseBool(getenv("CHECKIN_REQUIRED", "true")); err != nil {
		return c, fmt.Errorf("CHECKIN_REQUIRED: %w", err)
	}
	if c.SimulatorEnabled, err = strconv.ParseBool(getenv("SIMULATOR_ENABLED", "true")); err != nil {
		return c, fmt.Errorf("SIMULATOR_ENABLED: %w", err)
	}
	if c.SimulatorBackfill, err = strconv.ParseBool(getenv("SIMULATOR_BACKFILL", "true")); err != nil {
		return c, fmt.Errorf("SIMULATOR_BACKFILL: %w", err)
	}
	return c, nil
}

func getenv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
