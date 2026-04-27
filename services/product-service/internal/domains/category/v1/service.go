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
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/gosimple/slug"
)

type ServiceDeps struct {
	CategoryRepository Repository
	Cache              *cache.CategoryCache
	Tx                 db.TxManager

	Grpc *grpc.Error
}

type Service interface {
	CreateCategory(context.Context, *dto.CreateCategoryInput) (*dto.CreateCategoryResponse, error)
	GetCategoryById(context.Context, *dto.GetCategoryByIdInput) (*dto.GetCategoryResponse, error)
	GetCategoryBySlug(context.Context, *dto.GetCategoryBySlugInput) (*dto.GetCategoryResponse, error)
	ListCategories(context.Context, *dto.ListCategoriesInput) (*dto.ListCategoriesResponse, error)
	UpdateCategory(context.Context, *dto.UpdateCategoryInput) (*dto.UpdateCategoryResponse, error)
	DeleteCategory(context.Context, *dto.DeleteCategoryInput) error
}

type service struct {
	categoryRepository Repository
	cache              *cache.CategoryCache
	tx                 db.TxManager
	grpc               *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		categoryRepository: deps.CategoryRepository,
		cache:              deps.Cache,
		tx:                 deps.Tx,
		grpc:               deps.Grpc,
	}
}

func (s *service) CreateCategory(ctx context.Context, input *dto.CreateCategoryInput) (*dto.CreateCategoryResponse, error) {
	if input.Slug == nil || *input.Slug == "" {
		slug := slug.Make(input.Name)
		input.Slug = &slug
	}
	slugExists, err := s.categoryRepository.CheckCategoryExistsBySlug(ctx, &dto.CheckCategoryExistsBySlugParams{Slug: *input.Slug})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi kiểm tra slug danh mục")
	}
	if slugExists {
		return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
	}

	var path string = *input.Slug
	var level int64 = 0

	if input.ParentId != nil {
		parent, err := s.categoryRepository.GetCategoryById(ctx, &dto.GetCategoryByIdParams{CategoryId: *input.ParentId})
		if err != nil {
			return nil, s.grpc.NotFound("Danh mục cha không tồn tại")
		}
		path = strings.Join([]string{parent.Path, *input.Slug}, ".")
		level = parent.Level + 1
	}

	createCategoryResult, err := s.categoryRepository.CreateCategory(ctx, &dto.CreateCategoryParams{
		Name:  input.Name,
		Slug:  *input.Slug,
		Path:  path,
		Level: &level,
	})
	if err != nil {
		if errors.Is(err, ErrCategorySlugAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo danh mục")
	}

	if s.cache != nil {
		_ = s.cache.InvalidateAllCaches(ctx)
	}

	return &dto.CreateCategoryResponse{Category: &dto.Category{
		CategoryId: createCategoryResult.CategoryId,
		Name:       createCategoryResult.Name,
		Slug:       createCategoryResult.Slug,
		Path:       createCategoryResult.Path,
		Level:      createCategoryResult.Level,
		IsActive:   createCategoryResult.IsActive,
		CreatedAt:  createCategoryResult.CreatedAt,
		UpdatedAt:  createCategoryResult.UpdatedAt,
	}}, nil
}

func (s *service) GetCategoryById(ctx context.Context, input *dto.GetCategoryByIdInput) (*dto.GetCategoryResponse, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetCategoryById(ctx, input.CategoryId.String()); err == nil {
			var resp dto.GetCategoryResponse
			if err := json.Unmarshal(cached, &resp); err == nil {
				return &resp, nil
			}
		}
	}

	getCategoryByIdResult, err := s.categoryRepository.GetCategoryById(ctx, &dto.GetCategoryByIdParams{CategoryId: input.CategoryId})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục theo Id")
	}

	resp := &dto.GetCategoryResponse{Category: &dto.Category{
		CategoryId: getCategoryByIdResult.CategoryId,
		Name:       getCategoryByIdResult.Name,
		Slug:       getCategoryByIdResult.Slug,
		Path:       getCategoryByIdResult.Path,
		Level:      getCategoryByIdResult.Level,
		IsActive:   getCategoryByIdResult.IsActive,
		CreatedAt:  getCategoryByIdResult.CreatedAt,
		UpdatedAt:  getCategoryByIdResult.UpdatedAt,
	}}

	if s.cache != nil {
		if data, err := json.Marshal(resp); err == nil {
			_ = s.cache.SetCategoryById(ctx, input.CategoryId.String(), data)
		}
	}

	return resp, nil
}

