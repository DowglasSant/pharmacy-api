package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func Connect() *sql.DB {
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		log.Fatal("DB_PASSWORD não definida")
	}

	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "postgres-homelab"
	}

	connStr := fmt.Sprintf(
		"host=%s port=5432 user=admin password=%s dbname=pharmacy sslmode=disable",
		host, password,
	)

	database, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("erro ao abrir conexão:", err)
	}

	database.SetMaxOpenConns(10)
	database.SetMaxIdleConns(5)
	database.SetConnMaxLifetime(5 * time.Minute)

	for i := 0; i < 5; i++ {
		if err = database.Ping(); err == nil {
			break
		}
		log.Printf("aguardando banco... tentativa %d/5", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	log.Println("conectado ao banco com sucesso")
	return database
}

func CreateTable(database *sql.DB) {
	_, err := database.Exec(`
		CREATE TABLE IF NOT EXISTS medicines (
			id       SERIAL PRIMARY KEY,
			name     TEXT NOT NULL,
			batch    TEXT NOT NULL UNIQUE,
			quantity INT  NOT NULL DEFAULT 0
		);
	`)
	if err != nil {
		log.Fatal("erro ao criar tabela:", err)
	}
	log.Println("tabela medicines pronta")
}
