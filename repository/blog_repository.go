package repository

import (
	"gorm.io/gorm"
	"blog/entity"
)

type BlogRepository struct {
	db *gorm.DB
}

func InitializeDB(db *gorm.DB) *BlogRepository {
	return &BlogRepository{db: db}
}

func (r *BlogRepository) CreateBlog(blog *entity.Blog) (*entity.Blog, error) {
	db := r.db

	err := db.Create(blog).Error
	if err != nil {
		return nil, err
	}
	return blog, nil
}

func (r *BlogRepository) FindById(id uint) (*entity.Blog, error) {
	var blog entity.Blog
	err := r.db.First(&blog, id).Error
	if err != nil {
		return nil, err
	}
	return &blog, nil
}

func (r *BlogRepository) QueryAnyOne() (*entity.Blog, error) {
	db := r.db
	var blog entity.Blog
	err := db.Take(&blog).Error
	if err != nil {
		return nil, err
	}
	return &blog, nil
}
