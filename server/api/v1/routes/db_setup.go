package routes

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

func setupSQLDBConnection(dbDataSource string) (*sqlx.DB, error) {
	dbConn, err := sqlx.Open("mysql", dbDataSource)
	if err != nil {
		return nil, fmt.Errorf("unable to open database connection: %v", err)
	}
	return dbConn, nil
}
