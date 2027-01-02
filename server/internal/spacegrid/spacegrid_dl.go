package spacegrid

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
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
	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(ctx, "Failed to begin space rows query transaction", slog.String("error", err.Error()))
		return nil, err
	}
	defer func() {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			log.Error(ctx, "Failed to rollback space rows query transaction", slog.String("error", rbErr.Error()))
		}
	}()

	log.Debug(ctx, "Querying space rows from database")
	rows := []*SpaceRow{}
	query := `
		SELECT id, mission, company, location, date, time, rocket, price, successful
		FROM space_rows
		ORDER BY date DESC
	`
	if err = tx.SelectContext(ctx, &rows, query); err != nil {
		log.Error(ctx, "Database query failed for space rows", slog.String("error", err.Error()))
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		log.Error(ctx, "Failed to commit space rows query transaction", slog.String("error", err.Error()))
		return nil, err
	}

	log.Debug(ctx, "Loaded space rows from database", slog.Int("count", len(rows)))
	return rows, nil
}

func (p *spaceGridDL) getSpaceRowByID(ctx context.Context, q sqlx.QueryerContext, rowID string) (*SpaceRow, error) {
	log.Debug(ctx, "Querying space row by ID from database", slog.String("row_id", rowID))
	var found SpaceRow
	query := p.db.Rebind(`
		SELECT id, mission, company, location, date, time, rocket, price, successful
		FROM space_rows
		WHERE id = ?
		LIMIT 1
	`)
	if err := sqlx.GetContext(ctx, q, &found, query, rowID); err != nil {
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

func (p *spaceGridDL) GetSpaceRowByID(ctx context.Context, rowID string) (*SpaceRow, error) {
	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(
			ctx,
			"Failed to begin space row lookup transaction",
			slog.String("row_id", rowID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	defer func() {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			log.Error(
				ctx,
				"Failed to rollback space row lookup transaction",
				slog.String("row_id", rowID),
				slog.String("error", rbErr.Error()),
			)
		}
	}()

	found, err := p.getSpaceRowByID(ctx, tx, rowID)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		log.Error(
			ctx,
			"Failed to commit space row lookup transaction",
			slog.String("row_id", rowID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	return found, nil
}

func (p *spaceGridDL) InsertSpaceRow(ctx context.Context, rowToInsert SpaceRow) (*SpaceRow, error) {
	if rowToInsert.ID == "" {
		rowToInsert.ID = generateSpaceRowID()
	}

	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(ctx, "Failed to begin space row insert transaction", slog.String("error", err.Error()))
		return nil, err
	}
	defer func() {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			log.Error(ctx, "Failed to rollback space row insert transaction", slog.String("error", rbErr.Error()))
		}
	}()

	log.Debug(ctx, "Inserting space row into database", slog.String("row_id", rowToInsert.ID))
	query := tx.Rebind(`
		INSERT INTO space_rows (id, mission, company, location, date, time, rocket, price, successful)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err = tx.ExecContext(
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

	if err = tx.Commit(); err != nil {
		log.Error(
			ctx,
			"Failed to commit space row insert transaction",
			slog.String("row_id", rowToInsert.ID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	return &rowToInsert, nil
}

func (p *spaceGridDL) UpdateSpaceRow(ctx context.Context, rowToUpdate SpaceRow) (*SpaceRow, error) {
	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(ctx, "Failed to begin space row update transaction", slog.String("error", err.Error()))
		return nil, err
	}
	defer func() {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			log.Error(ctx, "Failed to rollback space row update transaction", slog.String("error", rbErr.Error()))
		}
	}()

	if _, lookupErr := p.getSpaceRowByID(ctx, tx, rowToUpdate.ID); lookupErr != nil {
		return nil, lookupErr
	}

	log.Debug(ctx, "Updating space row in database", slog.String("row_id", rowToUpdate.ID))
	query := tx.Rebind(`
		UPDATE space_rows
		SET mission = ?, company = ?, location = ?, date = ?, time = ?, rocket = ?, price = ?, successful = ?
		WHERE id = ?
	`)
	res, err := tx.ExecContext(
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

	rowsAffected, rowsErr := res.RowsAffected()
	if rowsErr == nil && rowsAffected == 0 {
		log.Warn(ctx, "Database update matched no space row records", slog.String("row_id", rowToUpdate.ID))
		return nil, fmt.Errorf("space row with ID %s not found", rowToUpdate.ID)
	}

	if err = tx.Commit(); err != nil {
		log.Error(
			ctx,
			"Failed to commit space row update transaction",
			slog.String("row_id", rowToUpdate.ID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	return &rowToUpdate, nil
}

func (p *spaceGridDL) DeleteSpaceRow(ctx context.Context, rowID string) (string, error) {
	tx, err := p.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error(ctx, "Failed to begin space row delete transaction", slog.String("error", err.Error()))
		return "", err
	}
	defer func() {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			log.Error(ctx, "Failed to rollback space row delete transaction", slog.String("error", rbErr.Error()))
		}
	}()

	log.Debug(ctx, "Deleting space row from database", slog.String("row_id", rowID))
	query := tx.Rebind("DELETE FROM space_rows WHERE id = ?")
	res, err := tx.ExecContext(ctx, query, rowID)
	if err != nil {
		log.Error(
			ctx,
			"Database delete failed for space row",
			slog.String("row_id", rowID),
			slog.String("error", err.Error()),
		)
		return "", err
	}

	rowsAffected, rowsErr := res.RowsAffected()
	if rowsErr == nil && rowsAffected == 0 {
		log.Warn(ctx, "Database delete matched no space row records", slog.String("row_id", rowID))
		return "", fmt.Errorf("space row with ID %s not found", rowID)
	}

	if err = tx.Commit(); err != nil {
		log.Error(
			ctx,
			"Failed to commit space row delete transaction",
			slog.String("row_id", rowID),
			slog.String("error", err.Error()),
		)
		return "", err
	}

	return rowID, nil
}
