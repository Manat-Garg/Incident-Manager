package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

func getIncidentSummary(c *gin.Context, db *gorm.DB, trigger func(uuid.UUID)) {
	incidentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident id"})
		return
	}

	if trigger != nil {
		trigger(incidentID)
	}

	var latest models.Summary
	if err := db.Where("incident_id = ?", incidentID).Order("version DESC").First(&latest).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusOK, gin.H{
				"incident_id": incidentID,
				"summary":     nil,
				"status":      "pending",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"incident_id":  incidentID,
		"version":      latest.Version,
		"status":       latest.Status,
		"generated_at": latest.GeneratedAt,
		"summary":      latest.SummaryJSON,
	})
}
