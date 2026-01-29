package postgres

import (
	"blog_go/internal/core/domain"
	"context"
	"database/sql"
)

type PostgresPortRepository struct {
	db *sql.DB
}

func NewPostRepository (db *sql.DB) *PostgresPortRepository{
	return &PostgresPortRepository{db: db}
}

func (r* PostgresPortRepository) Save(post *domain.Post) error{
	query := `INSERT INTO posts (title,content,created_at) VALUES ($1,$2,$3)
	RETURNING id`

	row:= r.db.QueryRowContext(context.Background(),query,post.Title,post.Content,post.CreatedAt)
	err := row.Scan(&post.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r* PostgresPortRepository) FindAll() ([]domain.Post, error){
	query := `SELECT id, title, content,created_at 
	FROM posts
	ORDER BY created_at DESC`

	rows,err :=r.db.QueryContext(context.Background(),query)

	if err != nil {
		return nil,err
	}
	defer rows.Close()

	var posts []domain.Post
	for rows.Next() {
		var post domain.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil

}