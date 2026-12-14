package desk

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("masa bulunamadı")
	ErrSimulatedDesk = errors.New("sanal masaya cihaz verisi gönderilemez")
	ErrRealDesk      = errors.New("simülatör gerçek masaya veri yazamaz")
)

// Reading tek bir sensör ölçümü. Sıcaklık/nem/ışık okunamadıysa nil olabilir;
// o zaman masanın son bilinen değeri korunur.
type Reading struct {
	DeskID      int
	Presence    bool
	Temperature *float64
	Humidity    *float64
	LightRaw    *int
}

// Desk API'nin döndürdüğü masa bilgisi.
type Desk struct {
	ID          int
	Zone        string
	DeskNumber  string
	IsSimulated bool
	Status      Status
	Presence    bool
	Temperature *float64
	Humidity    *float64
	LightRaw    *int
	LastSeen    *time.Time
}

type Session struct {
	ID        int64
	DeskID    int
	StartedAt time.Time
	EndedAt   *time.Time
}

type Service struct {
	pool  *pgxpool.Pool
	rules Rules
	now   func() time.Time
}

func NewService(pool *pgxpool.Pool, rules Rules) *Service {
	return &Service{pool: pool, rules: rules, now: time.Now}
}

// Ingest bir ölçümü kaydeder ve masanın durumunu günceller.
// simulated, verinin simülatörden mi gerçek cihazdan mı geldiğini belirtir;
// gerçek ve sanal masalar birbirine karışmasın diye masanın türüyle eşleşmelidir.
func (s *Service) Ingest(ctx context.Context, r Reading, simulated bool) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		now := s.now()
		st, isSim, err := lockDesk(ctx, tx, r.DeskID)
		if err != nil {
			return err
		}
		if isSim && !simulated {
			return ErrSimulatedDesk
		}
		if !isSim && simulated {
			return ErrRealDesk
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO telemetry (desk_id, presence, temperature, humidity, light_raw, is_simulated, recorded_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			r.DeskID, r.Presence, r.Temperature, r.Humidity, r.LightRaw, isSim, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE desks SET
				temperature = COALESCE($2, temperature),
				humidity    = COALESCE($3, humidity),
				light_raw   = COALESCE($4, light_raw)
			WHERE id = $1`,
			r.DeskID, r.Temperature, r.Humidity, r.LightRaw); err != nil {
			return err
		}

		st = ApplyReading(st, r.Presence, now, s.rules)
		st, events := Evaluate(st, now, s.rules)
		return saveState(ctx, tx, r.DeskID, isSim, st, events)
	})
}

// Tick veri gelmese de zaman aşımlarını (30 sn doğrulama, 10 dk bekleme, kesilen veri)
// işler. Arka planda periyodik olarak çağrılır.
func (s *Service) Tick(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `SELECT id FROM desks WHERE status <> 'empty' OR presence ORDER BY id`)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return err
	}

	for _, id := range ids {
		err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			st, isSim, err := lockDesk(ctx, tx, id)
			if err != nil {
				return err
			}
			next, events := Evaluate(st, s.now(), s.rules)
			// Durum aynı kalsa bile stale verinin presence=true kalmasını engelle.
			if next.Status == st.Status && next.Presence == st.Presence && len(events) == 0 {
				return nil
			}
			return saveState(ctx, tx, id, isSim, next, events)
		})
		if err != nil {
			return fmt.Errorf("masa %d: %w", id, err)
		}
	}
	return nil
}

func lockDesk(ctx context.Context, tx pgx.Tx, id int) (State, bool, error) {
	var st State
	var isSim bool
	err := tx.QueryRow(ctx, `
		SELECT status, presence, presence_since, grace_since, last_seen, is_simulated
		FROM desks WHERE id = $1 FOR UPDATE`, id,
	).Scan(&st.Status, &st.Presence, &st.PresenceSince, &st.GraceSince, &st.LastSeen, &isSim)
	if errors.Is(err, pgx.ErrNoRows) {
		return st, false, ErrNotFound
	}
	return st, isSim, err
}

func saveState(ctx context.Context, tx pgx.Tx, id int, isSim bool, st State, events []Event) error {
	for _, ev := range events {
		var err error
		switch ev.Kind {
		case SessionStarted:
			_, err = tx.Exec(ctx,
				`INSERT INTO sessions (desk_id, started_at, is_simulated) VALUES ($1, $2, $3)`,
				id, ev.At, isSim)
		case SessionEnded:
			// ended_at, started_at'tan önce olamaz (CHECK kısıtı).
			_, err = tx.Exec(ctx,
				`UPDATE sessions SET ended_at = GREATEST($2, started_at) WHERE desk_id = $1 AND ended_at IS NULL`,
				id, ev.At)
		}
		if err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `
		UPDATE desks SET status = $2, presence = $3, presence_since = $4, grace_since = $5, last_seen = $6
		WHERE id = $1`,
		id, st.Status, st.Presence, st.PresenceSince, st.GraceSince, st.LastSeen)
	return err
}

const deskColumns = `id, zone, desk_number, is_simulated, status, presence, temperature, humidity, light_raw, last_seen`

func scanDesk(row pgx.CollectableRow) (Desk, error) {
	var d Desk
	err := row.Scan(&d.ID, &d.Zone, &d.DeskNumber, &d.IsSimulated, &d.Status, &d.Presence,
		&d.Temperature, &d.Humidity, &d.LightRaw, &d.LastSeen)
	return d, err
}

func (s *Service) List(ctx context.Context) ([]Desk, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+deskColumns+` FROM desks ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanDesk)
}

func (s *Service) Get(ctx context.Context, id int) (Desk, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+deskColumns+` FROM desks WHERE id = $1`, id)
	if err != nil {
		return Desk{}, err
	}
	d, err := pgx.CollectExactlyOneRow(rows, scanDesk)
	if errors.Is(err, pgx.ErrNoRows) {
		return Desk{}, ErrNotFound
	}
	return d, err
}

// SessionsSince masanın since'den sonra devam etmiş oturumlarını (en yenisi önce) döndürür.
func (s *Service) SessionsSince(ctx context.Context, deskID int, since time.Time) ([]Session, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM desks WHERE id = $1)`, deskID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, desk_id, started_at, ended_at FROM sessions
		WHERE desk_id = $1 AND (ended_at IS NULL OR ended_at > $2)
		ORDER BY started_at DESC`, deskID, since)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Session, error) {
		var x Session
		err := row.Scan(&x.ID, &x.DeskID, &x.StartedAt, &x.EndedAt)
		return x, err
	})
}

func (s *Service) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }
