package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		managementGroup := v1Group.Group("/management")
		managementGroup.Use(authMw, authorizationMw)
		{
			permissionsGroup := managementGroup.Group("/permissions")
			{
				permissionsGroup.GET("", h.ListPermissions)
				permissionsGroup.POST("", h.CreatePermission)
				permissionsGroup.GET("/id/:permissionId", h.GetPermissionById)
				permissionsGroup.PATCH("/id/:permissionId", h.UpdatePermission)
				permissionsGroup.DELETE("/id/:permissionId", h.SoftDeletePermission)
				permissionsGroup.PATCH("/id/:permissionId/restore", h.RestorePermission)
			}
		}
	}
}
