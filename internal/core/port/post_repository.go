package port

import "blog_go/internal/core/domain"

type PostRepository interface {
	Save(post *domain.Post) error
	FindByID(id int64) (*domain.Post, error)
	FindAll() ([]domain.Post, error)
	Delete(id int64) error
}

type PostService interface {
	CreatePost(title string, content string) (*domain.Post, error)
	GetPost(id int64) (*domain.Post, error)
	ListPosts() ([]domain.Post, error)
	UpdatePost(id int64, title, content string) error
	DeletePost(id int64) error
} 