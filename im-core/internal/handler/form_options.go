package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/config"
)

var validFormOptionCategories = map[string]bool{
	"services":     true,
	"teams":        true,
	"severities":   true,
	"customers":    true,
	"environments": true,
	"regions":      true,
	"sources":      true,
	"causes":       true,
	"solutions":    true,
	"components":   true,
	"stakeholders": true,
}

func getFormOptions(c *gin.Context) {
	fo := config.GetFormOptions()
	if fo == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "form options config not loaded"})
		return
	}
	c.JSON(http.StatusOK, fo)
}

func getFormOptionCategory(c *gin.Context) {
	fo := config.GetFormOptions()
	if fo == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "form options config not loaded"})
		return
	}

	category := c.Param("category")

	if !validFormOptionCategories[category] {
		c.JSON(http.StatusNotFound, gin.H{"error": "unknown form option category: " + category})
		return
	}

	var values []config.FormOptionEntry

	switch category {
	case "services":
		values = fo.Services.Values
	case "teams":
		values = fo.Teams.Values
	case "severities":
		values = fo.Severities.Values
	case "customers":
		values = fo.Customers.Values
	case "environments":
		values = fo.Environments.Values
	case "regions":
		values = fo.Regions.Values
	case "sources":
		values = fo.Sources.Values
	case "causes":
		values = fo.Causes.Values
	case "solutions":
		values = fo.Solutions.Values
	case "components":
		values = fo.Components.Values
	case "stakeholders":
		values = fo.Stakeholders.Values
	}

	c.JSON(http.StatusOK, gin.H{
		category: values,
	})
}
