package spacegrid_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/spacegrid"
)

func initUnitTests() spacegrid.SpaceGridBL {
	return spacegrid.NewSpaceGridBL(spacegrid.NewSpaceGridDLMock())
}

func TestSpaceGridUnitGetRows(t *testing.T) {
	ctx := context.Background()
	bl := initUnitTests()

	status, rows, err := bl.GetSpaceRows(ctx)
	assert.Equal(t, http.StatusOK, status)
	require.NoError(t, err)
	require.Len(t, rows, 4)
	assert.Equal(t, "space-1", rows[0].ID)
	assert.Equal(t, "Starlink-15 (v1.0)", rows[0].Mission)
}

func TestSpaceGridUnitGetRowByID(t *testing.T) {
	ctx := context.Background()
	bl := initUnitTests()

	t.Run("valid ID", func(t *testing.T) {
		status, row, err := bl.GetSpaceRowByID(ctx, "space-1")
		assert.Equal(t, http.StatusOK, status)
		require.NoError(t, err)
		require.NotNil(t, row)
		assert.Equal(t, "SpaceX", row.Company)
	})

	t.Run("empty ID", func(t *testing.T) {
		status, row, err := bl.GetSpaceRowByID(ctx, "   ")
		assert.Equal(t, http.StatusBadRequest, status)
		assert.Nil(t, row)
		assert.Error(t, err)
	})

	t.Run("missing ID", func(t *testing.T) {
		status, row, err := bl.GetSpaceRowByID(ctx, "missing")
		assert.Equal(t, http.StatusNotFound, status)
		assert.Nil(t, row)
		assert.Error(t, err)
	})
}

func TestSpaceGridUnitInsertUpdateDelete(t *testing.T) {
	ctx := context.Background()

	t.Run("insert valid row", func(t *testing.T) {
		bl := initUnitTests()

		status, created, err := bl.InsertSpaceRow(ctx, &spacegrid.SpaceRow{
			Mission:    "Crew-9",
			Company:    "SpaceX",
			Location:   "Cape Canaveral, FL, USA",
			Date:       time.Date(2024, 9, 28, 0, 0, 0, 0, time.UTC),
			Time:       "17:17:00 UTC",
			Rocket:     "Falcon 9",
			Price:      55_000_000,
			Successful: true,
		})
		assert.Equal(t, http.StatusCreated, status)
		require.NoError(t, err)
		require.NotNil(t, created)
		assert.NotEmpty(t, created.ID)
		assert.Equal(t, "Crew-9", created.Mission)

		_, rows, _ := bl.GetSpaceRows(ctx)
		assert.Len(t, rows, 5)
	})

	t.Run("insert row with zero date defaults to now", func(t *testing.T) {
		bl := initUnitTests()

		status, created, err := bl.InsertSpaceRow(ctx, &spacegrid.SpaceRow{
			Mission:    "Crew-10",
			Company:    "SpaceX",
			Location:   "Cape Canaveral, FL, USA",
			Time:       "18:00:00 UTC",
			Rocket:     "Falcon 9",
			Price:      55_000_000,
			Successful: true,
		})
		assert.Equal(t, http.StatusCreated, status)
		require.NoError(t, err)
		require.NotNil(t, created)
		assert.WithinDuration(t, time.Now().UTC(), created.Date, 5*time.Millisecond)
	})

	t.Run("reject invalid row", func(t *testing.T) {
		bl := initUnitTests()

		status, created, err := bl.InsertSpaceRow(ctx, &spacegrid.SpaceRow{
			Mission:  "   ",
			Company:  "SpaceX",
			Location: "FL",
			Time:     "12:00:00 UTC",
			Rocket:   "Falcon 9",
			Price:    100,
		})
		assert.Equal(t, http.StatusBadRequest, status)
		assert.Nil(t, created)
		assert.Error(t, err)
	})

	t.Run("update row", func(t *testing.T) {
		bl := initUnitTests()

		status, updated, err := bl.UpdateSpaceRow(ctx, "space-1", &spacegrid.SpaceRow{
			Mission:    "Starlink-15 Updated",
			Company:    "SpaceX",
			Location:   "Cape Canaveral, FL, USA",
			Date:       time.Date(2020, 10, 24, 0, 0, 0, 0, time.UTC),
			Time:       "15:31:00 UTC",
			Rocket:     "Falcon 9",
			Price:      52_000_000,
			Successful: true,
		})
		assert.Equal(t, http.StatusOK, status)
		require.NoError(t, err)
		assert.Equal(t, "Starlink-15 Updated", updated.Mission)
	})

	t.Run("delete row", func(t *testing.T) {
		bl := initUnitTests()

		status, err := bl.DeleteSpaceRow(ctx, "space-2")
		assert.Equal(t, http.StatusOK, status)
		require.NoError(t, err)

		_, rows, _ := bl.GetSpaceRows(ctx)
		assert.Len(t, rows, 3)
	})
}
