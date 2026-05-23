package v1

import (
	"github.com/Baocq711/be-dacn/api-gateway/internal/domains/user/v1/enum"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
)

func GenderStringToEnum(s string) enum.Gender {
	g, _ := enum.GenderString(s)
	return g
}

func GenderEnumToString(g enum.Gender) string {
	return g.String()
}

func EnumToProtoGender(g enum.Gender) authv1.Gender {
	return authv1.Gender(g)
}

func ProtoToEnumGender(g authv1.Gender) enum.Gender {
	return enum.Gender(g)
}
