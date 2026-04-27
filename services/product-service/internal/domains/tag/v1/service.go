package v1

import (
	"context"
	"errors"
	"fmt"
	"strings"

	productDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
	"github.com/gosimple/slug"
)

type ProductRepository interface {
	CheckProductExists(context.Context, *productDtoV1.CheckProductExistsParams) (bool, error)
}

type ServiceDeps struct {
	TagRepository     Repository
	ProductRepository ProductRepository

	Grpc *grpc.Error
}

type Service interface {
	CreateTag(context.Context, *dto.CreateTagInput) (*dto.CreateTagResponse, error)
	GetTagById(context.Context, *dto.GetTagByIdInput) (*dto.GetTagResponse, error)
	GetTagBySlug(context.Context, *dto.GetTagBySlugInput) (*dto.GetTagResponse, error)
	ListTags(context.Context, *dto.ListTagsInput) (*dto.ListTagsResponse, error)
	UpdateTag(context.Context, *dto.UpdateTagInput) (*dto.UpdateTagResponse, error)
	DeleteTag(context.Context, *dto.DeleteTagInput) error
	AddProductTag(context.Context, *dto.AddProductTagInput) error
	RemoveProductTag(context.Context, *dto.RemoveProductTagInput) error
	ListTagsByProductId(context.Context, *dto.ListTagsByProductIdInput) (*dto.ListTagsByProductIdResponse, error)
}

type service struct {
	tagRepository     Repository
	productRepository ProductRepository
	grpc              *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		tagRepository:     deps.TagRepository,
		productRepository: deps.ProductRepository,
		grpc:              deps.Grpc,
	}
}

func (s *service) CreateTag(ctx context.Context, input *dto.CreateTagInput) (*dto.CreateTagResponse, error) {
	slug := slug.Make(input.Name)
	slugExists, err := s.tagRepository.CheckTagSlugExists(ctx, &dto.CheckTagSlugExistsParams{Slug: slug})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra tag slug tồn tại")
	}
	if slugExists {
		slug = fmt.Sprintf("%s-%s", slug, uuid.New().String()[:8])
	}

	result, err := s.tagRepository.CreateTag(ctx, &dto.CreateTagParams{
		Name:        input.Name,
		Slug:        slug,
		Description: input.Description,
		Icon:        input.Icon,
		Color:       input.Color,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo tag")
	}

	return &dto.CreateTagResponse{Tag: &dto.Tag{
		TagId:       result.TagId,
		Name:        result.Name,
		Slug:        result.Slug,
		Description: result.Description,
		Icon:        result.Icon,
		Color:       result.Color,
		IsActive:    result.IsActive,
		CreatedAt:   result.CreatedAt,
		UpdatedAt:   result.UpdatedAt,
	}}, nil
}

func (s *service) GetTagById(ctx context.Context, input *dto.GetTagByIdInput) (*dto.GetTagResponse, error) {
	result, err := s.tagRepository.GetTagById(ctx, &dto.GetTagByIdParams{TagId: input.TagId})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy tag theo Id")
	}

	return &dto.GetTagResponse{Tag: &dto.Tag{
		TagId:       result.TagId,
		Name:        result.Name,
		Slug:        result.Slug,
		Description: result.Description,
		Icon:        result.Icon,
		Color:       result.Color,
		IsActive:    result.IsActive,
		CreatedAt:   result.CreatedAt,
		UpdatedAt:   result.UpdatedAt,
	}}, nil
}

func (s *service) GetTagBySlug(ctx context.Context, input *dto.GetTagBySlugInput) (*dto.GetTagResponse, error) {
	result, err := s.tagRepository.GetTagBySlug(ctx, &dto.GetTagBySlugParams{Slug: input.Slug})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy tag theo slug")
	}

	return &dto.GetTagResponse{Tag: &dto.Tag{
		TagId:       result.TagId,
		Name:        result.Name,
		Slug:        result.Slug,
		Description: result.Description,
		Icon:        result.Icon,
		Color:       result.Color,
		IsActive:    result.IsActive,
		CreatedAt:   result.CreatedAt,
		UpdatedAt:   result.UpdatedAt,
	}}, nil
}

