package v1

import (
	"context"
	"errors"
	"fmt"

	productDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/google/uuid"
	"github.com/gosimple/slug"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ProductRepository interface {
	CheckProductExists(context.Context, *productDtoV1.CheckProductExistsParams) (bool, error)
}

type ServiceDeps struct {
	Repository        Repository
	ProductRepository ProductRepository

	Grpc *grpc.Error
}

type Service interface {
	CreateTag(context.Context, *dto.CreateTagInput, metadata.RequestMetadata) (*dto.CreateTagResponse, error)
	GetTagById(context.Context, *dto.GetTagByIdInput, metadata.RequestMetadata) (*dto.GetTagResponse, error)
	GetTagBySlug(context.Context, *dto.GetTagBySlugInput, metadata.RequestMetadata) (*dto.GetTagResponse, error)
	ListTags(context.Context, *dto.ListTagsInput, metadata.RequestMetadata) (*dto.ListTagsResponse, error)
	UpdateTag(context.Context, *dto.UpdateTagInput, metadata.RequestMetadata) (*dto.UpdateTagResponse, error)
	DeleteTag(context.Context, *dto.DeleteTagInput, metadata.RequestMetadata) error
	AddProductTag(context.Context, *dto.AddProductTagInput, metadata.RequestMetadata) error
	RemoveProductTag(context.Context, *dto.RemoveProductTagInput, metadata.RequestMetadata) error
	ListTagsByProductId(context.Context, *dto.ListTagsByProductIdInput, metadata.RequestMetadata) (*dto.ListTagsByProductIdResponse, error)
}

type service struct {
	repository        Repository
	productRepository ProductRepository
	grpc              *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:        deps.Repository,
		productRepository: deps.ProductRepository,
		grpc:              deps.Grpc,
	}
}

