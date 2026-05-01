package dto

import (
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/enum"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
)

func EnumToProtoGender(g enum.Gender) authv1.Gender {
	switch g {
	case enum.GenderMALE:
		return authv1.Gender_GENDER_MALE
	case enum.GenderFEMALE:
		return authv1.Gender_GENDER_FEMALE
	case enum.GenderOTHER:
		return authv1.Gender_GENDER_OTHER
	default:
		return authv1.Gender_GENDER_UNSPECIFIED
	}
}

func ProtoToEnumGender(g authv1.Gender) enum.Gender {
	switch g {
	case authv1.Gender_GENDER_MALE:
		return enum.GenderMALE
	case authv1.Gender_GENDER_FEMALE:
		return enum.GenderFEMALE
	case authv1.Gender_GENDER_OTHER:
		return enum.GenderOTHER
	default:
		return enum.GenderUNSPECIFIED
	}
}
