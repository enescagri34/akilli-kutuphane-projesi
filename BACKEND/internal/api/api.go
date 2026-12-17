// Package api HTTP uç noktalarını API_SOZLESMESI.md'ye göre sunar.
package api

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"smartlibrary/internal/analytics"
	"smartlibrary/internal/desk"
	"smartlibrary/internal/checkin"
)

// DeskService ve AnalyticsService, handler'ların veritabanı olmadan test edilebilmesi için arayüzdür.
type DeskService interface {
	Ingest(ctx context.Context, r desk.Reading, simulated bool) error
	List(ctx context.Context) ([]desk.Desk, error)
	Get(ctx context.Context, id int) (desk.Desk, error)
	SessionsSince(ctx context.Context, deskID int, since time.Time) ([]desk.Session, error)
	Ping(ctx context.Context) error
}

type AnalyticsService interface {
	Usage(ctx context.Context) (analytics.Usage, error)
}

type Handler struct {
	Desks        DeskService
	Analytics    AnalyticsService
	Location     *time.Location
	DeviceAPIKey string
	Checkins *checkin.Service
	CheckinRequired bool
	OfflineAfter time.Duration
	Now          func() time.Time
}

func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/healthz", h.health)

	api := r.Group("/api")
	api.POST("/desks/telemetry", h.telemetry)
	api.GET("/desks", h.listDesks)
	api.GET("/desks/:id", h.getDesk)
	api.GET("/desks/:id/sessions", h.deskSessions)
	api.GET("/analytics/usage", h.usage)
	h.initAuth(api)

	r.NoRoute(func(c *gin.Context) { fail(c, http.StatusNotFound, "bulunamadı") })
	return r
}

// ---- JSON şekilleri ----

type deskJSON struct {
	ID          int         `json:"id"`
	Zone        string      `json:"zone"`
	DeskNumber  string      `json:"desk_number"`
	Status        desk.Status `json:"status"`
	DisplayStatus string    `json:"display_status"` // pending veya offline da olabilir.
	IsSimulated  bool      `json:"is_simulated"`
	CheckinActive bool `json:"checkin_active"`
	Presence      bool      `json:"presence"`
	Temperature *float64    `json:"temperature"` // hiç ölçüm yoksa null
	Humidity    *float64    `json:"humidity"`
	LightRaw    *int        `json:"light_raw"`
	LastSeen    *string     `json:"last_seen"`
}

type sessionJSON struct {
	ID              int64   `json:"id"`
	DeskID          int     `json:"desk_id"`
	StartedAt       string  `json:"started_at"`
	EndedAt         *string `json:"ended_at"`
	DurationMinutes int     `json:"duration_minutes"`
}

type telemetryRequest struct {
	DeskID      *int     `json:"desk_id"`
	Presence    *bool    `json:"presence"`
	Temperature *float64 `json:"temperature"`
	Humidity    *float64 `json:"humidity"`
	LightRaw    *int     `json:"light_raw"`
}

func isoTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// Kalici durum makinesi empty/occupied/grace kalir. Kisa sureli fiziksel
// varlik dogrulamasini (empty + presence) API sunumunda "pending" olarak ayiririz.
func displayStatus(d desk.Desk) string {
	if d.Status == desk.StatusEmpty && d.Presence {
		return "pending"
	}
	return string(d.Status)
}

func (h *Handler) effectiveStatus(d desk.Desk) string {
	threshold := h.OfflineAfter
	if threshold <= 0 { threshold = 2 * time.Minute }
	if d.LastSeen == nil || h.Now().Sub(*d.LastSeen) > threshold { return "offline" }
	if h.CheckinRequired && !d.IsSimulated {
		if d.HasActiveCheckin && d.Status == desk.StatusEmpty { return "grace" }
		if d.Status == desk.StatusOccupied && !d.HasActiveCheckin { return "pending" }
	}
	return displayStatus(d)
}

func (h *Handler) toDeskJSON(d desk.Desk) deskJSON {
	out := deskJSON{
		ID: d.ID, Zone: d.Zone, DeskNumber: d.DeskNumber, Status: d.Status,
		DisplayStatus: h.effectiveStatus(d), IsSimulated: d.IsSimulated,
		CheckinActive: d.HasActiveCheckin, Presence: d.Presence,
		Temperature: d.Temperature, Humidity: d.Humidity, LightRaw: d.LightRaw,
	}
	if d.LastSeen != nil {
		s := isoTime(*d.LastSeen)
		out.LastSeen = &s
	}
	return out
}

