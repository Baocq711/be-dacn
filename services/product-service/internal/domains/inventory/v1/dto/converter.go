package dto

import (
	inventoryEnum "github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/enum"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

func StockMovementTypeToProto(t inventoryEnum.StockMovementType) productv1.StockMovementType {
	switch t {
	case inventoryEnum.StockMovementType_RESTOCK:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RESTOCK
	case inventoryEnum.StockMovementType_RESERVE:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RESERVE
	case inventoryEnum.StockMovementType_RELEASE:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RELEASE
	case inventoryEnum.StockMovementType_DEDUCT:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_DEDUCT
	case inventoryEnum.StockMovementType_ADJUSTMENT:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_ADJUSTMENT
	case inventoryEnum.StockMovementType_RETURN:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RETURN
	default:
		return productv1.StockMovementType_STOCK_MOVEMENT_TYPE_UNSPECIFIED
	}
}

func ProtoToStockMovementType(t productv1.StockMovementType) inventoryEnum.StockMovementType {
	switch t {
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RESTOCK:
		return inventoryEnum.StockMovementType_RESTOCK
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RESERVE:
		return inventoryEnum.StockMovementType_RESERVE
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RELEASE:
		return inventoryEnum.StockMovementType_RELEASE
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_DEDUCT:
		return inventoryEnum.StockMovementType_DEDUCT
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_ADJUSTMENT:
		return inventoryEnum.StockMovementType_ADJUSTMENT
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RETURN:
		return inventoryEnum.StockMovementType_RETURN
	default:
		return inventoryEnum.StockMovementType_UNSPECIFIED
	}
}

func StockMovementTypeFromDB(t inventoryEnum.StockMovementType) inventoryEnum.StockMovementType {
	return t
}

func StockMovementTypeToDB(t inventoryEnum.StockMovementType) inventoryEnum.StockMovementType {
	return t
}
