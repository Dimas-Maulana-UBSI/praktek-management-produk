package database

import (
	"database/sql"
	"time"
	_ "github.com/go-sql-driver/mysql"
)


func GetConnection() *sql.DB {
	db,err := sql.Open("mysql","root:@tcp(localhost:3306)/belajar-golang?parseTime=true")
	if err != nil {
		panic(err)
	}

	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(20)
	db.SetConnMaxIdleTime(10 * time.Minute)
	db.SetConnMaxLifetime(20 * time.Minute)

	return db
}