package main

import (
	"database/sql"
	"errors"
	"http-server/internal/store"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type application struct {
	config config
	store  store.Storage
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	addr         string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime  string
}

type apiFunc func(w http.ResponseWriter, r *http.Request) error

func (app *application) wrap(f apiFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := f(w, r)

		if err != nil {
			if apiErr, ok := err.(ApiError); ok {
				app.errorJSON(w, apiErr.Err, apiErr.Status)
				return
			}

			switch {
			case errors.Is(err, sql.ErrNoRows):
				app.errorJSON(w, errors.New("Resource not found"), http.StatusNotFound)

			default:
				// Default to 500 for everything else
				app.errorJSON(w, err, http.StatusInternalServerError)
			}
		}
	}
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)

	// Set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped.
	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", app.healthCheckHandler)

		r.Mount("/users", app.usersRoutes())
		r.Mount("/posts", app.postsRoutes())

	})

	return r
}

func (app *application) run(mux http.Handler) error {

	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Server is listening to port: %s", app.config.addr)
	return srv.ListenAndServe()
}