// ---- handler'lar ----

func (h *Handler) health(c *gin.Context) {
	if err := h.Desks.Ping(c.Request.Context()); err != nil {
		fail(c, http.StatusServiceUnavailable, "veritabanına ulaşılamıyor")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) telemetry(c *gin.Context) {
	if h.DeviceAPIKey != "" &&
		subtle.ConstantTimeCompare([]byte(c.GetHeader("X-Device-Key")), []byte(h.DeviceAPIKey)) != 1 {
		fail(c, http.StatusUnauthorized, "geçersiz cihaz anahtarı")
		return
	}

	var req telemetryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "geçersiz JSON")
		return
	}
	if msg := validateTelemetry(req); msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}

	err := h.Desks.Ingest(c.Request.Context(), desk.Reading{
		DeskID: *req.DeskID, Presence: *req.Presence,
		Temperature: req.Temperature, Humidity: req.Humidity, LightRaw: req.LightRaw,
	}, false)
	switch {
	case errors.Is(err, desk.ErrNotFound):
		fail(c, http.StatusNotFound, err.Error())
	case errors.Is(err, desk.ErrSimulatedDesk):
		fail(c, http.StatusConflict, err.Error())
	case err != nil:
		internal(c, err)
	default:
		c.Status(http.StatusNoContent)
	}
}

func validateTelemetry(r telemetryRequest) string {
	switch {
	case r.DeskID == nil:
		return "desk_id zorunlu"
	case r.Presence == nil:
		return "presence zorunlu"
	case r.Temperature != nil && (math.IsNaN(*r.Temperature) || *r.Temperature < -40 || *r.Temperature > 80):
		return "temperature -40 ile 80 arasında olmalı"
	case r.Humidity != nil && (math.IsNaN(*r.Humidity) || *r.Humidity < 0 || *r.Humidity > 100):
		return "humidity 0 ile 100 arasında olmalı"
	case r.LightRaw != nil && (*r.LightRaw < 0 || *r.LightRaw > 4095):
		return "light_raw 0 ile 4095 arasında olmalı"
	}
	return ""
}

func (h *Handler) listDesks(c *gin.Context) {
	desks, err := h.Desks.List(c.Request.Context())
	if err != nil {
		internal(c, err)
		return
	}
	out := make([]deskJSON, len(desks))
	for i, d := range desks {
		out[i] = h.toDeskJSON(d)
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) getDesk(c *gin.Context) {
	id, ok := deskID(c)
	if !ok {
		return
	}
	d, err := h.Desks.Get(c.Request.Context(), id)
	if errors.Is(err, desk.ErrNotFound) {
		fail(c, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, h.toDeskJSON(d))
}

// deskSessions masanın bugünkü oturumlarını (bugün devam etmiş olanlar) en yenisi önce döndürür.
func (h *Handler) deskSessions(c *gin.Context) {
	id, ok := deskID(c)
	if !ok {
		return
	}
	now := h.Now().In(h.Location)
	sessions, err := h.Desks.SessionsSince(c.Request.Context(), id, analytics.StartOfDay(now))
	if errors.Is(err, desk.ErrNotFound) {
		fail(c, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		internal(c, err)
		return
	}

	out := make([]sessionJSON, len(sessions))
	for i, s := range sessions {
		end := now
		j := sessionJSON{ID: s.ID, DeskID: s.DeskID, StartedAt: isoTime(s.StartedAt)}
		if s.EndedAt != nil {
			end = *s.EndedAt
			e := isoTime(end)
			j.EndedAt = &e
		}
		j.DurationMinutes = max(0, int(math.Round(end.Sub(s.StartedAt).Minutes())))
		out[i] = j
	}
	c.JSON(http.StatusOK, out)
}

func (h *Handler) usage(c *gin.Context) {
	u, err := h.Analytics.Usage(c.Request.Context())
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

// ---- yardımcılar ----

func deskID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		fail(c, http.StatusBadRequest, "geçersiz masa kimliği")
		return 0, false
	}
	return id, true
}

func fail(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": msg})
}

func internal(c *gin.Context, err error) {
	slog.Error("istek başarısız", "path", c.FullPath(), "err", err)
	fail(c, http.StatusInternalServerError, "sunucu hatası")
}
