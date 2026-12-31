package spacegrid

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/services/log"
)

var defaultSpaceRows = []*SpaceRow{
	{
		ID:         "space-1",
		Mission:    "Starlink-15 (v1.0)",
		Company:    "SpaceX",
		Location:   "Cape Canaveral, FL, USA",
		Date:       time.Date(2020, 10, 24, 0, 0, 0, 0, time.UTC),
		Time:       "15:31:00 UTC",
		Rocket:     "Falcon 9",
		Price:      50_000_000,
		Successful: true,
	},
	{
		ID:         "space-2",
		Mission:    "Artemis I",
		Company:    "NASA",
		Location:   "Kennedy Space Center, FL, USA",
		Date:       time.Date(2022, 11, 16, 0, 0, 0, 0, time.UTC),
		Time:       "06:47:44 UTC",
		Rocket:     "SLS Block 1",
		Price:      2_000_000_000,
		Successful: true,
	},
	{
		ID:         "space-3",
		Mission:    "CAPSTONE",
		Company:    "Rocket Lab",
		Location:   "Mahia Peninsula, New Zealand",
		Date:       time.Date(2022, 6, 28, 0, 0, 0, 0, time.UTC),
		Time:       "09:55:52 UTC",
		Rocket:     "Electron",
		Price:      7_500_000,
		Successful: true,
	},
	{
		ID:         "space-4",
		Mission:    "NS-23",
		Company:    "Blue Origin",
		Location:   "Van Horn, TX, USA",
		Date:       time.Date(2022, 9, 12, 0, 0, 0, 0, time.UTC),
		Time:       "14:27:00 UTC",
		Rocket:     "New Shepard",
		Price:      28_000_000,
		Successful: false,
	},
}

type mockSpaceGridDL struct {
	mu      sync.RWMutex
	rows    []*SpaceRow
	nextSeq int
}

func initSpaceRowsCopy(src []*SpaceRow) []*SpaceRow {
	cloned := make([]*SpaceRow, len(src))
	for i, item := range src {
		rowCopy := *item
		cloned[i] = &rowCopy
	}
	return cloned
}

func NewSpaceGridDLMock() SpaceGridDL {
	return &mockSpaceGridDL{
		rows:    initSpaceRowsCopy(defaultSpaceRows),
		nextSeq: len(defaultSpaceRows) + 1,
	}
}

func (r *mockSpaceGridDL) GetSpaceRows(ctx context.Context) ([]*SpaceRow, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	log.Debug(ctx, "Fetched space rows from mock store", slog.Int("count", len(r.rows)))
	return initSpaceRowsCopy(r.rows), nil
}

func (r *mockSpaceGridDL) GetSpaceRowByID(ctx context.Context, rowID string) (*SpaceRow, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, item := range r.rows {
		if item.ID == rowID {
			log.Debug(ctx, "Fetched space row from mock store", slog.String("row_id", rowID))
			rowCopy := *item
			return &rowCopy, nil
		}
	}
	log.Warn(ctx, "Space row not found in mock store", slog.String("row_id", rowID))
	return nil, fmt.Errorf("space row with ID %s not found", rowID)
}

func (r *mockSpaceGridDL) InsertSpaceRow(ctx context.Context, rowToInsert SpaceRow) (*SpaceRow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if rowToInsert.ID == "" {
		rowToInsert.ID = fmt.Sprintf("space-%d", r.nextSeq)
		r.nextSeq++
	} else {
		for _, existing := range r.rows {
			if existing.ID == rowToInsert.ID {
				log.Warn(ctx, "Duplicate space row ID in mock store", slog.String("row_id", rowToInsert.ID))
				return nil, fmt.Errorf("space row with ID %s already exists", rowToInsert.ID)
			}
		}
	}

	rowCopy := rowToInsert
	r.rows = append(r.rows, &rowCopy)
	log.Debug(ctx, "Inserted space row into mock store", slog.String("row_id", rowCopy.ID))

	returned := rowCopy
	return &returned, nil
}

func (r *mockSpaceGridDL) UpdateSpaceRow(ctx context.Context, rowToUpdate SpaceRow) (*SpaceRow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, item := range r.rows {
		if item.ID == rowToUpdate.ID {
			rowCopy := rowToUpdate
			r.rows[i] = &rowCopy
			log.Debug(ctx, "Updated space row in mock store", slog.String("row_id", rowToUpdate.ID))

			returned := rowCopy
			return &returned, nil
		}
	}
	log.Warn(ctx, "Space row not found for update in mock store", slog.String("row_id", rowToUpdate.ID))
	return nil, fmt.Errorf("space row with ID %s not found", rowToUpdate.ID)
}

func (r *mockSpaceGridDL) DeleteSpaceRow(ctx context.Context, rowID string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, item := range r.rows {
		if item.ID == rowID {
			r.rows = append(r.rows[:i], r.rows[i+1:]...)
			log.Debug(ctx, "Deleted space row from mock store", slog.String("row_id", rowID))
			return rowID, nil
		}
	}
	log.Warn(ctx, "Space row not found for delete in mock store", slog.String("row_id", rowID))
	return "", fmt.Errorf("space row with ID %s not found", rowID)
}
