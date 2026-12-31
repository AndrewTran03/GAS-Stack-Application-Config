package spacegrid

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/jmoiron/sqlx"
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
	rows := []*SpaceRow{}
	query := `
		SELECT id, mission, company, location, date, time, rocket, price, successful
		FROM space_rows
		ORDER BY date DESC
	`
	if err := p.db.SelectContext(ctx, &rows, query); err != nil {
		return nil, err
	}
	return rows, nil
}

func (p *spaceGridDL) GetSpaceRowByID(ctx context.Context, rowID string) (*SpaceRow, error) {
	var found SpaceRow
	query := `
		SELECT id, mission, company, location, date, time, rocket, price, successful
		FROM space_rows
		WHERE id = ?
		LIMIT 1
	`
	if err := p.db.GetContext(ctx, &found, query, rowID); err != nil {
		return nil, fmt.Errorf("space row with ID %s not found: %w", rowID, err)
	}
	return &found, nil
}

func (p *spaceGridDL) InsertSpaceRow(ctx context.Context, rowToInsert SpaceRow) (*SpaceRow, error) {
	if rowToInsert.ID == "" {
		rowToInsert.ID = generateSpaceRowID()
	}

	query := `
		INSERT INTO space_rows (id, mission, company, location, date, time, rocket, price, successful)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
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
		return nil, err
	}
	return &rowToInsert, nil
}

func (p *spaceGridDL) UpdateSpaceRow(ctx context.Context, rowToUpdate SpaceRow) (*SpaceRow, error) {
	if _, err := p.GetSpaceRowByID(ctx, rowToUpdate.ID); err != nil {
		return nil, err
	}

	query := `
		UPDATE space_rows
		SET mission = ?, company = ?, location = ?, date = ?, time = ?, rocket = ?, price = ?, successful = ?
		WHERE id = ?
	`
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
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err == nil && rowsAffected == 0 {
		return nil, fmt.Errorf("space row with ID %s not found", rowToUpdate.ID)
	}

	return &rowToUpdate, nil
}

func (p *spaceGridDL) DeleteSpaceRow(ctx context.Context, rowID string) (string, error) {
	res, err := p.db.ExecContext(ctx, "DELETE FROM space_rows WHERE id = ? LIMIT 1", rowID)
	if err != nil {
		return "", err
	}

	rowsAffected, err := res.RowsAffected()
	if err == nil && rowsAffected == 0 {
		return "", fmt.Errorf("space row with ID %s not found", rowID)
	}

	return rowID, nil
}
