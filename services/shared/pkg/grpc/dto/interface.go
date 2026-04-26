package dto

type RequestDto[T any] interface {
	ToParams() *T
}

type ResponseDto[T any] interface {
	ToProto() *T
}
