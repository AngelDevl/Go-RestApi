package main

import (
	"http-server/internal/store"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (app *application) postsRoutes() chi.Router {
	r := chi.NewRouter()

	r.Post("/", app.wrap(app.createPost))

	r.Route("/{id}", func(r chi.Router) {
		r.Get("/", app.wrap(app.getPost))
		r.Delete("/", app.wrap(app.deletePost))
	})

	r.Route("/user/{user_id}", func(r chi.Router) {
		r.Get("/", app.wrap(app.getUserPosts))
	})

	return r
}

func (app *application) createPost(w http.ResponseWriter, r *http.Request) error {
	var input store.Post

	if err := app.readJSON(w, r, &input); err != nil {
		return err
	}

	if err := app.store.Posts.Create(r.Context(), &input); err != nil {
		return err
	}

	if err := app.writeJSON(w, http.StatusCreated, input); err != nil {
		log.Printf("Failed to write response:", err)
		return err
	}

	return nil
}

func (app *application) deletePost(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")

	if err := app.store.Posts.Delete(r.Context(), id); err != nil {
		return err
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Post with id: " + id + ", has beed deleted.",
	}

	if err := app.writeJSON(w, http.StatusAccepted, response); err != nil {
		log.Printf("Failed to write response:", err)
		return err
	}

	return nil
}

func (app *application) getPost(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")

	post, err := app.store.Posts.Get(r.Context(), id)
	if err != nil {
		return err
	}

	response := map[string]interface{}{
		"success": true,
		"post":    post,
	}

	if err := app.writeJSON(w, http.StatusOK, response); err != nil {
		log.Printf("Failed to write response:", err)
		return err
	}

	return nil
}

func (app *application) getUserPosts(w http.ResponseWriter, r *http.Request) error {
	user_id := chi.URLParam(r, "user_id")

	posts, err := app.store.Posts.GetUserPosts(r.Context(), user_id)
	if err != nil {
		return err
	}

	response := map[string]interface{}{
		"success": true,
		"posts":   posts,
	}

	if err := app.writeJSON(w, http.StatusOK, response); err != nil {
		log.Printf("Failed to write response:", err)
		return err
	}

	return nil
}
