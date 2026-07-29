package db

import (
	"database/sql"
	"os"
	"strings"

	_ "modernc.org/sqlite"

	"go-sprint13-14-diplom/pkg/settings"
)

var dbLite *sql.DB

const schema string = `
	CREATE TABLE scheduler (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date CHAR(8) NOT NULL DEFAULT "",
		title VARCHAR NOT NULL DEFAULT "",
		comment TEXT NOT NULL DEFAULT "",
		repeat VARCHAR(128) NOT NULL DEFAULT ""
	);
	
	CREATE INDEX idx_date ON scheduler(date);
`

func Init() error {
	base := settings.DefaultDatabase
	todoBase := os.Getenv("TODO_DBFILE")

	if todoBase != "" {
		if strings.HasSuffix(todoBase, ".db") {
			base = todoBase
		}
	}

	_, err := os.Stat(base)
	var install bool

	if err != nil {
		install = true
	}

	dbLite, err = sql.Open("sqlite", base)
	if err != nil {
		return err
	}

	if install {
		_, err := dbLite.Exec(schema)
		if err != nil {
			return err
		}
	}

	return nil
}

func Close() {
	if dbLite != nil {
		dbLite.Close()
	}
}
