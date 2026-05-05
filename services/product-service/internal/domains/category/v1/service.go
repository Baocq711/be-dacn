package v1

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/cache"
	"github.com/Baocq711/be-dacn/product-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/gosimple/slug"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ServiceDeps struct {
	Repository       Repository
	RepositoryMapper dto.RepositoryMapper
	Cache            *cache.CategoryCache
	Tx               db.TxManager

	Grpc *grpc.Error
}

type Service interface {
	CreateCategory(context.Context, *dto.CreateCategoryInput, metadata.RequestMetadata) (*dto.CreateCategoryResponse, error)
	GetCategoryById(context.Context, *dto.GetCategoryByIdInput, metadata.RequestMetadata) (*dto.GetCategoryResponse, error)
	GetCategoryBySlug(context.Context, *dto.GetCategoryBySlugInput, metadata.RequestMetadata) (*dto.GetCategoryResponse, error)
	ListCategories(context.Context, *dto.ListCategoriesInput, metadata.RequestMetadata) (*dto.ListCategoriesResponse, error)
	UpdateCategory(context.Context, *dto.UpdateCategoryInput, metadata.RequestMetadata) (*dto.UpdateCategoryResponse, error)
	DeleteCategory(context.Context, *dto.DeleteCategoryInput, metadata.RequestMetadata) error
}

type service struct {
	repository       Repository
	repositoryMapper dto.RepositoryMapper
	cache            *cache.CategoryCache
	tx               db.TxManager
	grpc             *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:       deps.Repository,
		repositoryMapper: deps.RepositoryMapper,
		cache:            deps.Cache,
		tx:               deps.Tx,
		grpc:             deps.Grpc,
	}
}

