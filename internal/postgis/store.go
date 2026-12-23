package postgis

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/snapshot"
)

// Store holds the last snapshot of each source registered with it, in a database that Migrate
// has run on. Goroutines can share one, and stores can share a database.
type Store struct {
	registry snapshot.Registry
	database *pgxpool.Pool
	codec    codec
}

func NewStore(database *pgxpool.Pool, registrations ...snapshot.Registration) (*Store, error) {
	registry, err := snapshot.NewRegistry(registrations...)
	if err != nil {
		return nil, err
	}
	return &Store{registry: registry, database: database, codec: newCodec()}, nil
}

// Read returns the last snapshot of source. It fails with ErrStale or ErrNeverLoaded unless
// that is fresh as the read starts, and with the database's error when it can't read it all.
func (s *Store) Read(ctx context.Context, source airspace.Source) (snapshot.Snapshot, error) {
	var last snapshot.Snapshot
	// A swap between the two queries would otherwise pair one load with another's airspaces.
	oneView := pgx.TxOptions{IsoLevel: pgx.RepeatableRead}
	err := pgx.BeginTxFunc(ctx, s.database, oneView, func(tx pgx.Tx) error {
		load, err := readLoad(ctx, tx, source)
		if err != nil {
			return err
		}
		if err := s.registry.CheckFresh(source, load); err != nil {
			return err
		}
		airspaces, err := s.readAirspaces(ctx, tx, source)
		if err != nil {
			return err
		}
		last = snapshot.New(load, airspaces)
		return nil
	})
	if err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("read %q: %w", source, err)
	}
	return last, nil
}

// readLoad returns the zero load for a source that never loaded.
func readLoad(ctx context.Context, tx pgx.Tx, source airspace.Source) (airspace.Load, error) {
	var edition *time.Time
	var lastCheck time.Time
	err := tx.QueryRow(ctx, "SELECT edition, last_check FROM snapshots WHERE source = $1", source).
		Scan(&edition, &lastCheck)
	if errors.Is(err, pgx.ErrNoRows) {
		return airspace.Load{}, nil
	}
	if err != nil {
		return airspace.Load{}, err
	}
	if edition == nil {
		return airspace.NewLoad(lastCheck), nil
	}
	return airspace.NewEditionLoad(*edition, lastCheck)
}

func (s *Store) readAirspaces(
	ctx context.Context, tx pgx.Tx, source airspace.Source,
) ([]airspace.Airspace, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, ST_AsBinary(lateral_boundary), details FROM airspaces WHERE source = $1`, source)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, s.codec.readAirspace)
}

// Swap replaces the last snapshot of source with next, in one transaction, so a reader sees
// one or the other. It refuses what snapshot.Store's does, and leaves the same checks to its
// caller.
func (s *Store) Swap(ctx context.Context, source airspace.Source, next snapshot.Snapshot) error {
	if err := s.registry.CheckSwap(source, next.Load()); err != nil {
		return fmt.Errorf("swap %q: %w", source, err)
	}
	err := pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		return s.replace(ctx, tx, source, next)
	})
	if err != nil {
		return fmt.Errorf("swap %q: %w", source, err)
	}
	return nil
}

func (s *Store) replace(
	ctx context.Context, tx pgx.Tx, source airspace.Source, next snapshot.Snapshot,
) error {
	// The load goes first. Its row's lock makes swaps of one source take turns, so that each
	// deletes every airspace the one before it wrote.
	if err := writeLoad(ctx, tx, source, next.Load()); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM airspaces WHERE source = $1", source); err != nil {
		return err
	}
	return s.writeAirspaces(ctx, tx, source, next)
}

func writeLoad(ctx context.Context, tx pgx.Tx, source airspace.Source, load airspace.Load) error {
	var edition *time.Time
	if takesEffect, hasEdition := load.Edition(); hasEdition {
		edition = &takesEffect
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO snapshots (source, edition, last_check) VALUES ($1, $2, $3)
		ON CONFLICT (source) DO UPDATE
		SET edition = excluded.edition, last_check = excluded.last_check`,
		source, edition, load.LastCheck())
	return err
}

func (s *Store) writeAirspaces(
	ctx context.Context, tx pgx.Tx, source airspace.Source, next snapshot.Snapshot,
) error {
	nextAirspace, stop := iter.Pull(next.Airspaces())
	defer stop()

	rows := pgx.CopyFromFunc(func() ([]any, error) {
		a, isAnother := nextAirspace()
		if !isAnother {
			return nil, nil
		}
		details, err := s.codec.encodeDetails(a)
		if err != nil {
			return nil, fmt.Errorf("write airspace %s: %w", a.ID(), err)
		}
		return []any{source, a.ID(), a.LateralBoundary().WKB(), details}, nil
	})
	_, err := tx.CopyFrom(ctx, pgx.Identifier{"airspaces"},
		[]string{"source", "id", "lateral_boundary", "details"}, rows)

	if refusal, isRefusal := errors.AsType[*pgconn.PgError](err); isRefusal &&
		refusal.ConstraintName == "airspaces_pkey" {
		return snapshot.ErrRepeatedID
	}
	return err
}
