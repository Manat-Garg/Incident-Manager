package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/internal/authz"
)

func Me(c *gin.Context) {

	groups := c.GetStringSlice("user_groups")

	permissions := authz.GetPermissions(groups)

	c.JSON(200, gin.H{
		"user": gin.H{
			"id":    c.GetString("user_oid"),
			"email": c.GetString("user_email"),
		},
		"permissions": permissions,
	})
}
