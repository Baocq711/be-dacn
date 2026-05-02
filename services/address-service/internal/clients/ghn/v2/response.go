package v2

type CalculateShippingFeeResponse struct {
	Total                 int64
	ServiceFee            int64
	InsuranceFee          int64
	PickStationFee        int64
	CouponValue           int64
	R2sFee                int64
	DocumentReturn        int64
	DoubleCheck           int64
	CodFee                int64
	PickRemoteAreasFee    int64
	DeliverRemoteAreasFee int64
	CodFailedFee0L        int64
}
