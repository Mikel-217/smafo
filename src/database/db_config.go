package database

import (
	"database/sql"
	"os"
	"time"

	globalerrors "github.com/Mikel-217/smafo/global/errors"
	_ "github.com/go-sql-driver/mysql"
)

type DbHandler struct {
	dbCon *sql.DB
}

func CreateNewDbHandler() (*DbHandler, error) {

	db, err := createDbConn()

	if err != nil {
		return &DbHandler{}, err
	}

	db.SetMaxIdleConns(50)
	db.SetMaxOpenConns(50)
	db.SetConnMaxLifetime(2 * time.Minute)

	return &DbHandler{dbCon: db}, nil
}

func createDbConn() (*sql.DB, error) {
	db, err := sql.Open("mysql", os.Getenv("database_connection_string"))

	if err != nil {
		return nil, err
	}

	return db, nil
}

func (d *DbHandler) ConfigureDatabase() error {

	filePath := os.Getenv("DB_SETUP")

	if filePath == "" {
		return globalerrors.ERR_STRING_EMPTY
	}

	data, err := os.ReadFile(filePath)

	if err != nil {
		return err
	}

	if _, err := d.dbCon.Exec(string(data)); err != nil {
		return err
	}

	return nil
}
