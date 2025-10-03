package config

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() {
	db, err := sql.Open("mysql", "guruh:password1234@/golang_db")

	if err != nil {
		log.Fatal("Gagal membuka koneksi:", err)
	}

	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Tidak dapat konek ke database : ", err)
	}

	log.Println("database connected")
	DB = db

}