func (s *service) ListTags(ctx context.Context, input *dto.ListTagsInput) (*dto.ListTagsResponse, error) {
	if input.PaginationRequest == nil {
		input.PaginationRequest = &sharedDto.PaginationRequest{}
	}
	if input.Page == nil {
		input.Page = new(int64)
		*input.Page = 1
	}
	if input.Limit == nil {
		input.Limit = new(int64)
		*input.Limit = 10
	}
	page := max(1, *input.Page)
	limit := max(1, *input.Limit)
	offset := (page - 1) * limit

	var order *string
	if input.Order != nil {
		o := strings.ToLower(input.Order.String())
		order = &o
	}

	type tagsResult struct {
		tags []*dto.ListTagsResult
		err  error
	}
	type countResult struct {
		count int64
		err   error
	}

	tagsChan := make(chan tagsResult, 1)
	countChan := make(chan countResult, 1)

	go func() {
		tags, err := s.tagRepository.ListTags(ctx, &dto.ListTagsParams{
			Search:  input.Search,
			OrderBy: input.OrderBy,
			Order:   order,
			Offset:  offset,
			Limit:   limit,
		})
		tagsChan <- tagsResult{tags: tags, err: err}
	}()

	go func() {
		count, err := s.tagRepository.CountTags(ctx, &dto.CountTagsParams{Search: input.Search})
		countChan <- countResult{count: count, err: err}
	}()

	tResult := <-tagsChan
	cResult := <-countChan

	if tResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(tResult.err, "Lỗi khi lấy danh sách tags")
	}
	if cResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cResult.err, "Lỗi khi đếm tags")
	}

	tags := make([]*dto.Tag, len(tResult.tags))
	for i, t := range tResult.tags {
		tags[i] = &dto.Tag{
			TagId:       t.TagId,
			Name:        t.Name,
			Slug:        t.Slug,
			Description: t.Description,
			Icon:        t.Icon,
			Color:       t.Color,
			IsActive:    t.IsActive,
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		}
	}

	totalPages := (cResult.count + limit - 1) / limit

	return &dto.ListTagsResponse{
		Tags: tags,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cResult.count,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) UpdateTag(ctx context.Context, input *dto.UpdateTagInput) (*dto.UpdateTagResponse, error) {
	_, err := s.tagRepository.GetTagById(ctx, &dto.GetTagByIdParams{TagId: input.TagId})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, s.grpc.NotFound("Tag không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy tag để cập nhật")
	}

	updateParams := &dto.UpdateTagParams{
		TagId:       input.TagId,
		Name:        input.Name,
		Description: input.Description,
		Icon:        input.Icon,
		Color:       input.Color,
		IsActive:    input.IsActive,
	}

	if input.Name != nil {
		slug := slug.Make(*input.Name)
		slugExists, err := s.tagRepository.CheckTagSlugExists(ctx, &dto.CheckTagSlugExistsParams{Slug: slug})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra tag slug tồn tại")
		}
		if slugExists {
			slug = fmt.Sprintf("%s-%s", slug, uuid.New().String()[:8])
		}
		updateParams.Slug = &slug
	}

	result, err := s.tagRepository.UpdateTag(ctx, updateParams)
	if err != nil {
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
		}}, nil
}

func (s *service) DeleteTag(ctx context.Context, input *dto.DeleteTagInput) error {
	_, err := s.tagRepository.GetTagById(ctx, &dto.GetTagByIdParams{TagId: input.TagId})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return s.grpc.NotFound("Tag không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy tag để xóa")
	}

	if err := s.tagRepository.DeleteTag(ctx, &dto.DeleteTagParams{TagId: input.TagId}); err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi xóa tag")
	}

	return nil
}

func (s *service) AddProductTag(ctx context.Context, input *dto.AddProductTagInput) error {
	exists, err := s.productRepository.CheckProductExists(ctx, &productDtoV1.CheckProductExistsParams{ProductId: input.ProductId})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm tồn tại")
	}
	if !exists {
		return s.grpc.NotFound("Sản phẩm không tồn tại")
	}

	_, err = s.tagRepository.GetTagById(ctx, &dto.GetTagByIdParams{TagId: input.TagId})
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return s.grpc.NotFound("Tag không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy tag theo Id")
	}

	if err := s.tagRepository.AddProductTag(ctx, &dto.AddProductTagParams{
		ProductId: input.ProductId,
		TagId:     input.TagId,
	}); err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi gắn tag cho sản phẩm")
	}

	return nil
}

func (s *service) RemoveProductTag(ctx context.Context, input *dto.RemoveProductTagInput) error {
	exists, err := s.tagRepository.CheckProductTagExists(ctx, &dto.CheckProductTagExistsParams{
		ProductId: input.ProductId,
		TagId:     input.TagId,
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm đã gắn tag tồn tại")
	}
	if !exists {
		return s.grpc.NotFound("Sản phẩm chưa được gắn tag này")
	}

	if err := s.tagRepository.RemoveProductTag(ctx, &dto.RemoveProductTagParams{
		ProductId: input.ProductId,
		TagId:     input.TagId,
	}); err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi gỡ tag khỏi sản phẩm")
	}

	return nil
}

func (s *service) ListTagsByProductId(ctx context.Context, input *dto.ListTagsByProductIdInput) (*dto.ListTagsByProductIdResponse, error) {
	listTagsByProductIdResult, err := s.tagRepository.ListTagsByProductId(ctx, &dto.ListTagsByProductIdParams{ProductId: input.ProductId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách tags")
	}

	tags := make([]*dto.Tag, len(listTagsByProductIdResult))
	for i, t := range listTagsByProductIdResult {
		tags[i] = &dto.Tag{
			TagId:       t.TagId,
			Name:        t.Name,
			Slug:        t.Slug,
			Description: t.Description,
			Icon:        t.Icon,
			Color:       t.Color,
			IsActive:    t.IsActive,
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		}
	}

	return &dto.ListTagsByProductIdResponse{Tags: tags}, nil
}