func (s *service) CreateTag(ctx context.Context, input *dto.CreateTagInput, md metadata.RequestMetadata) (*dto.CreateTagResponse, error) {
	tagSlug := slug.Make(input.Name)

	slugExists, err := s.repository.CheckTagSlugExists(ctx, &dto.CheckTagSlugExistsParams{
		Slug: tagSlug,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra tag slug tồn tại")
	}
	if slugExists {
		tagSlug = fmt.Sprintf("%s-%s", tagSlug, uuid.New().String()[:8])
	}

	result, err := s.repository.CreateTag(ctx, &dto.CreateTagParams{
		Name:        input.Name,
		Slug:        tagSlug,
		Description: input.Description,
		Icon:        input.Icon,
		Color:       input.Color,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo tag")
	}

	return &dto.CreateTagResponse{
		Tag: &dto.Tag{
			TagId:       result.TagId,
			Name:        result.Name,
			Slug:        result.Slug,
			Description: result.Description,
			Icon:        result.Icon,
			Color:       result.Color,
			IsActive:    result.IsActive,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
		},
	}, nil
}

func (s *service) GetTagById(ctx context.Context, input *dto.GetTagByIdInput, md metadata.RequestMetadata) (*dto.GetTagResponse, error) {
	result, err := s.repository.GetTagById(ctx, &dto.GetTagByIdParams{
		TagId: input.TagId,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy tag theo Id")
	}

	return &dto.GetTagResponse{
		Tag: &dto.Tag{
			TagId:       result.TagId,
			Name:        result.Name,
			Slug:        result.Slug,
			Description: result.Description,
			Icon:        result.Icon,
			Color:       result.Color,
			IsActive:    result.IsActive,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
		},
	}, nil
}

func (s *service) GetTagBySlug(ctx context.Context, input *dto.GetTagBySlugInput, md metadata.RequestMetadata) (*dto.GetTagResponse, error) {
	result, err := s.repository.GetTagBySlug(ctx, &dto.GetTagBySlugParams{
		Slug: input.Slug,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy tag theo slug")
	}

	return &dto.GetTagResponse{
		Tag: &dto.Tag{
			TagId:       result.TagId,
			Name:        result.Name,
			Slug:        result.Slug,
			Description: result.Description,
			Icon:        result.Icon,
			Color:       result.Color,
			IsActive:    result.IsActive,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
		},
	}, nil
}

func (s *service) ListTags(ctx context.Context, input *dto.ListTagsInput, md metadata.RequestMetadata) (*dto.ListTagsResponse, error) {
	page := defaultPage
	limit := defaultLimit
	var search *string
	var order *string

	if input.PaginationRequest != nil {
		if input.Page != nil && *input.Page > 0 {
			page = *input.Page
		}
		if input.Limit != nil && *input.Limit > 0 {
			limit = *input.Limit
		}
		if input.Order != nil {
			value := input.Order.String()
			order = &value
		}
		search = input.Search
	}

	if limit == 0 {
		limit = defaultLimit
	}

	offset := (page - 1) * limit

	results, err := s.repository.ListTags(ctx, &dto.ListTagsParams{
		Search:  search,
		OrderBy: input.OrderBy,
		Order:   order,
		Offset:  offset,
		Limit:   limit,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách tags")
	}

	totalItems, err := s.repository.CountTags(ctx, &dto.CountTagsParams{
		Search: search,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm tags")
	}

	tags := make([]*dto.Tag, len(results))
	for i, result := range results {
		tags[i] = &dto.Tag{
			TagId:       result.TagId,
			Name:        result.Name,
			Slug:        result.Slug,
			Description: result.Description,
			Icon:        result.Icon,
			Color:       result.Color,
			IsActive:    result.IsActive,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
		}
	}

	return &dto.ListTagsResponse{
		Tags: tags,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  totalItems,
			TotalPages:  (totalItems + limit - 1) / limit,
		},
	}, nil
}

func (s *service) UpdateTag(ctx context.Context, input *dto.UpdateTagInput, md metadata.RequestMetadata) (*dto.UpdateTagResponse, error) {
	if input.Name == nil &&
		input.Description == nil &&
		input.Icon == nil &&
		input.Color == nil &&
		input.IsActive == nil {
		return nil, s.grpc.InvalidArgument("Cần cung cấp ít nhất một trường để cập nhật tag")
	}

	params := &dto.UpdateTagParams{
		TagId:       input.TagId,
		Name:        input.Name,
		Description: input.Description,
		Icon:        input.Icon,
		Color:       input.Color,
		IsActive:    input.IsActive,
	}

	if input.Name != nil {
		tagSlug := slug.Make(*input.Name)
		slugExists, err := s.repository.CheckTagSlugExists(ctx, &dto.CheckTagSlugExistsParams{
			Slug: tagSlug,
		})
		if err != nil {
			if errors.Is(err, ErrTagNotFound) {
				return nil, s.grpc.NotFound("Tag không tồn tại")
			}
			if errors.Is(err, ErrTagSlugAlreadyExists) {
				return nil, s.grpc.AlreadyExists("Slug tag đã tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra tag slug tồn tại")
		}
		if slugExists {
			tagSlug = fmt.Sprintf("%s-%s", tagSlug, uuid.New().String()[:8])
		}

		params.Slug = &tagSlug
	}

	result, err := s.repository.UpdateTag(ctx, params)
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật tag")
	}

	return &dto.UpdateTagResponse{
		Tag: &dto.Tag{
			TagId:       result.TagId,
			Name:        result.Name,
			Slug:        result.Slug,
			Description: result.Description,
			Icon:        result.Icon,
			Color:       result.Color,
			IsActive:    result.IsActive,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
		},
	}, nil
}

func (s *service) DeleteTag(ctx context.Context, input *dto.DeleteTagInput, md metadata.RequestMetadata) error {
	err := s.repository.DeleteTag(ctx, &dto.DeleteTagParams{
		TagId: input.TagId,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi xoá tag")
	}

	return nil
}

func (s *service) AddProductTag(ctx context.Context, input *dto.AddProductTagInput, md metadata.RequestMetadata) error {
	productExists, err := s.productRepository.CheckProductExists(ctx, &productDtoV1.CheckProductExistsParams{
		ProductId: input.ProductId,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm tồn tại")
	}
	if !productExists {
		return s.grpc.NotFound("Sản phẩm không tồn tại")
	}

	_, err = s.repository.GetTagById(ctx, &dto.GetTagByIdParams{
		TagId: input.TagId,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra tag tồn tại")
	}

	err = s.repository.AddProductTag(ctx, &dto.AddProductTagParams{
		ProductId: input.ProductId,
		TagId:     input.TagId,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi gắn tag cho sản phẩm")
	}

	return nil
}

func (s *service) RemoveProductTag(ctx context.Context, input *dto.RemoveProductTagInput, md metadata.RequestMetadata) error {
	exists, err := s.repository.CheckProductTagExists(ctx, &dto.CheckProductTagExistsParams{
		ProductId: input.ProductId,
		TagId:     input.TagId,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm đã gắn tag tồn tại")
	}
	if !exists {
		return s.grpc.NotFound("Sản phẩm chưa được gắn tag này")
	}

	err = s.repository.RemoveProductTag(ctx, &dto.RemoveProductTagParams{
		ProductId: input.ProductId,
		TagId:     input.TagId,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi gỡ tag khỏi sản phẩm")
	}

	return nil
}

func (s *service) ListTagsByProductId(ctx context.Context, input *dto.ListTagsByProductIdInput, md metadata.RequestMetadata) (*dto.ListTagsByProductIdResponse, error) {
	results, err := s.repository.ListTagsByProductId(ctx, &dto.ListTagsByProductIdParams{
		ProductId: input.ProductId,
	})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		if errors.Is(err, ErrTagSlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug tag đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách tags")
	}

	tags := make([]*dto.Tag, len(results))
	for i, result := range results {
		tags[i] = &dto.Tag{
			TagId:       result.TagId,
			Name:        result.Name,
			Slug:        result.Slug,
			Description: result.Description,
			Icon:        result.Icon,
			Color:       result.Color,
			IsActive:    result.IsActive,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
		}
	}

	return &dto.ListTagsByProductIdResponse{
		Tags: tags,
	}, nil
}
