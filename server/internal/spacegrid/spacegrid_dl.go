package spacegrid

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"

	"github.com/jmoiron/sqlx"

	"github.com/AndrewTran03/GAS-Stack-Application-Config/server/internal/services/log"
)

func generateSpaceRowID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("space-%d", len(defaultSpaceRows)+1)
	}
	return "space-" + hex.EncodeToString(buf)
}

func NewSpaceGridDL(dbConn *sqlx.DB) SpaceGridDL {
	return &spaceGridDL{db: dbConn}
}

func (p *spaceGridDL) GetSpaceRows(ctx context.Context) ([]*SpaceRow, error) {
	log.Debug(ctx, "Querying space rows from database")
	rows := []*SpaceRow{}
	query := `
		SELECT id, mission, company, location, date, time, rocket, price, successful
		FROM space_rows
		ORDER BY date DESC
	`
	if err := p.db.SelectContext(ctx, &rows, query); err != nil {
		log.Error(ctx, "Database query failed for space rows", slog.String("error", err.Error()))
		return nil, err
	}
	log.Debug(ctx, "Loaded space rows from database", slog.Int("count", len(rows)))
	return rows, nil
}

func (p *spaceGridDL) GetSpaceRowByID(ctx context.Context, rowID string) (*SpaceRow, error) {
	log.Debug(ctx, "Querying space row by ID from database", slog.String("row_id", rowID))
	var found SpaceRow
	query := p.db.Rebind(`
		SELECT id, mission, company, location, date, time, rocket, price, successful
		FROM space_rows
		WHERE id = ?
		LIMIT 1
	`)
	if err := p.db.GetContext(ctx, &found, query, rowID); err != nil {
		log.Warn(
			ctx,
			"Database space row lookup failed",
			slog.String("row_id", rowID),
			slog.String("error", err.Error()),
		)
		return nil, fmt.Errorf("space row with ID %s not found: %w", rowID, err)
	}
	return &found, nil
}

func (p *spaceGridDL) InsertSpaceRow(ctx context.Context, rowToInsert SpaceRow) (*SpaceRow, error) {
	if rowToInsert.ID == "" {
		rowToInsert.ID = generateSpaceRowID()
	}

	log.Debug(ctx, "Inserting space row into database", slog.String("row_id", rowToInsert.ID))
	query := p.db.Rebind(`
		INSERT INTO space_rows (id, mission, company, location, date, time, rocket, price, successful)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err := p.db.ExecContext(
		ctx,
		query,
		rowToInsert.ID,
		rowToInsert.Mission,
		rowToInsert.Company,
		rowToInsert.Location,
		rowToInsert.Date,
		rowToInsert.Time,
		rowToInsert.Rocket,
		rowToInsert.Price,
		rowToInsert.Successful,
	)
	if err != nil {
		log.Error(
			ctx,
			"Database insert failed for space row",
			slog.String("row_id", rowToInsert.ID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	return &rowToInsert, nil
}

func (p *spaceGridDL) UpdateSpaceRow(ctx context.Context, rowToUpdate SpaceRow) (*SpaceRow, error) {
	if _, err := p.GetSpaceRowByID(ctx, rowToUpdate.ID); err != nil {
		return nil, err
	}

	log.Debug(ctx, "Updating space row in database", slog.String("row_id", rowToUpdate.ID))
	query := p.db.Rebind(`
		UPDATE space_rows
		SET mission = ?, company = ?, location = ?, date = ?, time = ?, rocket = ?, price = ?, successful = ?
		WHERE id = ?
	`)
	res, err := p.db.ExecContext(
		ctx,
		query,
		rowToUpdate.Mission,
		rowToUpdate.Company,
		rowToUpdate.Location,
		rowToUpdate.Date,
		rowToUpdate.Time,
		rowToUpdate.Rocket,
		rowToUpdate.Price,
		rowToUpdate.Successful,
		rowToUpdate.ID,
	)
	if err != nil {
		log.Error(
			ctx,
			"Database update failed for space row",
			slog.String("row_id", rowToUpdate.ID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err == nil && rowsAffected == 0 {
		log.Warn(ctx, "Database update matched no space row records", slog.String("row_id", rowToUpdate.ID))
		return nil, fmt.Errorf("space row with ID %s not found", rowToUpdate.ID)
	}

	return &rowToUpdate, nil
}

func (p *spaceGridDL) DeleteSpaceRow(ctx context.Context, rowID string) (string, error) {
	log.Debug(ctx, "Deleting space row from database", slog.String("row_id", rowID))
	query := p.db.Rebind("DELETE FROM space_rows WHERE id = ?")
	res, err := p.db.ExecContext(ctx, query, rowID)
	if err != nil {
		log.Error(
			ctx,
			"Database delete failed for space row",
			slog.String("row_id", rowID),
			slog.String("error", err.Error()),
		)
		return "", err
	}

	rowsAffected, err := res.RowsAffected()
	if err == nil && rowsAffected == 0 {
		log.Warn(ctx, "Database delete matched no space row records", slog.String("row_id", rowID))
		return "", fmt.Errorf("space row with ID %s not found", rowID)
	}

	return rowID, nil
}
