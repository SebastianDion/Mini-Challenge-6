package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

const (
	user     = "root"
	password = "testDB123!"
	dbname   = "GoSQL"
)

func StartDb() (*sql.DB, error) {
	mysqlInfo := fmt.Sprintf("%s:%s@/%s?parseTime=true", user, password, dbname)

	db, err := sql.Open("mysql", mysqlInfo)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	fmt.Println("Successfully connected to MySQL database!")
	return db, nil
}