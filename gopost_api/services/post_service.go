package services

import (
	"context"

	"github.com/jamendieta/gopost-api/models"
	"github.com/jamendieta/gopost-api/repositories"
)

type PostService struct {
	repo *repositories.PostRepository
}

func NewPostService(repo *repositories.PostRepository) *PostService {
	return &PostService{repo: repo}
}

func (s *PostService) GetPosts(c context.Context) ([]models.Post, error) {
	posts, err := s.repo.FindAll(c)
	if err != nil {
		return []models.Post{}, err
	}
	return posts, nil
}
