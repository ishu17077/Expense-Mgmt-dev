package database

import (
	"database/sql"

	"github.com/ishu17077/Expense-Mgmt-Odoo/constants"
	_ "github.com/lib/pq"
)

func dBInstance() *sql.DB {
	db, err := sql.Open("postgres", constants.DB_URL)
	if err != nil {
		panic(err)
	}

	return db
}

var DB *sql.DB = dBInstance()
