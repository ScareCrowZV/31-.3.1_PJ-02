package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"

	"GoNews/pkg/models"
)

type Store struct {
	db *pgxpool.Pool
}

func New(constr string) (*Store, error) {
	db, err := pgxpool.Connect(context.Background(), constr)
	if err != nil {
		return nil, err
	}
	s := Store{
		db: db,
	}
	return &s, nil
}

func (s *Store) Posts() ([]models.Post, error) {
	rows, err := s.db.Query(context.Background(), `
		SELECT id, title, content, author_id FROM posts ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err = rows.Scan(&p.ID, &p.Title, &p.Content, &p.AuthorID)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (s *Store) AddPost(post models.Post) error {
	now := time.Now()
	err := s.db.QueryRow(context.Background(), `
		INSERT INTO posts (title, content, author_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`,
		post.Title,
		post.Content,
		post.AuthorID,
		now,
		now,
	).Scan(&post.ID)
	return err
}

func (s *Store) UpdatePost(post models.Post) error {
	_, err := s.db.Exec(context.Background(), `
		UPDATE posts 
		SET title = $1, content = $2, updated_at = $3
		WHERE id = $4
	`,
		post.Title,
		post.Content,
		time.Now(),
		post.ID,
	)
	return err
}

func (s *Store) DeletePost(post models.Post) error {
	_, err := s.db.Exec(context.Background(), `
		DELETE FROM posts WHERE id = $1
	`,
		post.ID,
	)
	return err
}

func (s *Store) Close() {
	if s.db != nil {
		s.db.Close()
	}
}