func (s *service) CreateCategory(ctx context.Context, input *dto.CreateCategoryInput, md metadata.RequestMetadata) (*dto.CreateCategoryResponse, error) {
	categorySlug := slug.Make(input.Name)
	if input.Slug != nil && *input.Slug != "" {
		categorySlug = slug.Make(*input.Slug)
	}

	slugExists, err := s.repository.CheckCategoryExistsBySlug(ctx, &dto.CheckCategoryExistsBySlugParams{
		Slug: categorySlug,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi kiểm tra slug danh mục")
	}
	if slugExists {
		return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
	}

	path := categorySlug
	level := int64(0)

	if input.ParentId != nil {
		parent, err := s.repository.GetCategoryById(ctx, &dto.GetCategoryByIdParams{
			CategoryId: *input.ParentId,
		})
		if err != nil {
			if errors.Is(err, ErrCategoryNotFound) {
				return nil, s.grpc.NotFound("Danh mục cha không tồn tại")
			}
			if errors.Is(err, ErrCategoryNotFound) {
				return nil, s.grpc.NotFound("Danh mục không tồn tại")
			}
			if errors.Is(err, ErrCategorySlugAlreadyExists) {
				return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục cha")
		}

		path = strings.Join([]string{parent.Path, categorySlug}, ".")
		level = parent.Level + 1
	}

	result, err := s.repository.CreateCategory(ctx, &dto.CreateCategoryParams{
		Name:  input.Name,
		Slug:  categorySlug,
		Path:  path,
		Level: &level,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo danh mục")
	}

	if s.cache != nil {
		_ = s.cache.InvalidateAllCaches(ctx)
	}

	createdAt := result.CreatedAt
	updatedAt := result.UpdatedAt

	return &dto.CreateCategoryResponse{
		Category: &dto.Category{
			CategoryId: result.CategoryId,
			Name:       result.Name,
			Slug:       result.Slug,
			Path:       result.Path,
			Level:      result.Level,
			IsActive:   result.IsActive,
			CreatedAt:  &createdAt,
			UpdatedAt:  &updatedAt,
		},
	}, nil
}

func (s *service) GetCategoryById(ctx context.Context, input *dto.GetCategoryByIdInput, md metadata.RequestMetadata) (*dto.GetCategoryResponse, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetCategoryById(ctx, input.CategoryId.String()); err == nil {
			var response dto.GetCategoryResponse
			if err := json.Unmarshal(cached, &response); err == nil {
				return &response, nil
			}
		}
	}

	result, err := s.repository.GetCategoryById(ctx, &dto.GetCategoryByIdParams{
		CategoryId: input.CategoryId,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục theo Id")
	}

	createdAt := result.CreatedAt
	updatedAt := result.UpdatedAt

	response := &dto.GetCategoryResponse{
		Category: &dto.Category{
			CategoryId: result.CategoryId,
			Name:       result.Name,
			Slug:       result.Slug,
			Path:       result.Path,
			Level:      result.Level,
			IsActive:   result.IsActive,
			CreatedAt:  &createdAt,
			UpdatedAt:  &updatedAt,
		},
	}

	if s.cache != nil {
		if data, err := json.Marshal(response); err == nil {
			_ = s.cache.SetCategoryById(ctx, input.CategoryId.String(), data)
		}
	}

	return response, nil
}

func (s *service) GetCategoryBySlug(ctx context.Context, input *dto.GetCategoryBySlugInput, md metadata.RequestMetadata) (*dto.GetCategoryResponse, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetCategoryBySlug(ctx, input.Slug); err == nil {
			var response dto.GetCategoryResponse
			if err := json.Unmarshal(cached, &response); err == nil {
				return &response, nil
			}
		}
	}

	result, err := s.repository.GetCategoryBySlug(ctx, &dto.GetCategoryBySlugParams{
		Slug: input.Slug,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục theo slug")
	}

	createdAt := result.CreatedAt
	updatedAt := result.UpdatedAt

	response := &dto.GetCategoryResponse{
		Category: &dto.Category{
			CategoryId: result.CategoryId,
			Name:       result.Name,
			Slug:       result.Slug,
			Path:       result.Path,
			Level:      result.Level,
			IsActive:   result.IsActive,
			CreatedAt:  &createdAt,
			UpdatedAt:  &updatedAt,
		},
	}

	if s.cache != nil {
		if data, err := json.Marshal(response); err == nil {
			_ = s.cache.SetCategoryBySlug(ctx, input.Slug, data)
		}
	}

	return response, nil
}

func (s *service) ListCategories(ctx context.Context, input *dto.ListCategoriesInput, md metadata.RequestMetadata) (*dto.ListCategoriesResponse, error) {
	page := defaultPage
	limit := defaultLimit
	var search *string

	if input.PaginationRequest != nil {
		if input.PaginationRequest.Page != nil && *input.PaginationRequest.Page > 0 {
			page = *input.PaginationRequest.Page
		}
		if input.PaginationRequest.Limit != nil && *input.PaginationRequest.Limit > 0 {
			limit = *input.PaginationRequest.Limit
		}
		search = input.PaginationRequest.Search
	}

	if limit == 0 {
		limit = defaultLimit
	}

	offset := (page - 1) * limit

	cacheKey := ""
	if s.cache != nil {
		cacheKey = cache.BuildListCacheKey(map[string]any{
			"search": search,
			"page":   page,
			"limit":  limit,
		})

		if cached, err := s.cache.GetCategoryList(ctx, cacheKey); err == nil {
			var response dto.ListCategoriesResponse
			if err := json.Unmarshal(cached, &response); err == nil {
				return &response, nil
			}
		}
	}

	results, err := s.repository.ListCategories(ctx, &dto.ListCategoriesParams{
		Search: search,
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục")
	}

	totalItems, err := s.repository.CountCategories(ctx, &dto.CountCategoriesParams{
		Search: search,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm danh mục")
	}

	categories := make([]*dto.Category, len(results))
	for i, result := range results {
		createdAt := result.CreatedAt
		updatedAt := result.UpdatedAt

		categories[i] = &dto.Category{
			CategoryId: result.CategoryId,
			Name:       result.Name,
			Slug:       result.Slug,
			Path:       result.Path,
			Level:      result.Level,
			IsActive:   result.IsActive,
			CreatedAt:  &createdAt,
			UpdatedAt:  &updatedAt,
		}
	}

	response := &dto.ListCategoriesResponse{
		Categories: categories,
		PaginationResponse: &grpcDto.PaginationResponse{
			TotalItems:  totalItems,
			CurrentPage: page,
			PageSize:    limit,
			TotalPages:  (totalItems + limit - 1) / limit,
		},
	}

	if s.cache != nil && cacheKey != "" {
		if data, err := json.Marshal(response); err == nil {
			_ = s.cache.SetCategoryList(ctx, cacheKey, data)
		}
	}

	return response, nil
}

func (s *service) UpdateCategory(ctx context.Context, input *dto.UpdateCategoryInput, md metadata.RequestMetadata) (*dto.UpdateCategoryResponse, error) {
	if input.Name == nil && input.Slug == nil && input.ParentId == nil && input.IsActive == nil {
		return nil, s.grpc.InvalidArgument("Cần cung cấp ít nhất một trường để cập nhật danh mục")
	}

	existing, err := s.repository.GetCategoryById(ctx, &dto.GetCategoryByIdParams{
		CategoryId: input.CategoryId,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục để cập nhật")
	}

	params := &dto.UpdateCategoryParams{
		CategoryId: input.CategoryId,
		Name:       input.Name,
		IsActive:   input.IsActive,
	}

	effectiveSlug := existing.Slug

	if input.Slug != nil {
		newSlug := *input.Slug
		if newSlug == "" {
			if input.Name != nil {
				newSlug = slug.Make(*input.Name)
			} else {
				newSlug = existing.Slug
			}
		} else {
			newSlug = slug.Make(newSlug)
		}

		slugExists, err := s.repository.CheckCategoryExistsBySlug(ctx, &dto.CheckCategoryExistsBySlugParams{
			Slug:              newSlug,
			ExcludeCategoryId: &input.CategoryId,
		})
		if err != nil {
			if errors.Is(err, ErrCategoryNotFound) {
				return nil, s.grpc.NotFound("Danh mục không tồn tại")
			}
			if errors.Is(err, ErrCategorySlugAlreadyExists) {
				return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra slug danh mục tồn tại")
		}
		if slugExists {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}

		effectiveSlug = newSlug
		params.Slug = &newSlug
	}

	if input.ParentId != nil {
		if *input.ParentId == input.CategoryId {
			return nil, s.grpc.InvalidArgument("Danh mục cha không được trùng với danh mục hiện tại")
		}

		parent, err := s.repository.GetCategoryById(ctx, &dto.GetCategoryByIdParams{
			CategoryId: *input.ParentId,
		})
		if err != nil {
			if errors.Is(err, ErrCategoryNotFound) {
				return nil, s.grpc.NotFound("Danh mục cha không tồn tại")
			}
			if errors.Is(err, ErrCategoryNotFound) {
				return nil, s.grpc.NotFound("Danh mục không tồn tại")
			}
			if errors.Is(err, ErrCategorySlugAlreadyExists) {
				return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục cha")
		}

		if strings.HasPrefix(parent.Path+".", existing.Path+".") {
			return nil, s.grpc.InvalidArgument("Không thể chuyển danh mục vào danh mục con của chính nó")
		}

		newPath := strings.Join([]string{parent.Path, effectiveSlug}, ".")
		newLevel := parent.Level + 1
		params.Path = &newPath
		params.Level = &newLevel
	} else if params.Slug != nil {
		parts := strings.Split(existing.Path, ".")
		parts[len(parts)-1] = effectiveSlug
		newPath := strings.Join(parts, ".")
		params.Path = &newPath
	}

	var result *dto.UpdateCategoryResult

	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		txRepository := NewRepository(q, s.repositoryMapper)

		var txErr error
		result, txErr = txRepository.UpdateCategory(ctx, params)
		if txErr != nil {
			return txErr
		}

		if params.Path != nil && existing.Path != *params.Path {
			return txRepository.UpdateDescendantPaths(ctx, &dto.UpdateDescendantPathsParams{
				OldPath:    existing.Path,
				NewPath:    *params.Path,
				CategoryId: input.CategoryId,
			})
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật danh mục")
	}

	if s.cache != nil {
		_ = s.cache.InvalidateAllCaches(ctx)
	}

	createdAt := result.CreatedAt
	updatedAt := result.UpdatedAt

	return &dto.UpdateCategoryResponse{
		Category: &dto.Category{
			CategoryId: result.CategoryId,
			Name:       result.Name,
			Slug:       result.Slug,
			Path:       result.Path,
			Level:      result.Level,
			IsActive:   result.IsActive,
			CreatedAt:  &createdAt,
			UpdatedAt:  &updatedAt,
		},
	}, nil
}

func (s *service) DeleteCategory(ctx context.Context, input *dto.DeleteCategoryInput, md metadata.RequestMetadata) error {
	_, err := s.repository.GetCategoryById(ctx, &dto.GetCategoryByIdParams{
		CategoryId: input.CategoryId,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục để xoá")
	}

	hasProducts, err := s.repository.CheckCategoryHasProducts(ctx, &dto.CheckCategoryHasProductsParams{
		CategoryId: &input.CategoryId,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm trong danh mục")
	}
	if hasProducts {
		return s.grpc.FailedPrecondition("Không thể xoá danh mục đang có sản phẩm")
	}

	hasChildren, err := s.repository.CheckCategoryHasChildren(ctx, &dto.CheckCategoryHasChildrenParams{
		CategoryId: input.CategoryId,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra danh mục con")
	}
	if hasChildren {
		return s.grpc.FailedPrecondition("Không thể xoá danh mục đang có danh mục con")
	}

	err = s.repository.DeleteCategory(ctx, &dto.DeleteCategoryParams{
		CategoryId: input.CategoryId,
	})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return s.grpc.NotFound("Danh mục không tồn tại")
		}
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi xoá danh mục")
	}

	if s.cache != nil {
		_ = s.cache.InvalidateAllCaches(ctx)
	}

	return nil
}
