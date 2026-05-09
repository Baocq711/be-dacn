package v1

import (
	"context"
	"fmt"

	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type Client interface {
	CheckStock(context.Context, *CheckStockRequest) (*CheckStockResponse, error)
	ReserveStock(context.Context, *ReserveStockRequest) error
	ReleaseStock(context.Context, *ReleaseStockRequest) error
	DeductStock(context.Context, *DeductStockRequest) error
	ReturnStock(context.Context, *ReturnStockRequest) error
}

type client struct {
	inventory         productv1.InventoryServiceClient
	internalInventory productv1.InventoryInternalServiceClient
}

func NewClient(conn *grpc.ClientConn) Client {
	return &client{
		inventory:         productv1.NewInventoryServiceClient(conn),
		internalInventory: productv1.NewInventoryInternalServiceClient(conn),
	}
}

func (c *client) CheckStock(ctx context.Context, request *CheckStockRequest) (*CheckStockResponse, error) {
	items := make([]*productv1.CheckStockItem, 0, len(request.Items))
	for _, item := range request.Items {
		if item == nil || item.VariantId == uuid.Nil || item.Quantity <= 0 {
			return nil, ErrInvalidStockRequest
		}
		items = append(items, &productv1.CheckStockItem{
			VariantId: item.VariantId.String(),
			Quantity:  item.Quantity,
		})
	}

	response, err := c.inventory.CheckStock(ctx, &productv1.CheckStockRequest{Items: items})
	if err != nil {
		return nil, ErrCheckStockFailed
	}

	results := make([]*CheckStockResultItem, 0, len(response.GetItems()))
	for _, item := range response.GetItems() {
		if item == nil {
			return nil, ErrCheckStockFailed
		}

		variantId, err := uuid.Parse(item.GetVariantId())
		if err != nil {
			return nil, ErrCheckStockFailed
		}

		results = append(results, &CheckStockResultItem{
			VariantId:     variantId,
			Available:     item.GetAvailable(),
			Stock:         item.GetStock(),
			ReservedStock: item.GetReservedStock(),
			AllowPreOrder: item.GetAllowPreOrder(),
		})
	}

	return &CheckStockResponse{
		AllAvailable: response.GetAllAvailable(),
		Items:        results,
	}, nil
}

func (c *client) ReserveStock(ctx context.Context, request *ReserveStockRequest) error {
	items := make([]*productv1.StockMutationItem, 0, len(request.Items))
	for _, item := range request.Items {
		if item == nil || item.VariantId == uuid.Nil || item.Quantity <= 0 || request.OrderId == uuid.Nil {
			return ErrInvalidStockRequest
		}
		items = append(items, &productv1.StockMutationItem{
			VariantId: item.VariantId.String(),
			Quantity:  item.Quantity,
		})
	}

	_, err := c.internalInventory.ReserveStock(ctx, &productv1.ReserveStockRequest{
		OrderId: request.OrderId.String(),
		Items:   items,
	})
	if err != nil {
		fmt.Printf("%+v\n", err)
		return ErrReserveStockFailed
	}
	return nil
}

func (c *client) ReleaseStock(ctx context.Context, request *ReleaseStockRequest) error {
	items := make([]*productv1.StockMutationItem, 0, len(request.Items))
	for _, item := range request.Items {
		if item == nil || item.VariantId == uuid.Nil || item.Quantity <= 0 || request.OrderId == uuid.Nil {
			return ErrInvalidStockRequest
		}
		items = append(items, &productv1.StockMutationItem{
			VariantId: item.VariantId.String(),
			Quantity:  item.Quantity,
		})
	}

	_, err := c.internalInventory.ReleaseStock(ctx, &productv1.ReleaseStockRequest{
		OrderId: request.OrderId.String(),
		Items:   items,
	})
	if err != nil {
		return ErrReleaseStockFailed
	}
	return nil
}

func (c *client) DeductStock(ctx context.Context, request *DeductStockRequest) error {
	items := make([]*productv1.StockMutationItem, 0, len(request.Items))
	for _, item := range request.Items {
		if item == nil || item.VariantId == uuid.Nil || item.Quantity <= 0 || request.OrderId == uuid.Nil {
			return ErrInvalidStockRequest
		}
		items = append(items, &productv1.StockMutationItem{
			VariantId: item.VariantId.String(),
			Quantity:  item.Quantity,
		})
	}

	_, err := c.internalInventory.DeductStock(ctx, &productv1.DeductStockRequest{
		OrderId: request.OrderId.String(),
		Items:   items,
	})
	if err != nil {
		return ErrDeductStockFailed
	}
	return nil
}

func (c *client) ReturnStock(ctx context.Context, request *ReturnStockRequest) error {
	items := make([]*productv1.StockMutationItem, 0, len(request.Items))
	for _, item := range request.Items {
		if item == nil || item.VariantId == uuid.Nil || item.Quantity <= 0 || request.OrderId == uuid.Nil {
			return ErrInvalidStockRequest
		}
		items = append(items, &productv1.StockMutationItem{
			VariantId: item.VariantId.String(),
			Quantity:  item.Quantity,
		})
	}

	_, err := c.internalInventory.ReturnStock(ctx, &productv1.ReturnStockRequest{
		OrderId: request.OrderId.String(),
		Items:   items,
		Note:    request.Note,
	})
	if err != nil {
		return ErrReturnStockFailed
	}
	return nil
}
