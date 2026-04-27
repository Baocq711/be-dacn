package v1

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	productDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1/dto"
	"github.com/Baocq711/be-dacn/product-service/pkg/utils"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type ProductRepository interface {
	CheckProductExists(context.Context, *productDtoV1.CheckProductExistsParams) (bool, error)
}

type ServiceDeps struct {
	VariantRepository Repository
	ProductRepository ProductRepository

	Grpc *grpc.Error
}

type Service interface {
	CreateVariant(context.Context, *dto.CreateVariantInput) (*dto.CreateVariantResponse, error)
	GetVariantById(context.Context, *dto.GetVariantByIdInput) (*dto.GetVariantResponse, error)
	GetVariantBySku(context.Context, *dto.GetVariantBySkuInput) (*dto.GetVariantResponse, error)
	ListVariantsByProductId(context.Context, *dto.ListVariantsByProductIdInput) (*dto.ListVariantsResponse, error)
	UpdateVariant(context.Context, *dto.UpdateVariantInput) (*dto.UpdateVariantResponse, error)
	DeleteVariant(context.Context, *dto.DeleteVariantInput) error
	GetVariantsByIds(context.Context, *dto.GetVariantsByIdsInput) (*dto.GetVariantsByIdsResponse, error)
}

type service struct {
	variantRepository Repository
	productRepository ProductRepository
	grpc              *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		variantRepository: deps.VariantRepository,
		productRepository: deps.ProductRepository,
		grpc:              deps.Grpc,
	}
}

func (s *service) CreateVariant(ctx context.Context, input *dto.CreateVariantInput) (*dto.CreateVariantResponse, error) {
	exists, err := s.productRepository.CheckProductExists(ctx, &productDtoV1.CheckProductExistsParams{ProductId: input.ProductId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra sản phẩm tồn tại")
	}
	if !exists {
		return nil, s.grpc.NotFound("Sản phẩm không tồn tại")
	}

	sku := utils.NormalizeSku(input.Sku)
	skuExists, err := s.variantRepository.CheckSkuExists(ctx, &dto.CheckSkuExistsParams{Sku: sku})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra Sku tồn tại")
	}
	if skuExists {
		return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
	}

	result, err := s.variantRepository.CreateVariant(ctx, &dto.CreateVariantParams{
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
		if errors.Is(err, ErrVariantSkuAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi tạo biến thể")
	}

	return &dto.CreateVariantResponse{Variant: toVariant(result.VariantId, result.ProductId, result.Sku, result.Name, result.Price, result.Images, result.Attributes, result.CreatedAt, result.UpdatedAt, result.Stock, result.ReservedStock, result.LowStockThreshold, result.AllowPreOrder)}, nil
}

func (s *service) GetVariantById(ctx context.Context, input *dto.GetVariantByIdInput) (*dto.GetVariantResponse, error) {
	result, err := s.variantRepository.GetVariantById(ctx, &dto.GetVariantByIdParams{VariantId: input.VariantId})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy biến thể theo Id")
	}

	return &dto.GetVariantResponse{Variant: toVariant(result.VariantId, result.ProductId, result.Sku, result.Name, result.Price, result.Images, result.Attributes, result.CreatedAt, result.UpdatedAt, result.Stock, result.ReservedStock, result.LowStockThreshold, result.AllowPreOrder)}, nil
}

func (s *service) GetVariantBySku(ctx context.Context, input *dto.GetVariantBySkuInput) (*dto.GetVariantResponse, error) {
	result, err := s.variantRepository.GetVariantBySku(ctx, &dto.GetVariantBySkuParams{Sku: input.Sku})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy biến thể theo Sku")
	}

	return &dto.GetVariantResponse{Variant: toVariant(result.VariantId, result.ProductId, result.Sku, result.Name, result.Price, result.Images, result.Attributes, result.CreatedAt, result.UpdatedAt, result.Stock, result.ReservedStock, result.LowStockThreshold, result.AllowPreOrder)}, nil
}

