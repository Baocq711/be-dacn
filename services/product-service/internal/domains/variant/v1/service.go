package v1

import (
	"context"
	"errors"
	"strings"

	productDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/pkg/utils"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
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
	Grpc              *grpc.Error
}

type Service interface {
	CreateVariant(context.Context, *dto.CreateVariantInput, metadata.RequestMetadata) (*dto.CreateVariantResponse, error)
	GetVariantById(context.Context, *dto.GetVariantByIdInput, metadata.RequestMetadata) (*dto.GetVariantResponse, error)
	GetVariantBySku(context.Context, *dto.GetVariantBySkuInput, metadata.RequestMetadata) (*dto.GetVariantResponse, error)
	ListVariantsByProductId(context.Context, *dto.ListVariantsByProductIdInput, metadata.RequestMetadata) (*dto.ListVariantsResponse, error)
	UpdateVariant(context.Context, *dto.UpdateVariantInput, metadata.RequestMetadata) (*dto.UpdateVariantResponse, error)
	DeleteVariant(context.Context, *dto.DeleteVariantInput, metadata.RequestMetadata) error
	GetVariantsByIds(context.Context, *dto.GetVariantsByIdsInput, metadata.RequestMetadata) (*dto.GetVariantsByIdsResponse, error)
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

func (s *service) CreateVariant(ctx context.Context, input *dto.CreateVariantInput, md metadata.RequestMetadata) (*dto.CreateVariantResponse, error) {
	exists, err := s.productRepository.CheckProductExists(ctx, &productDtoV1.CheckProductExistsParams{
		ProductId: input.ProductId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm tồn tại")
	}
	if !exists {
		return nil, s.grpc.NotFound("Sản phẩm không tồn tại")
	}

	sku := utils.NormalizeSku(input.Sku)

	skuExists, err := s.repository.CheckSkuExists(ctx, &dto.CheckSkuExistsParams{
		Sku: sku,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra Sku tồn tại")
	}
	if skuExists {
		return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
	}

	result, err := s.repository.CreateVariant(ctx, &dto.CreateVariantParams{
		ProductId:         input.ProductId,
		Sku:               sku,
		Name:              input.Name,
		Price:             input.Price,
		Images:            input.Images,
		Attributes:        input.Attributes,
		Stock:             input.Stock,
		LowStockThreshold: input.LowStockThreshold,
		AllowPreOrder:     input.AllowPreOrder,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo biến thể")
	}

	return &dto.CreateVariantResponse{
		Variant: &dto.Variant{
			VariantId:         result.VariantId,
			ProductId:         result.ProductId,
			Sku:               result.Sku,
			Name:              result.Name,
			Price:             result.Price,
			Images:            result.Images,
			Attributes:        result.Attributes,
			CreatedAt:         result.CreatedAt,
			UpdatedAt:         result.UpdatedAt,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
		},
	}, nil
}

func (s *service) GetVariantById(ctx context.Context, input *dto.GetVariantByIdInput, md metadata.RequestMetadata) (*dto.GetVariantResponse, error) {
	result, err := s.repository.GetVariantById(ctx, &dto.GetVariantByIdParams{
		VariantId: input.VariantId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy biến thể theo Id")
	}

	return &dto.GetVariantResponse{
		Variant: &dto.Variant{
			VariantId:         result.VariantId,
			ProductId:         result.ProductId,
			Sku:               result.Sku,
			Name:              result.Name,
			Price:             result.Price,
			Images:            result.Images,
			Attributes:        result.Attributes,
			CreatedAt:         result.CreatedAt,
			UpdatedAt:         result.UpdatedAt,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
		},
	}, nil
}

func (s *service) GetVariantBySku(ctx context.Context, input *dto.GetVariantBySkuInput, md metadata.RequestMetadata) (*dto.GetVariantResponse, error) {
	result, err := s.repository.GetVariantBySku(ctx, &dto.GetVariantBySkuParams{
		Sku: utils.NormalizeSku(input.Sku),
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy biến thể theo Sku")
	}

	return &dto.GetVariantResponse{
		Variant: &dto.Variant{
			VariantId:         result.VariantId,
			ProductId:         result.ProductId,
			Sku:               result.Sku,
			Name:              result.Name,
			Price:             result.Price,
			Images:            result.Images,
			Attributes:        result.Attributes,
			CreatedAt:         result.CreatedAt,
			UpdatedAt:         result.UpdatedAt,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
		},
	}, nil
}

func (s *service) ListVariantsByProductId(ctx context.Context, input *dto.ListVariantsByProductIdInput, md metadata.RequestMetadata) (*dto.ListVariantsResponse, error) {
	page := defaultPage
	limit := defaultLimit
	var order *string

	if input.PaginationRequest != nil {
		if input.Page != nil && *input.Page > 0 {
			page = *input.Page
		}
		if input.Limit != nil && *input.Limit > 0 {
			limit = *input.Limit
		}
		if input.Order != nil {
			value := strings.ToLower(input.Order.String())
			order = &value
		}
	}

	if limit == 0 {
		limit = defaultLimit
	}

	offset := (page - 1) * limit

	results, err := s.repository.ListVariantsByProductId(ctx, &dto.ListVariantsByProductIdParams{
		ProductId: input.ProductId,
		OrderBy:   input.OrderBy,
		Order:     order,
		Offset:    offset,
		Limit:     limit,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách biến thể")
	}

	totalItems, err := s.repository.CountVariantsByProductId(ctx, &dto.CountVariantsByProductIdParams{
		ProductId: input.ProductId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm biến thể")
	}

	variants := make([]*dto.Variant, len(results))
	for i, result := range results {
		variants[i] = &dto.Variant{
			VariantId:         result.VariantId,
			ProductId:         result.ProductId,
			Sku:               result.Sku,
			Name:              result.Name,
			Price:             result.Price,
			Images:            result.Images,
			Attributes:        result.Attributes,
			CreatedAt:         result.CreatedAt,
			UpdatedAt:         result.UpdatedAt,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
		}
	}

	return &dto.ListVariantsResponse{
		Variants: variants,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  totalItems,
			TotalPages:  (totalItems + limit - 1) / limit,
		},
	}, nil
}

func (s *service) UpdateVariant(ctx context.Context, input *dto.UpdateVariantInput, md metadata.RequestMetadata) (*dto.UpdateVariantResponse, error) {
	if input.Sku == nil &&
		input.Name == nil &&
		input.Price == nil &&
		input.Images == nil &&
		input.Attributes == nil &&
		input.LowStockThreshold == nil &&
		input.AllowPreOrder == nil {
		return nil, s.grpc.InvalidArgument("Cần cung cấp ít nhất một trường để cập nhật biến thể")
	}

	var normalizedSku *string
	if input.Sku != nil {
		sku := utils.NormalizeSku(*input.Sku)

		skuExists, err := s.repository.CheckSkuExistsExcludeId(ctx, &dto.CheckSkuExistsExcludeIdParams{
			Sku:              sku,
			ExcludeVariantId: input.VariantId,
		})
		if err != nil {
			if errors.Is(err, ErrVariantNotFound) {
				return nil, s.grpc.NotFound("Biến thể không tồn tại")
			}
			if errors.Is(err, ErrVariantSkuAlreadyExists) {
				return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra Sku tồn tại")
		}
		if skuExists {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}

		normalizedSku = &sku
	}

	result, err := s.repository.UpdateVariant(ctx, &dto.UpdateVariantParams{
		VariantId:         input.VariantId,
		Sku:               normalizedSku,
		Name:              input.Name,
		Price:             input.Price,
		Images:            input.Images,
		Attributes:        input.Attributes,
		LowStockThreshold: input.LowStockThreshold,
		AllowPreOrder:     input.AllowPreOrder,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật biến thể")
	}

	return &dto.UpdateVariantResponse{
		Variant: &dto.Variant{
			VariantId:         result.VariantId,
			ProductId:         result.ProductId,
			Sku:               result.Sku,
			Name:              result.Name,
			Price:             result.Price,
			Images:            result.Images,
			Attributes:        result.Attributes,
			CreatedAt:         result.CreatedAt,
			UpdatedAt:         result.UpdatedAt,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
		},
	}, nil
}

func (s *service) DeleteVariant(ctx context.Context, input *dto.DeleteVariantInput, md metadata.RequestMetadata) error {
	err := s.repository.DeleteVariant(ctx, &dto.DeleteVariantParams{
		VariantId: input.VariantId,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi xoá biến thể")
	}

	return nil
}

func (s *service) GetVariantsByIds(ctx context.Context, input *dto.GetVariantsByIdsInput, md metadata.RequestMetadata) (*dto.GetVariantsByIdsResponse, error) {
	results, err := s.repository.GetVariantsByIds(ctx, &dto.GetVariantsByIdsParams{
		VariantIds: input.VariantIds,
	})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách biến thể")
	}

	variants := make([]*dto.Variant, len(results))
	for i, result := range results {
		variants[i] = &dto.Variant{
			VariantId:         result.VariantId,
			ProductId:         result.ProductId,
			Sku:               result.Sku,
			Name:              result.Name,
			Price:             result.Price,
			Images:            result.Images,
			Attributes:        result.Attributes,
			CreatedAt:         result.CreatedAt,
			UpdatedAt:         result.UpdatedAt,
			Stock:             result.Stock,
			ReservedStock:     result.ReservedStock,
			LowStockThreshold: result.LowStockThreshold,
			AllowPreOrder:     result.AllowPreOrder,
		}
	}

	return &dto.GetVariantsByIdsResponse{
		Variants: variants,
	}, nil
}
