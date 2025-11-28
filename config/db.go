package config

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB() (*sql.DB, error) {
	db, err := sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/gocrud_app")
	if err != nil {
		log.Println("❌ Gagal membuka koneksi DB:", err)
		return nil, err
	}

	// Tes koneksi
	if err := db.Ping(); err != nil {
		log.Println("❌ Gagal konek ke DB:", err)
		return nil, err
	}

	log.Println("✅ Berhasil konek ke database MySQL")
	return db, nil
}
