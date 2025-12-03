package config

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() {
	dsn := "root:root@tcp(127.0.0.1:3306)/mydb"

	db, err := sql.Open("mysql", dsn)

	if err != nil {
		log.Fatal("Gagal membuka conectsi", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Tidak bisa connect", err)
	}

	log.Println("MYSQL Connected")
	DB = db
}
