package dto

type RequestDto[T any] interface {
	ToProto() T
}

type ResponseDto[T any] interface {
	ToResult() T
}
