package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		locationsGroup := v1Group.Group("/locations")
		{
			locationsGroup.GET("/provinces", h.GetAllProvinces)
			locationsGroup.GET("/provinces/:provinceCode/districts", h.GetDistrictsByProvinceCode)
			locationsGroup.GET("/districts/:districtCode/wards", h.GetWardsByDistrictCode)
			locationsGroup.GET("/providers/:shippingProviderCode/:level/:internalCode", h.GetProviderLocationCode)
		}

		addressGroup := v1Group.Group("/addresses")
		addressGroup.Use(authMw)
		{
			addressGroup.GET("", h.GetAddresses)
			addressGroup.POST("", h.CreateAddress)
			addressGroup.GET("/:addressId", h.GetAddressById)
			addressGroup.PATCH("/:addressId", h.UpdateAddress)
			addressGroup.DELETE("/:addressId", h.DeleteAddress)
		}

		shippingGroup := v1Group.Group("/shipment")
		shippingGroup.Use(authMw)
		{
			shippingGroup.GET("/fee", h.CalculateShippingFee)
		}
	}
}
