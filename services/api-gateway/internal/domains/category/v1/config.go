package v1

import "time"

type ClientTimeoutConfig struct {
	ListCategories    time.Duration
	CreateCategory    time.Duration
	GetCategoryById   time.Duration
	GetCategoryBySlug time.Duration
	UpdateCategory    time.Duration
	DeleteCategory    time.Duration
}

type ClientTimeWaitConfig struct {
	ListCategories    time.Duration
	CreateCategory    time.Duration
	GetCategoryById   time.Duration
	GetCategoryBySlug time.Duration
	UpdateCategory    time.Duration
	DeleteCategory    time.Duration
}
