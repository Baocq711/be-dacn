package v1

import "time"

type ClientTimeoutConfig struct {
	ListTags            time.Duration
	CreateTag           time.Duration
	GetTagById          time.Duration
	GetTagBySlug        time.Duration
	UpdateTag           time.Duration
	DeleteTag           time.Duration
	ListTagsByProductId time.Duration
	AddProductTag       time.Duration
	RemoveProductTag    time.Duration
}

type ClientTimeWaitConfig struct {
	ListTags            time.Duration
	CreateTag           time.Duration
	GetTagById          time.Duration
	GetTagBySlug        time.Duration
	UpdateTag           time.Duration
	DeleteTag           time.Duration
	ListTagsByProductId time.Duration
	AddProductTag       time.Duration
	RemoveProductTag    time.Duration
}
