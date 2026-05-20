package enum

//go:generate go run github.com/dmarkham/enumer -type=ReturnStatus,ReturnReasonCode,RefundMethod,ReturnItemCondition -sql -trimprefix=ReturnStatus,ReturnReasonCode,RefundMethod,ReturnItemCondition -transform=lower -linecomment -typederrors -output=enum_impl.go

type ReturnStatus int

const (
	ReturnStatusUNSPECIFIED ReturnStatus = iota
	ReturnStatusPENDING_APPROVAL
	ReturnStatusAPPROVED
	ReturnStatusREJECTED
	ReturnStatusRECEIVED
	ReturnStatusREFUNDED
	ReturnStatusCANCELLED
)

type ReturnReasonCode int

const (
	ReturnReasonCodeUNSPECIFIED ReturnReasonCode = iota
	ReturnReasonCodeWRONG_SIZE
	ReturnReasonCodeWRONG_ITEM
	ReturnReasonCodeDEFECTIVE
	ReturnReasonCodeNOT_AS_DESCRIBED
	ReturnReasonCodeDAMAGED_IN_TRANSIT
	ReturnReasonCodeCHANGED_MIND
	ReturnReasonCodeOTHER
)

type RefundMethod int

const (
	RefundMethodUNSPECIFIED RefundMethod = iota
	RefundMethodORIGINAL
	RefundMethodLOYALTY
)

type ReturnItemCondition int

const (
	ReturnItemConditionUNSPECIFIED ReturnItemCondition = iota
	ReturnItemConditionNEW
	ReturnItemConditionUSED
	ReturnItemConditionDAMAGED
)
