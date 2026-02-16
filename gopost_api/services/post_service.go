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

func (s *PostService) CreatePost(c context.Context, post *models.Post) error {
	err := s.repo.Create(c, post)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostService) GetPostByID(c context.Context, id uint) (*models.Post, error) {
	post, err := s.repo.FindByID(c, id)
	if err != nil {
		return nil, err
	}
	return post, nil
}

func (s *PostService) UpdatePost(c context.Context, post *models.Post) error {
	err := s.repo.Update(c, post)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostService) DeletePost(c context.Context, id uint) error {
	err := s.repo.Delete(c, id)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostService) GetPostsByUserID(c context.Context, userID uint) ([]models.Post, error) {
	posts, err := s.repo.FindByUserID(c, userID)
	if err != nil {
		return []models.Post{}, err
	}
	return posts, nil
}
