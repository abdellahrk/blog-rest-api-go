package entity

import "gorm.io/gorm"

type Blog struct {
	gorm.Model
	Title   string `json:"title"`
	Content string `json:"content"`
	Published bool  `json:"published"`
}

func (Blog) TableName() string {
	return "blog"
}
