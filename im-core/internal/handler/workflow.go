package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/config"
)

func getWorkflow(c *gin.Context) {
	// - NIL GUARD: Check workflow is loaded
	wf := config.GetWorkflow()
	if wf == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "workflow config not loaded"})
		return
	}
	c.JSON(200, wf)
}

func getStates(c *gin.Context) {
	// - NIL GUARD: Check workflow is loaded
	wf := config.GetWorkflow()
	if wf == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "workflow config not loaded"})
		return
	}
	c.JSON(200, gin.H{
		"states": wf.States,
	})
}

func getTransitions(c *gin.Context) {
	// - NIL GUARD: Check workflow is loaded
	wf := config.GetWorkflow()
	if wf == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "workflow config not loaded"})
		return
	}
	c.JSON(200, gin.H{
		"transitions": wf.Transitions,
	})
}

func getTimingKeys(c *gin.Context) {
	// - NIL GUARD: Check workflow is loaded
	wf := config.GetWorkflow()
	if wf == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "workflow config not loaded"})
		return
	}
	c.JSON(200, gin.H{
		"timing_keys": wf.TimingLabels,
	})
}
