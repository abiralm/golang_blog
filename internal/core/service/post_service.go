package service

import (
	"blog_go/internal/core/domain"
	"blog_go/internal/core/port"
	"time"
)

type PostService struct {
	postRepo port.PostRepository
}

// NewPostService creates a new post service instance
func NewPostService (postRepo port.PostRepository) *PostService{
	return &PostService{
		postRepo,
	}
}

func (s* PostService) CreatePost(title string,content string) (*domain.Post, error){
	post := &domain.Post{
		Title :title,
		Content:content,
		CreatedAt: time.Now(),
	}
	if err := s.postRepo.Save(post); err != nil {
		return nil, err
	}
	return post, nil
}

func (s* PostService) ListPosts() ([]domain.Post,error){
	posts,err := s.postRepo.FindAll()
	if err !=nil {
		return nil,err
	}
	return posts,nil
}