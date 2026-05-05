package v2

type CalculateShippingFeeResponse struct {
	Total                 int64 `json:"total"`
	ServiceFee            int64 `json:"serviceFee"`
	InsuranceFee          int64 `json:"insuranceFee"`
	PickStationFee        int64 `json:"pickStationFee"`
	CouponValue           int64 `json:"couponValue"`
	R2sFee                int64 `json:"r2sFee"`
	DocumentReturn        int64 `json:"documentReturn"`
	DoubleCheck           int64 `json:"doubleCheck"`
	CodFee                int64 `json:"codFee"`
	PickRemoteAreasFee    int64 `json:"pickRemoteAreasFee"`
	DeliverRemoteAreasFee int64 `json:"deliverRemoteAreasFee"`
	CodFailedFee0L        int64 `json:"codFailedFee0L"`
}
