package audit

import (
	"time"

	"log/slog"

	"github.com/google/uuid"
	"github.com/sprinklr/im-core/models"
	"gorm.io/gorm"
)

func Log(
	db *gorm.DB,
	actorOID string,
	actorEmail string,
	action string,
	resource string,
	resourceID string,
) {
	// - VALIDATION: Ensure actor attribution is present
	if actorOID == "" {
		slog.Warn("audit log with missing actor OID",
			"action", action,
			"resource", resource,
			"resource_id", resourceID,
		)
		// Don't create audit record without actor attribution
		return
	}

	result := db.Create(&models.AuditLog{
		ID:         uuid.New(),
		ActorOID:   actorOID,
		ActorEmail: actorEmail,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		CreatedAt:  time.Now().UTC(),
	})

	if result.Error != nil {
		slog.Error("audit log write failed",
			"error", result.Error,
			"action", action,
			"resource_id", resourceID,
		)
	}
}
