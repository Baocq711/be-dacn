package v1

import (
	"strings"

	"github.com/Baocq711/be-dacn/api-gateway/internal/domains/user/v1/enum"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
)

func normalizeEnum(value string) string {
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(value))
}

func GenderStringToEnum(genderStr string) enum.Gender {
	switch normalizeEnum(genderStr) {
	case "male":
		return enum.GenderMALE
	case "female":
		return enum.GenderFEMALE
	case "other":
		return enum.GenderOTHER
	default:
		return enum.GenderUNSPECIFIED
	}
}

func GenderEnumToString(gender enum.Gender) string {
	if gender < 0 || gender > enum.GenderOTHER {
		return enum.GenderUNSPECIFIED.String()
	}
	return gender.String()
}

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
