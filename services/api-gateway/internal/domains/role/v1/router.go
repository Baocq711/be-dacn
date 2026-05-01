package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		managementGroup := v1Group.Group("/management")
		managementGroup.Use(authMw, authorizationMw)
		{
			rolesGroup := managementGroup.Group("/roles")
			{
				rolesGroup.GET("", h.ListRoles)
				rolesGroup.POST("", h.CreateRole)
				rolesGroup.GET("/id/:roleId", h.GetRoleById)
				rolesGroup.PATCH("/id/:roleId", h.UpdateRole)
				rolesGroup.DELETE("/id/:roleId", h.SoftDeleteRole)
				rolesGroup.PATCH("/id/:roleId/restore", h.RestoreRole)
				rolesGroup.PUT("/id/:roleId/permissions", h.ReplaceRolePermissions)
				rolesGroup.GET("/id/:roleId/users", h.ListUsersByRole)
			}

			usersGroup := managementGroup.Group("/users")
			{
				usersGroup.PATCH("/id/:userId/role", h.AssignUserRole)
			}
		}
	}
}
