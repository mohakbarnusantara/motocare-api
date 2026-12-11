package config

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func HubungkanDatabase() (*sql.DB, error) {
	hostDB := os.Getenv("DB_HOST")
	portDB := os.Getenv("DB_PORT")
	userDB := os.Getenv("DB_USER")
	sandiDB := os.Getenv("DB_PASSWORD")
	namaDB := os.Getenv("DB_NAME")
	
	dsn:= fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Local",userDB,sandiDB,hostDB,portDB,namaDB)

	koneksiDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil,fmt.Errorf("Gagal membuka konfigurasi database: %w", err)
	}
	koneksiDB.SetMaxOpenConns(25)
	koneksiDB.SetMaxIdleConns(10)
	koneksiDB.SetConnMaxLifetime(5 * time.Minute)
	
	if err := koneksiDB.Ping(); err != nil {
		return nil,fmt.Errorf("gagal terhubung ke server MySQL: %w", err)
	}
	return koneksiDB, nil


}