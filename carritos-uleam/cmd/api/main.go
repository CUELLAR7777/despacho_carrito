package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"uleam-transporte/internal/handlers"
	"uleam-transporte/internal/storage"
)

func main() {
	addr := flag.String("addr", ":8080", "direccion del servidor")
	dbPath := flag.String("db", "./data/transporte.db", "ruta a la base de datos SQLite")
	flag.Parse()

	almacen := initGORM(*dbPath)

	srv := handlers.NewServer(almacen)

	log.Printf("servidor iniciado en %s", *addr)

	if err := http.ListenAndServe(*addr, srv.RegisterRoutes()); err != nil {
		log.Fatalf("error iniciando servidor: %v", err)
	}
}

func initGORM(dbPath string) storage.Almacen {
	if err := os.MkdirAll("./data", 0755); err != nil {
		log.Fatalf("error creando directorio de datos: %v", err)
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("error abriendo base de datos: %v", err)
	}

	db.Exec("PRAGMA foreign_keys = ON")

	s := storage.NewSQLiteAlmacen(db)

	if err := s.Migrate(); err != nil {
		log.Fatalf("error ejecutando migraciones: %v", err)
	}

	if err := s.Seed(); err != nil {
		log.Fatalf("error sembrando datos: %v", err)
	}

	log.Printf("base de datos SQLite inicializada en %s", dbPath)
	return s
}