func (s *service) ListVariantsByProductId(ctx context.Context, input *dto.ListVariantsByProductIdInput) (*dto.ListVariantsResponse, error) {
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

	type variantsResult struct {
		variants []*dto.ListVariantsByProductIdResult
		err      error
	}
	type countResult struct {
		count int64
		err   error
	}

	variantsChan := make(chan variantsResult, 1)
	countChan := make(chan countResult, 1)

	go func() {
		variants, err := s.variantRepository.ListVariantsByProductId(ctx, &dto.ListVariantsByProductIdParams{
			ProductId: input.ProductId,
			OrderBy:   input.OrderBy,
			Order:     order,
			Offset:    offset,
			Limit:     limit,
		})
		variantsChan <- variantsResult{variants: variants, err: err}
	}()

	go func() {
		count, err := s.variantRepository.CountVariantsByProductId(ctx, &dto.CountVariantsByProductIdParams{ProductId: input.ProductId})
		countChan <- countResult{count: count, err: err}
	}()

	vResult := <-variantsChan
	cResult := <-countChan

	if vResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(vResult.err, "Lỗi khi lấy danh sách biến thể")
	}
	if cResult.err != nil {
		return nil, s.grpc.MapDBToGRPC(cResult.err, "Lỗi khi đếm biến thể")
	}

	variants := make([]*dto.Variant, len(vResult.variants))
	for i, v := range vResult.variants {
		variants[i] = toVariant(v.VariantId, v.ProductId, v.Sku, v.Name, v.Price, v.Images, v.Attributes, v.CreatedAt, v.UpdatedAt, v.Stock, v.ReservedStock, v.LowStockThreshold, v.AllowPreOrder)
	}

	totalPages := (cResult.count + limit - 1) / limit

	return &dto.ListVariantsResponse{
		Variants: variants,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cResult.count,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) UpdateVariant(ctx context.Context, input *dto.UpdateVariantInput) (*dto.UpdateVariantResponse, error) {
	_, err := s.variantRepository.GetVariantById(ctx, &dto.GetVariantByIdParams{VariantId: input.VariantId})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return nil, s.grpc.NotFound("Biến thể không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy biến thể để cập nhật")
	}

	updateParams := &dto.UpdateVariantParams{
		VariantId:         input.VariantId,
		Sku:               input.Sku,
		Name:              input.Name,
		Price:             input.Price,
		Images:            input.Images,
		Attributes:        input.Attributes,
		LowStockThreshold: input.LowStockThreshold,
		AllowPreOrder:     input.AllowPreOrder,
	}

	if input.Sku != nil {
		sku := utils.NormalizeSku(*input.Sku)
		skuExists, err := s.variantRepository.CheckSkuExistsExcludeId(ctx, &dto.CheckSkuExistsExcludeIdParams{
			Sku:              sku,
			ExcludeVariantId: input.VariantId,
		})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra Sku tồn tại")
		}
		if skuExists {
			return nil, s.grpc.AlreadyExists("Sku đã tồn tại")
		}
		updateParams.Sku = &sku
	}

	result, err := s.variantRepository.UpdateVariant(ctx, updateParams)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi cập nhật biến thể")
	}

	return &dto.UpdateVariantResponse{Variant: toVariant(result.VariantId, result.ProductId, result.Sku, result.Name, result.Price, result.Images, result.Attributes, result.CreatedAt, result.UpdatedAt, result.Stock, result.ReservedStock, result.LowStockThreshold, result.AllowPreOrder)}, nil
}

func (s *service) DeleteVariant(ctx context.Context, input *dto.DeleteVariantInput) error {
	_, err := s.variantRepository.GetVariantById(ctx, &dto.GetVariantByIdParams{VariantId: input.VariantId})
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return s.grpc.NotFound("Biến thể không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy biến thể để xóa")
	}

	if err := s.variantRepository.DeleteVariant(ctx, &dto.DeleteVariantParams{VariantId: input.VariantId}); err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi xóa biến thể")
	}

	return nil
}

func (s *service) GetVariantsByIds(ctx context.Context, input *dto.GetVariantsByIdsInput) (*dto.GetVariantsByIdsResponse, error) {
	results, err := s.variantRepository.GetVariantsByIds(ctx, &dto.GetVariantsByIdsParams{VariantIds: input.VariantIds})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi lấy danh sách biến thể")
	}

	variants := make([]*dto.Variant, len(results))
	for i, v := range results {
		variants[i] = toVariant(v.VariantId, v.ProductId, v.Sku, v.Name, v.Price, v.Images, v.Attributes, v.CreatedAt, v.UpdatedAt, v.Stock, v.ReservedStock, v.LowStockThreshold, v.AllowPreOrder)
	}

	return &dto.GetVariantsByIdsResponse{Variants: variants}, nil
}

func toVariant(
	variantId, productId uuid.UUID,
	sku, name string,
	price int64,
	images []string,
	attributes map[string]string,
	createdAt, updatedAt time.Time,
	stock, reservedStock, lowStockThreshold int64,
	allowPreOrder bool,
) *dto.Variant {
	return &dto.Variant{
		VariantId:         variantId,
		ProductId:         productId,
		Sku:               sku,
		Name:              name,
		Price:             price,
		Images:            images,
		Attributes:        attributes,
		CreatedAt:         createdAt,
		UpdatedAt:         updatedAt,
		Stock:             stock,
		ReservedStock:     reservedStock,
		LowStockThreshold: lowStockThreshold,
		AllowPreOrder:     allowPreOrder,
		IsLowStock:        (stock - reservedStock) <= lowStockThreshold,
	}
}
