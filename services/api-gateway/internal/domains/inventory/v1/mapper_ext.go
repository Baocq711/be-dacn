package v1

import productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"

func StockMovementTypeProtoToString(value productv1.StockMovementType) string {
	switch value {
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RESTOCK:
		return "restock"
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RESERVE:
		return "reserve"
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RELEASE:
		return "release"
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_DEDUCT:
		return "deduct"
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_ADJUSTMENT:
		return "adjustment"
	case productv1.StockMovementType_STOCK_MOVEMENT_TYPE_RETURN:
		return "return"
	default:
		return "unspecified"
	}
}
