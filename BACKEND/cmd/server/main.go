// SmartLibrary backend sunucusu.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"smartlibrary/internal/analytics"
	"smartlibrary/internal/api"
	"smartlibrary/internal/config"
	"smartlibrary/internal/database"
	"smartlibrary/internal/desk"
	"smartlibrary/internal/checkin"
	"smartlibrary/internal/simulator"
)

func main() {
	if err := run(); err != nil {
		slog.Error("sunucu durdu", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}

	desks := desk.NewService(pool, desk.Rules{
		OccupyConfirm: cfg.OccupyConfirm,
		GracePeriod:   cfg.GracePeriod,
		StaleAfter:    cfg.StaleAfter,
	})

	// Zaman aşımları (30 sn doğrulama, bekleme süresi, kesilen veri) veri gelmese de işlensin.
	go func() {
		t := time.NewTicker(cfg.TickInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := desks.Tick(ctx); err != nil && ctx.Err() == nil {
					slog.Error("durum kontrolü başarısız", "err", err)
				}
			}
		}
	}()

	if cfg.SimulatorEnabled {
		if cfg.SimulatorBackfill {
			if err := simulator.Backfill(ctx, pool, cfg.Location); err != nil {
				slog.Error("geçmiş sanal veri üretilemedi", "err", err)
			}
		}
		go simulator.New(pool, desks, cfg.Location, cfg.SimulatorInterval).Run(ctx)
	}

	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	h := &api.Handler{
		Desks:        desks,
		Analytics:    analytics.NewService(pool, cfg.Location),
		Location:     cfg.Location,
		DeviceAPIKey: cfg.DeviceAPIKey,
		Checkins: checkin.New(pool, cfg.StaleAfter, cfg.WarningAfter),
		CheckinRequired: cfg.CheckinRequired,
		OfflineAfter: cfg.StaleAfter,
		Now:          time.Now,
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           h.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		slog.Info("sunucu dinliyor", "addr", srv.Addr, "simülatör", cfg.SimulatorEnabled,
			"cihaz_anahtarı", cfg.DeviceAPIKey != "")
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("kapanıyor")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
