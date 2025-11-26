package main

import (
	"http-server/internal/db"
	"http-server/internal/env"
	"http-server/internal/store"
	"log"
)

func main() {
	conn_str := env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost:5432/social?sslmode=disable")

	cgf := config{
		addr: env.GetString("ADDR", ":8080"),
		db: dbConfig{
			addr:         conn_str,
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
	}

	db, err := db.New(cgf.db.addr, cgf.db.maxOpenConns, cgf.db.maxIdleConns, cgf.db.maxIdleTime)
	if err != nil {
		log.Panic(err)
	}

	defer db.Close()
	log.Printf("Database connection pool established")

	store := store.NewStorage(db)

	app := &application{
		config: cgf,
		store:  store,
	}

	mux := app.mount()
	log.Fatal(app.run(mux))
}
