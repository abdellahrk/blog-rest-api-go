package service

import (
	"blog/repository"
	"blog/entity"
)

type BlogService struct {
	repo *repository.BlogRepository
}

func InitializeService(repo *repository.BlogRepository) *BlogService {
	return &BlogService{repo: repo}
}

func (s *BlogService) CreateBlog(blog entity.Blog) error {
	_, err := s.repo.CreateBlog(&blog)
	return err
}

func (s *BlogService) QueryAnyOne() (*entity.Blog, error) {
	blog, err := s.repo.QueryAnyOne()
	if err != nil {
		return nil, err
	}
	return blog, nil
}

func (s *BlogService) FindById(id uint) (*entity.Blog, error) {
	blog, err := s.repo.FindById(id)
	if err != nil {
		return nil, err
	}
	return blog, nil
}
