package store

import (
	"context"
	"database/sql"
)

type Storage struct {
	Posts interface {
		Create(context.Context, *Post) error
		Delete(context.Context, string) error
		Get(context.Context, string) (*Post, error)
		GetUserPosts(context.Context, string) ([]*Post, error)
	}

	Users interface {
		Create(context.Context, *User) error
		Delete(context.Context, string) error
		Get(context.Context, string) (*User, error)
	}
}

func NewStorage(db *sql.DB) Storage {
	userStore := &UserStore{db}

	return Storage{
		Posts: &PostStore{db, userStore},
		Users: &UserStore{db},
	}
}
