package dto

import (
	inventoryEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/enum"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

func StockMovementTypeToProto(t inventoryEnumV1.StockMovementType) productv1.StockMovementType {
	switch t {
	case inventoryEnumV1.StockMovementType_RESTOCK:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RESTOCK
	case inventoryEnumV1.StockMovementType_RESERVE:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RESERVE
	case inventoryEnumV1.StockMovementType_RELEASE:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RELEASE
	case inventoryEnumV1.StockMovementType_DEDUCT:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_DEDUCT
	case inventoryEnumV1.StockMovementType_ADJUSTMENT:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_ADJUSTMENT
	case inventoryEnumV1.StockMovementType_RETURN:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RETURN
	default:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_UNSPECIFIED
	}
}

func ProtoToStockMovementType(t productv1.StockMovementType) inventoryEnumV1.StockMovementType {
	switch t {
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RESTOCK:
		return inventoryEnumV1.StockMovementType_RESTOCK
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RESERVE:
		return inventoryEnumV1.StockMovementType_RESERVE
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RELEASE:
		return inventoryEnumV1.StockMovementType_RELEASE
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_DEDUCT:
		return inventoryEnumV1.StockMovementType_DEDUCT
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_ADJUSTMENT:
		return inventoryEnumV1.StockMovementType_ADJUSTMENT
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RETURN:
		return inventoryEnumV1.StockMovementType_RETURN
	default:
		return inventoryEnumV1.StockMovementType_UNSPECIFIED
	}
}

func StockMovementTypeFromDB(t inventoryEnumV1.StockMovementType) inventoryEnumV1.StockMovementType {
	return t
}

func StockMovementTypeToDB(t inventoryEnumV1.StockMovementType) inventoryEnumV1.StockMovementType {
	return t
}
