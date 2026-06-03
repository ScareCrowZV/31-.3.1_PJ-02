package storage

import "GoNews/pkg/models"

type Interface interface {
	Posts() ([]models.Post, error)
	AddPost(models.Post) error
	UpdatePost(models.Post) error
	DeletePost(models.Post) error
}
