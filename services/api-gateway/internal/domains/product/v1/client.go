package v1

import (
	"context"
	"strconv"
	"strings"
	"time"

	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Client interface {
	ListProducts(ctx context.Context, input *ListProductsInput) (*ListProductsResult, error)
	CreateProduct(ctx context.Context, input *CreateProductInput) (*CreateProductResult, error)
	GetProductById(ctx context.Context, input *GetProductByIdInput) (*GetProductByIdResult, error)
	GetProductBySlug(ctx context.Context, input *GetProductBySlugInput) (*GetProductBySlugResult, error)
	UpdateProduct(ctx context.Context, input *UpdateProductInput) (*UpdateProductResult, error)
	DeleteProduct(ctx context.Context, input *DeleteProductInput) error
	VirtualTryOn(ctx context.Context, input *VirtualTryOnInput) (*VirtualTryOnResult, error)
	SearchProducts(ctx context.Context, input *SearchProductsInput) (*SearchProductsResult, error)
	AutocompleteProducts(ctx context.Context, input *AutocompleteProductsInput) (*AutocompleteProductsResult, error)
}

type ClientDeps struct {
	Cc       grpc.ClientConnInterface
	Mapper   ClientMapper
	Timeout  ClientTimeoutConfig
	TimeWait ClientTimeWaitConfig
	Logger   *logger.Logger
}

type client struct {
	public     productv1.ProductServiceClient
	management productv1.ProductManagementServiceClient
	mapper     ClientMapper
	timeout    ClientTimeoutConfig
	timeWait   ClientTimeWaitConfig
	logger     *logger.Logger
}

func NewClient(deps ClientDeps) Client {
	return &client{
		public:     productv1.NewProductServiceClient(deps.Cc),
		management: productv1.NewProductManagementServiceClient(deps.Cc),
		mapper:     deps.Mapper,
		timeout:    deps.Timeout,
		timeWait:   deps.TimeWait,
		logger:     deps.Logger,
	}
}

func (c *client) ListProducts(ctx context.Context, input *ListProductsInput) (*ListProductsResult, error) {
	var resp *productv1.GetAllProductResponse

	err := c.grpcCall(ctx, c.timeout.ListProducts, c.timeWait.ListProducts, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.ListProducts(grpcCtx, c.mapper.ToListProductsRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToListProductsResult(resp), nil
}

func (c *client) CreateProduct(ctx context.Context, input *CreateProductInput) (*CreateProductResult, error) {
	var resp *productv1.CreateProductResponse

	err := c.grpcCall(ctx, c.timeout.CreateProduct, c.timeWait.CreateProduct, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.CreateProduct(grpcCtx, c.mapper.ToCreateProductRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Product == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: product trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToCreateProductResult(resp), nil
}

func (c *client) GetProductById(ctx context.Context, input *GetProductByIdInput) (*GetProductByIdResult, error) {
	var resp *productv1.GetProductByIdResponse

	err := c.grpcCall(ctx, c.timeout.GetProductById, c.timeWait.GetProductById, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetProductById(grpcCtx, c.mapper.ToGetProductByIdRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Product == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: product trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetProductByIdResult(resp), nil
}

func (c *client) GetProductBySlug(ctx context.Context, input *GetProductBySlugInput) (*GetProductBySlugResult, error) {
	var resp *productv1.GetProductBySlugResponse

	err := c.grpcCall(ctx, c.timeout.GetProductBySlug, c.timeWait.GetProductBySlug, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.GetProductBySlug(grpcCtx, c.mapper.ToGetProductBySlugRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Product == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: product trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToGetProductBySlugResult(resp), nil
}

func (c *client) UpdateProduct(ctx context.Context, input *UpdateProductInput) (*UpdateProductResult, error) {
	var resp *productv1.UpdateProductResponse

	err := c.grpcCall(ctx, c.timeout.UpdateProduct, c.timeWait.UpdateProduct, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.management.UpdateProduct(grpcCtx, c.mapper.ToUpdateProductRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil || resp.Product == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: product trong response từ gRPC là nil").AsError()
	}

	return c.mapper.ToUpdateProductResult(resp), nil
}

func (c *client) DeleteProduct(ctx context.Context, input *DeleteProductInput) error {
	return c.grpcCall(ctx, c.timeout.DeleteProduct, c.timeWait.DeleteProduct, func(grpcCtx context.Context) error {
		_, err := c.management.DeleteProduct(grpcCtx, c.mapper.ToDeleteProductRequest(input))
		return err
	})
}

func (c *client) VirtualTryOn(ctx context.Context, input *VirtualTryOnInput) (*VirtualTryOnResult, error) {
	var resp *productv1.VirtualTryOnResponse

	err := c.grpcCall(ctx, c.timeout.VirtualTryOn, c.timeWait.VirtualTryOn, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.VirtualTryOn(grpcCtx, c.mapper.ToVirtualTryOnRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToVirtualTryOnResult(resp), nil
}

func (c *client) SearchProducts(ctx context.Context, input *SearchProductsInput) (*SearchProductsResult, error) {
	var resp *productv1.SearchProductsResponse

	err := c.grpcCall(ctx, c.timeout.SearchProducts, c.timeWait.SearchProducts, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.SearchProducts(grpcCtx, c.mapper.ToSearchProductsRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToSearchProductsResult(resp), nil
}

func (c *client) AutocompleteProducts(ctx context.Context, input *AutocompleteProductsInput) (*AutocompleteProductsResult, error) {
	var resp *productv1.AutocompleteProductsResponse

	err := c.grpcCall(ctx, c.timeout.AutocompleteProducts, c.timeWait.AutocompleteProducts, func(grpcCtx context.Context) error {
		var err error
		resp, err = c.public.AutocompleteProducts(grpcCtx, c.mapper.ToAutocompleteProductsRequest(input))
		return err
	})

	if err != nil {
		return nil, err
	}

	if resp == nil {
		return nil, http.New().InternalServerError().WithLoggerMessage("Lỗi không xác định: response từ gRPC là nil").AsError()
	}

	return c.mapper.ToAutocompleteProductsResult(resp), nil
}

func (c *client) grpcCall(ctx context.Context, timeout, timeWait time.Duration, call func(context.Context) error) error {
	grpcCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	maxRetries := 3
	var err error

	for i := range maxRetries {
		err = call(grpcCtx)
		if err == nil {
			return nil
		}

		st, _ := status.FromError(err)
		if st.Code() != codes.Unavailable && st.Code() != codes.DeadlineExceeded {
			break
		}

		if c.logger != nil {
			c.logger.Info(strings.Join([]string{"Lần gọi product-service thứ ", strconv.Itoa(i + 1), " thất bại, đang thử lại..."}, ""))
		}

		time.Sleep(timeWait)
	}

	code, msg, errDetail := converter.GRPCErrorToHTTP(err)
	httpErr := http.New().WithStatusCode(code).WithMessage(msg).WithErrorDetail(http.ErrorDetail{Field: errDetail})
	if code >= 500 {
		httpErr = httpErr.AsError()
	}

	return httpErr
}