func (s *service) GetCategoryBySlug(ctx context.Context, input *dto.GetCategoryBySlugInput) (*dto.GetCategoryResponse, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetCategoryBySlug(ctx, input.Slug); err == nil {
			var resp dto.GetCategoryResponse
			if err := json.Unmarshal(cached, &resp); err == nil {
				return &resp, nil
			}
		}
	}

	getCategoryBySlugResult, err := s.categoryRepository.GetCategoryBySlug(ctx, &dto.GetCategoryBySlugParams{Slug: input.Slug})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục theo slug")
	}

	resp := &dto.GetCategoryResponse{Category: &dto.Category{
		CategoryId: getCategoryBySlugResult.CategoryId,
		Name:       getCategoryBySlugResult.Name,
		Slug:       getCategoryBySlugResult.Slug,
		Path:       getCategoryBySlugResult.Path,
		Level:      getCategoryBySlugResult.Level,
		IsActive:   getCategoryBySlugResult.IsActive,
		CreatedAt:  getCategoryBySlugResult.CreatedAt,
		UpdatedAt:  getCategoryBySlugResult.UpdatedAt,
	}}

	if s.cache != nil {
		if data, err := json.Marshal(resp); err == nil {
			_ = s.cache.SetCategoryBySlug(ctx, input.Slug, data)
		}
	}

	return resp, nil
}

func (s *service) ListCategories(ctx context.Context, input *dto.ListCategoriesInput) (*dto.ListCategoriesResponse, error) {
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

	var cacheKey string
	if s.cache != nil {
		cacheKey = cache.BuildListCacheKey(map[string]any{
			"search": input.Search,
			"page":   page,
			"limit":  limit,
		})
		if cached, err := s.cache.GetCategoryList(ctx, cacheKey); err == nil {
			var resp dto.ListCategoriesResponse
			if err := json.Unmarshal(cached, &resp); err == nil {
				return &resp, nil
			}
		}
	}

	type categoriesResult struct {
		categories []*dto.ListCategoriesResult
		err        error
	}
	type countResult struct {
		count int64
		err   error
	}
	categoriesChan := make(chan categoriesResult, 1)
	countChan := make(chan countResult, 1)
	go func() {
		categories, err := s.categoryRepository.ListCategories(ctx, &dto.ListCategoriesParams{
			Search: input.Search,
			Offset: offset,
			Limit:  limit,
		})
		categoriesChan <- categoriesResult{categories: categories, err: err}
	}()
	go func() {
		count, err := s.categoryRepository.CountCategories(ctx, &dto.CountCategoriesParams{Search: input.Search})
		countChan <- countResult{count: count, err: err}
	}()
	catResult := <-categoriesChan
	cntResult := <-countChan
	if catResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(catResult.err, "Lỗi khi lấy danh mục")
	}
	if cntResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cntResult.err, "Lỗi khi đếm danh mục")
	}

	categories := make([]*dto.Category, len(catResult.categories))
	for i, c := range catResult.categories {
		categories[i] = &dto.Category{
			CategoryId: c.CategoryId,
			Name:       c.Name,
			Slug:       c.Slug,
			Path:       c.Path,
			Level:      c.Level,
			IsActive:   c.IsActive,
			CreatedAt:  c.CreatedAt,
			UpdatedAt:  c.UpdatedAt,
		}
	}

	totalPages := (cntResult.count + limit - 1) / limit

	resp := &dto.ListCategoriesResponse{
		Categories: categories,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cntResult.count,
			TotalPages:  totalPages,
		},
	}

	if s.cache != nil && cacheKey != "" {
		if data, err := json.Marshal(resp); err == nil {
			_ = s.cache.SetCategoryList(ctx, cacheKey, data)
		}
	}

	return resp, nil
}

