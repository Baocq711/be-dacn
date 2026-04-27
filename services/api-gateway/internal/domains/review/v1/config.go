package v1

import "time"

type ClientTimeoutConfig struct {
	CreateReview           time.Duration
	GetReviewById          time.Duration
	ListReviewsByProductId time.Duration
	GetProductRatingStats  time.Duration
	DeleteMyReview         time.Duration
	ListReviews            time.Duration
	ModerateReview         time.Duration
	DeleteReview           time.Duration
}

type ClientTimeWaitConfig struct {
	CreateReview           time.Duration
	GetReviewById          time.Duration
	ListReviewsByProductId time.Duration
	GetProductRatingStats  time.Duration
	DeleteMyReview         time.Duration
	ListReviews            time.Duration
	ModerateReview         time.Duration
	DeleteReview           time.Duration
}
