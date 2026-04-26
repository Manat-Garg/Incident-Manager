package handler

import (
	"github.com/sprinklr/im-core/config"

	"github.com/gin-gonic/gin"
)

func getWorkflow(c *gin.Context) {
	wf := config.GetWorkflow()
	c.JSON(200, wf)
}
