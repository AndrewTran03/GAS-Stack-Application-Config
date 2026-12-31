package spacegrid

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/services/log"
)

func NewSpaceGridBL(dl SpaceGridDL) SpaceGridBL {
	return &spaceGridBL{dl: dl}
}

func validateSpaceRowFields(row *SpaceRow) error {
	if row == nil {
		return errors.New("space row payload is required")
	}

	row.Mission = strings.TrimSpace(row.Mission)
	if len(row.Mission) == 0 {
		return errors.New("mission cannot be empty")
	}

	row.Company = strings.TrimSpace(row.Company)
	if len(row.Company) == 0 {
		return errors.New("company cannot be empty")
	}

	row.Location = strings.TrimSpace(row.Location)
	if len(row.Location) == 0 {
		return errors.New("location cannot be empty")
	}

	row.Rocket = strings.TrimSpace(row.Rocket)
	if len(row.Rocket) == 0 {
		return errors.New("rocket cannot be empty")
	}

	row.Time = strings.TrimSpace(row.Time)
	if len(row.Time) == 0 {
		return errors.New("launch time cannot be empty")
	}

	if row.Date.IsZero() {
		row.Date = time.Now().UTC()
	}

	if row.Price < 0 {
		return errors.New("price cannot be negative")
	}

	return nil
}

func (r *spaceGridBL) GetSpaceRows(ctx context.Context) (int, []*SpaceRow, error) {
	rows, err := r.dl.GetSpaceRows(ctx)
	if err != nil {
		log.Error(ctx, "Failed to get space rows", slog.String("error", err.Error()))
		return http.StatusInternalServerError, nil, err
	}
	log.Debug(ctx, "Fetched space rows", slog.Int("count", len(rows)))
	return http.StatusOK, rows, nil
}

func (r *spaceGridBL) GetSpaceRowByID(ctx context.Context, rowID string) (int, *SpaceRow, error) {
	trimmedID := strings.TrimSpace(rowID)
	if trimmedID == "" {
		log.Warn(ctx, "Rejected space row lookup with empty ID")
		return http.StatusBadRequest, nil, errors.New("space row ID cannot be empty")
	}

	found, err := r.dl.GetSpaceRowByID(ctx, trimmedID)
	if err != nil {
		log.Warn(ctx, "Space row not found", slog.String("row_id", trimmedID), slog.String("error", err.Error()))
		return http.StatusNotFound, nil, err
	}
	log.Debug(ctx, "Fetched space row by ID", slog.String("row_id", trimmedID))
	return http.StatusOK, found, nil
}

func (r *spaceGridBL) InsertSpaceRow(ctx context.Context, rowToInsert *SpaceRow) (int, *SpaceRow, error) {
	if err := validateSpaceRowFields(rowToInsert); err != nil {
		log.Warn(ctx, "Space row validation failed", slog.String("error", err.Error()))
		return http.StatusBadRequest, nil, err
	}

	rowToInsert.ID = strings.TrimSpace(rowToInsert.ID)

	created, err := r.dl.InsertSpaceRow(ctx, *rowToInsert)
	if err != nil {
		log.Error(
			ctx,
			"Failed to insert space row",
			slog.String("mission", rowToInsert.Mission),
			slog.String("error", err.Error()),
		)
		return http.StatusInternalServerError, nil, err
	}
	log.Info(
		ctx,
		"Created space row",
		slog.String("row_id", created.ID),
		slog.String("mission", created.Mission),
	)
	return http.StatusCreated, created, nil
}

func (r *spaceGridBL) UpdateSpaceRow(ctx context.Context, rowID string, rowToUpdate *SpaceRow) (int, *SpaceRow, error) {
	trimmedID := strings.TrimSpace(rowID)
	if trimmedID == "" {
		log.Warn(ctx, "Rejected space row update with empty ID")
		return http.StatusBadRequest, nil, errors.New("space row ID cannot be empty")
	}

	if err := validateSpaceRowFields(rowToUpdate); err != nil {
		log.Warn(
			ctx,
			"Space row update validation failed",
			slog.String("row_id", trimmedID),
			slog.String("error", err.Error()),
		)
		return http.StatusBadRequest, nil, err
	}

	rowToUpdate.ID = trimmedID

	updated, err := r.dl.UpdateSpaceRow(ctx, *rowToUpdate)
	if err != nil {
		log.Warn(
			ctx,
			"Failed to update space row",
			slog.String("row_id", trimmedID),
			slog.String("error", err.Error()),
		)
		return http.StatusNotFound, nil, err
	}
	log.Info(ctx, "Updated space row", slog.String("row_id", updated.ID))
	return http.StatusOK, updated, nil
}

func (r *spaceGridBL) DeleteSpaceRow(ctx context.Context, rowID string) (int, error) {
	trimmedID := strings.TrimSpace(rowID)
	if trimmedID == "" {
		log.Warn(ctx, "Rejected space row delete with empty ID")
		return http.StatusBadRequest, errors.New("space row ID cannot be empty")
	}

	if _, err := r.dl.DeleteSpaceRow(ctx, trimmedID); err != nil {
		log.Warn(
			ctx,
			"Failed to delete space row",
			slog.String("row_id", trimmedID),
			slog.String("error", err.Error()),
		)
		return http.StatusNotFound, err
	}
	log.Info(ctx, "Deleted space row", slog.String("row_id", trimmedID))
	return http.StatusOK, nil
}
