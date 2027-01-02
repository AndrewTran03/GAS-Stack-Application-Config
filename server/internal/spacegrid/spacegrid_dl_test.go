package spacegrid_test

import (
	"context"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/spacegrid"
)

func setupSpaceGridTestSQLite(t *testing.T) spacegrid.SpaceGridDL {
	t.Helper()

	sqlxDB, err := sqlx.Open("sqlite", ":memory:")
	require.NoError(t, err)
	sqlxDB.SetMaxOpenConns(1)

	t.Cleanup(func() {
		_ = sqlxDB.Close()
	})

	_, err = sqlxDB.Exec(`
		CREATE TABLE space_rows (
			id TEXT PRIMARY KEY,
			mission TEXT NOT NULL,
			company TEXT NOT NULL,
			location TEXT NOT NULL,
			date DATETIME NOT NULL,
			time TEXT NOT NULL,
			rocket TEXT NOT NULL,
			price REAL NOT NULL,
			successful BOOLEAN NOT NULL DEFAULT FALSE
		)
	`)
	require.NoError(t, err)

	return spacegrid.NewSpaceGridDL(sqlxDB)
}

func TestSpaceGridDLWithSQLiteTransactions(t *testing.T) {
	ctx := context.Background()

	t.Run("CRUD lifecycle commits cleanly", func(t *testing.T) {
		dl := setupSpaceGridTestSQLite(t)

		launchDate := time.Date(2024, 9, 28, 0, 0, 0, 0, time.UTC)
		inserted, err := dl.InsertSpaceRow(ctx, spacegrid.SpaceRow{
			ID:         "space-1",
			Mission:    "Crew-9",
			Company:    "SpaceX",
			Location:   "Cape Canaveral, FL, USA",
			Date:       launchDate,
			Time:       "17:17:00 UTC",
			Rocket:     "Falcon 9",
			Price:      55_000_000,
			Successful: true,
		})
		require.NoError(t, err)
		require.Equal(t, "space-1", inserted.ID)

		rows, err := dl.GetSpaceRows(ctx)
		require.NoError(t, err)
		require.Len(t, rows, 1)
		require.Equal(t, "Crew-9", rows[0].Mission)

		updated, err := dl.UpdateSpaceRow(ctx, spacegrid.SpaceRow{
			ID:         "space-1",
			Mission:    "Crew-9 Updated",
			Company:    "SpaceX",
			Location:   "Cape Canaveral, FL, USA",
			Date:       launchDate,
			Time:       "17:30:00 UTC",
			Rocket:     "Falcon 9",
			Price:      56_000_000,
			Successful: true,
		})
		require.NoError(t, err)
		require.Equal(t, "Crew-9 Updated", updated.Mission)

		fetched, err := dl.GetSpaceRowByID(ctx, "space-1")
		require.NoError(t, err)
		require.Equal(t, "Crew-9 Updated", fetched.Mission)

		deletedID, err := dl.DeleteSpaceRow(ctx, "space-1")
		require.NoError(t, err)
		require.Equal(t, "space-1", deletedID)

		remaining, err := dl.GetSpaceRows(ctx)
		require.NoError(t, err)
		require.Empty(t, remaining)
	})

	t.Run("failed writes roll back cleanly without leaking open transactions", func(t *testing.T) {
		dl := setupSpaceGridTestSQLite(t)

		launchDate := time.Date(2024, 9, 28, 0, 0, 0, 0, time.UTC)
		_, err := dl.InsertSpaceRow(ctx, spacegrid.SpaceRow{
			ID:         "space-1",
			Mission:    "Crew-9",
			Company:    "SpaceX",
			Location:   "Cape Canaveral, FL, USA",
			Date:       launchDate,
			Time:       "17:17:00 UTC",
			Rocket:     "Falcon 9",
			Price:      55_000_000,
			Successful: true,
		})
		require.NoError(t, err)

		// Duplicate primary key fails and rolls back cleanly.
		_, err = dl.InsertSpaceRow(ctx, spacegrid.SpaceRow{
			ID:         "space-1",
			Mission:    "Duplicate Mission",
			Company:    "SpaceX",
			Location:   "Cape Canaveral, FL, USA",
			Date:       launchDate,
			Time:       "17:17:00 UTC",
			Rocket:     "Falcon 9",
			Price:      55_000_000,
			Successful: true,
		})
		require.Error(t, err)

		// Missing lookup, update, and delete fail and roll back cleanly.
		_, err = dl.GetSpaceRowByID(ctx, "missing")
		require.Error(t, err)

		_, err = dl.UpdateSpaceRow(ctx, spacegrid.SpaceRow{
			ID:       "missing",
			Mission:  "Ghost Mission",
			Company:  "SpaceX",
			Location: "FL",
			Date:     time.Now().UTC(),
			Time:     "12:00:00 UTC",
			Rocket:   "Falcon 9",
			Price:    100,
		})
		require.Error(t, err)

		_, err = dl.DeleteSpaceRow(ctx, "missing")
		require.Error(t, err)

		// Subsequent writes succeed on the same single-connection pool.
		_, err = dl.InsertSpaceRow(ctx, spacegrid.SpaceRow{
			ID:         "space-2",
			Mission:    "Crew-10",
			Company:    "SpaceX",
			Location:   "Cape Canaveral, FL, USA",
			Date:       launchDate,
			Time:       "18:00:00 UTC",
			Rocket:     "Falcon 9",
			Price:      55_000_000,
			Successful: true,
		})
		require.NoError(t, err)

		rows, err := dl.GetSpaceRows(ctx)
		require.NoError(t, err)
		require.Len(t, rows, 2)
	})
}
