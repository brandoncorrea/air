package postgis_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/suite"

	"bwawan.com/air/internal/postgis/postgistest"
)

// schemaSuite reads one migrated database, which none of its tests change.
type schemaSuite struct {
	suite.Suite
	connection *pgx.Conn
}

func TestSchema(t *testing.T) {
	suite.Run(t, new(schemaSuite))
}

func (s *schemaSuite) SetupSuite() {
	s.connection = postgistest.Connect(s.T(), postgistest.NewDatabase(s.T()))
}

func (s *schemaSuite) TestLateralBoundariesAreGeometryOnSRID4326() {
	var geometryType string
	var srid int
	// PostGIS lists geography columns in another view.
	err := s.connection.QueryRow(s.T().Context(), `
		SELECT type, srid FROM geometry_columns
		WHERE f_table_name = 'airspaces' AND f_geometry_column = 'lateral_boundary'`,
	).Scan(&geometryType, &srid)

	s.Require().NoError(err)
	s.Require().Equal("MULTIPOLYGON", geometryType)
	s.Require().Equal(4326, srid)
}

func (s *schemaSuite) TestASearchByLateralBoundaryHasASpatialIndex() {
	// So small a table is quicker to read whole.
	_, err := s.connection.Exec(s.T().Context(), "SET enable_seqscan = off")
	s.Require().NoError(err)

	rows, err := s.connection.Query(s.T().Context(), `
		EXPLAIN SELECT id FROM airspaces
		WHERE ST_Intersects(lateral_boundary, ST_MakeEnvelope(-98, 39, -97, 40, 4326))`)
	s.Require().NoError(err)
	plan, err := pgx.CollectRows(rows, pgx.RowTo[string])

	s.Require().NoError(err)
	s.Require().Contains(strings.Join(plan, "\n"), "Index Cond: (lateral_boundary && ")
}

func (s *schemaSuite) TestReadingASourcesAirspacesHasAnIndex() {
	_, err := s.connection.Exec(s.T().Context(), "SET enable_seqscan = off")
	s.Require().NoError(err)

	rows, err := s.connection.Query(s.T().Context(),
		"EXPLAIN SELECT id FROM airspaces WHERE source = 'faa-tfr'")
	s.Require().NoError(err)
	plan, err := pgx.CollectRows(rows, pgx.RowTo[string])

	s.Require().NoError(err)
	s.Require().Contains(strings.Join(plan, "\n"), "Index Cond: (source = ")
}

func (s *schemaSuite) TestARowWithoutWhatEveryReadNeedsIsRefused() {
	for column, insert := range map[string]string{
		"lateral_boundary": "INSERT INTO airspaces (source, id, details) VALUES ('faa-tfr', '1', '{}')",
		"details": `INSERT INTO airspaces (source, id, lateral_boundary)
			VALUES ('faa-tfr', '1', ST_GeomFromText('MULTIPOLYGON EMPTY', 4326))`,
		"last_check": "INSERT INTO snapshots (source) VALUES ('faa-tfr')",
	} {
		s.Run(column, func() {
			_, err := s.connection.Exec(s.T().Context(), insert)

			refusal, isRefusal := errors.AsType[*pgconn.PgError](err)
			s.Require().True(isRefusal, "%v", err)
			s.Require().Equal("23502", refusal.Code) // not_null_violation
			s.Require().Equal(column, refusal.ColumnName)
		})
	}
}
