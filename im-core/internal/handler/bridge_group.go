package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sprinklr/im-core/internal/audit"
	"github.com/sprinklr/im-core/internal/service"
	"gorm.io/gorm"
)

type BridgeGroupHandler struct {
	db      *gorm.DB
	service *service.BridgeGroupService
}

func NewBridgeGroupHandler(db *gorm.DB, svc *service.BridgeGroupService) *BridgeGroupHandler {
	return &BridgeGroupHandler{
		db:      db,
		service: svc,
	}
}

type createGroupRequest struct {
	Name string `json:"name" binding:"required"`
}

type updateGroupRequest struct {
	Name string `json:"name" binding:"required"`
}

type addMembersRequest struct {
	Members []struct {
		UserID      string `json:"userId" binding:"required"`
		DisplayName string `json:"displayName" binding:"required"`
		Email       string `json:"email" binding:"required"`
	} `json:"members" binding:"required"`
}

func (h *BridgeGroupHandler) List(c *gin.Context) {
	groups, err := h.service.List(c.Request.Context())
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "bridge group handler: list failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch bridge groups"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"groups": groups})
}

func (h *BridgeGroupHandler) Create(c *gin.Context) {
	var req createGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	actorOID := c.GetString("user_oid")
	actorEmail := c.GetString("user_email")

	group, err := h.service.Create(c.Request.Context(), req.Name, actorOID)
	if err != nil {
		if errors.Is(err, service.ErrGroupNameRequired) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "group name is required"})
			return
		}
		if errors.Is(err, service.ErrGroupNameTooLong) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "group name must be 1-100 characters"})
			return
		}
		if errors.Is(err, service.ErrGroupNameDuplicate) {
			c.JSON(http.StatusConflict, gin.H{"error": "a group with this name already exists"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "bridge group handler: create failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create bridge group"})
		return
	}

	audit.Log(h.db, actorOID, actorEmail, "BRIDGE_GROUP_CREATED", "bridge_group", group.ID.String())

	c.JSON(http.StatusCreated, group)
}

func (h *BridgeGroupHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group ID format"})
		return
	}

	group, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrGroupNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bridge group not found"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "bridge group handler: get failed", "group_id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch bridge group"})
		return
	}

	c.JSON(http.StatusOK, group)
}

func (h *BridgeGroupHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group ID format"})
		return
	}

	var req updateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	actorOID := c.GetString("user_oid")
	actorEmail := c.GetString("user_email")

	group, err := h.service.Update(c.Request.Context(), id, req.Name)
	if err != nil {
		if errors.Is(err, service.ErrGroupNameRequired) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "group name is required"})
			return
		}
		if errors.Is(err, service.ErrGroupNameTooLong) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "group name must be 1-100 characters"})
			return
		}
		if errors.Is(err, service.ErrGroupNameDuplicate) {
			c.JSON(http.StatusConflict, gin.H{"error": "a group with this name already exists"})
			return
		}
		if errors.Is(err, service.ErrGroupNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bridge group not found"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "bridge group handler: update failed", "group_id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update bridge group"})
		return
	}

	audit.Log(h.db, actorOID, actorEmail, "BRIDGE_GROUP_UPDATED", "bridge_group", group.ID.String())

	c.JSON(http.StatusOK, group)
}

func (h *BridgeGroupHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group ID format"})
		return
	}

	actorOID := c.GetString("user_oid")
	actorEmail := c.GetString("user_email")

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrGroupNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bridge group not found"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "bridge group handler: delete failed", "group_id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete bridge group"})
		return
	}

	audit.Log(h.db, actorOID, actorEmail, "BRIDGE_GROUP_DELETED", "bridge_group", id.String())

	c.JSON(http.StatusOK, gin.H{"message": "bridge group deleted"})
}

func (h *BridgeGroupHandler) AddMembers(c *gin.Context) {
	groupID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group ID format"})
		return
	}

	var req addMembersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(req.Members) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "members must not be empty"})
		return
	}

	actorOID := c.GetString("user_oid")
	actorEmail := c.GetString("user_email")

	entries := make([]service.AddMemberEntry, len(req.Members))
	for i, m := range req.Members {
		entries[i] = service.AddMemberEntry{
			UserID:      m.UserID,
			DisplayName: m.DisplayName,
			Email:       m.Email,
		}
	}

	added, err := h.service.AddMembers(c.Request.Context(), groupID, entries)
	if err != nil {
		if errors.Is(err, service.ErrGroupNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bridge group not found"})
			return
		}
		slog.ErrorContext(c.Request.Context(), "bridge group handler: add members failed",
			"group_id", groupID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add members"})
		return
	}

	audit.Log(h.db, actorOID, actorEmail, "BRIDGE_GROUP_MEMBERS_ADDED", "bridge_group", groupID.String())

	c.JSON(http.StatusCreated, gin.H{"members": added})
}

func (h *BridgeGroupHandler) RemoveMember(c *gin.Context) {
	groupID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid group ID format"})
		return
	}

	memberID, err := uuid.Parse(c.Param("memberId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid member ID format"})
		return
	}

	actorOID := c.GetString("user_oid")
	actorEmail := c.GetString("user_email")

	if err := h.service.RemoveMember(c.Request.Context(), groupID, memberID); err != nil {
		slog.ErrorContext(c.Request.Context(), "bridge group handler: remove member failed",
			"group_id", groupID, "member_id", memberID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove member"})
		return
	}

	audit.Log(h.db, actorOID, actorEmail, "BRIDGE_GROUP_MEMBER_REMOVED", "bridge_group", groupID.String())

	c.JSON(http.StatusOK, gin.H{"message": "member removed"})
}
