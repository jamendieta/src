package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB(dataSourceName string) error {
	var err error

	DB, err = sql.Open("mysql", dataSourceName)
	if err != nil {
		return err
	}

	err = DB.Ping()
	if err != nil {
		fmt.Println("Error connecting to database:", err)
		return err
	}

	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(10)
	return nil
}

func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
