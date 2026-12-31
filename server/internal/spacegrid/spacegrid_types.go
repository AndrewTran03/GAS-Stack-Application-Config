package spacegrid

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
)

type SpaceRow struct {
	ID         string    `json:"id"         db:"id"`
	Mission    string    `json:"mission"    db:"mission"`
	Company    string    `json:"company"    db:"company"`
	Location   string    `json:"location"   db:"location"`
	Date       time.Time `json:"date"       db:"date"`
	Time       string    `json:"time"       db:"time"`
	Rocket     string    `json:"rocket"     db:"rocket"`
	Price      float64   `json:"price"      db:"price"`
	Successful bool      `json:"successful" db:"successful"`
}

type SpaceGridBL interface {
	GetSpaceRows(ctx context.Context) (int, []*SpaceRow, error)
	GetSpaceRowByID(ctx context.Context, rowID string) (int, *SpaceRow, error)
	InsertSpaceRow(ctx context.Context, rowToInsert *SpaceRow) (int, *SpaceRow, error)
	UpdateSpaceRow(ctx context.Context, rowID string, rowToUpdate *SpaceRow) (int, *SpaceRow, error)
	DeleteSpaceRow(ctx context.Context, rowID string) (int, error)
}

type spaceGridBL struct {
	dl SpaceGridDL
}

type SpaceGridDL interface {
	GetSpaceRows(ctx context.Context) ([]*SpaceRow, error)
	GetSpaceRowByID(ctx context.Context, rowID string) (*SpaceRow, error)
	InsertSpaceRow(ctx context.Context, rowToInsert SpaceRow) (*SpaceRow, error)
	UpdateSpaceRow(ctx context.Context, rowToUpdate SpaceRow) (*SpaceRow, error)
	DeleteSpaceRow(ctx context.Context, rowID string) (string, error)
}

type spaceGridDL struct {
	db *sqlx.DB
}