func (s *service) UpdateCategory(ctx context.Context, input *dto.UpdateCategoryInput) (*dto.UpdateCategoryResponse, error) {
	existing, err := s.categoryRepository.GetCategoryById(ctx, &dto.GetCategoryByIdParams{CategoryId: input.CategoryId})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return nil, s.grpc.NotFound("Danh mục không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục để cập nhật")
	}

	updateCategoryParams := &dto.UpdateCategoryParams{
		CategoryId: input.CategoryId,
		Name:       input.Name,
		Slug:       &existing.Slug,
		IsActive:   input.IsActive,
	}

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
		slugExists, err := s.categoryRepository.CheckCategoryExistsBySlug(ctx, &dto.CheckCategoryExistsBySlugParams{
			Slug:              newSlug,
			ExcludeCategoryId: &input.CategoryId,
		})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra slug danh mục tồn tại")
		}
		if slugExists {
			return nil, s.grpc.AlreadyExists("Slug của danh mục đã tồn tại")
		}
		updateCategoryParams.Slug = &newSlug
	}

	if input.ParentId != nil {
		parent, err := s.categoryRepository.GetCategoryById(ctx, &dto.GetCategoryByIdParams{CategoryId: *input.ParentId})
		if err != nil {
			if errors.Is(err, ErrCategoryNotFound) {
				return nil, s.grpc.NotFound("Danh mục cha không tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục cha")
		}
		newPath := strings.Join([]string{parent.Path, *updateCategoryParams.Slug}, ".")
		newLevel := parent.Level + 1
		updateCategoryParams.Path = &newPath
		updateCategoryParams.Level = &newLevel
	} else if updateCategoryParams.Slug != nil {
		parts := strings.Split(existing.Path, ".")
		parts[len(parts)-1] = *updateCategoryParams.Slug
		newPath := strings.Join(parts, ".")
		updateCategoryParams.Path = &newPath
	}

	var updateCategoryResult *dto.UpdateCategoryResult

	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		txRepo := NewRepository(q)

		var txErr error
		updateCategoryResult, txErr = txRepo.UpdateCategory(ctx, updateCategoryParams)
		if txErr != nil {
			return txErr
		}

		if updateCategoryParams.Path != nil && existing.Path != *updateCategoryParams.Path {
			return txRepo.UpdateDescendantPaths(ctx, &dto.UpdateDescendantPathsParams{
				OldPath:    existing.Path,
				NewPath:    *updateCategoryParams.Path,
				CategoryId: input.CategoryId,
			})
		}

		return nil
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật danh mục")
	}

	if s.cache != nil {
		_ = s.cache.InvalidateAllCaches(ctx)
	}

	return &dto.UpdateCategoryResponse{Category: &dto.Category{
		CategoryId: updateCategoryResult.CategoryId,
		Name:       updateCategoryResult.Name,
		Slug:       updateCategoryResult.Slug,
		Path:       updateCategoryResult.Path,
		Level:      updateCategoryResult.Level,
		IsActive:   updateCategoryResult.IsActive,
		CreatedAt:  updateCategoryResult.CreatedAt,
		UpdatedAt:  updateCategoryResult.UpdatedAt,
	}}, nil
}

func (s *service) DeleteCategory(ctx context.Context, input *dto.DeleteCategoryInput) error {
	_, err := s.categoryRepository.GetCategoryById(ctx, &dto.GetCategoryByIdParams{CategoryId: input.CategoryId})
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			return s.grpc.NotFound("Danh mục không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh mục để xóa")
	}
	hasProducts, err := s.categoryRepository.CheckCategoryHasProducts(ctx, &dto.CheckCategoryHasProductsParams{CategoryId: &input.CategoryId})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm trong danh mục")
	}
	if hasProducts {
		return s.grpc.FailedPrecondition("Không thể xóa danh mục đang có sản phẩm")
	}

	hasChildren, err := s.categoryRepository.CheckCategoryHasChildren(ctx, &dto.CheckCategoryHasChildrenParams{CategoryId: input.CategoryId})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra danh mục con")
	}
	if hasChildren {
		return s.grpc.FailedPrecondition("Không thể xóa danh mục đang có danh mục con")
	}

	if err := s.categoryRepository.DeleteCategory(ctx, &dto.DeleteCategoryParams{CategoryId: input.CategoryId}); err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi xóa danh mục")
	}

	if s.cache != nil {
		_ = s.cache.InvalidateAllCaches(ctx)
	}

	return nil
}
