package main

import (
	"http-server/internal/store"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (app *application) usersRoutes() chi.Router {
	r := chi.NewRouter()

	r.Post("/", app.wrap(app.createUser))

	r.Route("/{id}", func(r chi.Router) {
		r.Get("/", app.wrap(app.getUser))
		r.Delete("/", app.wrap(app.deleteUser))
	})

	return r
}

func (app *application) createUser(w http.ResponseWriter, r *http.Request) error {
	var input store.User

	if err := app.readJSON(w, r, &input); err != nil {
		return err
	}

	if err := app.store.Users.Create(r.Context(), &input); err != nil {
		return err
	}

	response := map[string]interface{}{
		"success": true,
		"user":    input,
	}

	if err := app.writeJSON(w, http.StatusCreated, response); err != nil {
		log.Printf("Failed to write response:", err)
		return err
	}

	return nil
}

func (app *application) deleteUser(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")

	if err := app.store.Users.Delete(r.Context(), id); err != nil {
		return err
	}

	response := map[string]interface{}{
		"success": true,
		"message": "User with id: " + id + ", has beed deleted.",
	}

	if err := app.writeJSON(w, http.StatusAccepted, response); err != nil {
		log.Printf("Failed to write response:", err)
		return err
	}

	return nil
}

func (app *application) getUser(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")

	user, err := app.store.Users.Get(r.Context(), id)
	if err != nil {
		return err
	}

	response := map[string]interface{}{
		"success": true,
		"user":    user,
	}

	if err := app.writeJSON(w, http.StatusOK, response); err != nil {
		log.Printf("Failed to write response:", err)
		return err
	}

	return nil
}
