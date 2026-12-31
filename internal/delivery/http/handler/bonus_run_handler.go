package handler

import (
	"net/http"
	"strconv"

	"github.com/ahyan-1986/ag-ecommerce-backend/internal/delivery/http/middleware"
	"github.com/ahyan-1986/ag-ecommerce-backend/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BonusRunHandler struct {
	bonusRunSvc domain.BonusRunService
	userRepo    domain.UserRepository
}

func NewBonusRunHandler(bonusRunSvc domain.BonusRunService, userRepo domain.UserRepository) *BonusRunHandler {
	return &BonusRunHandler{bonusRunSvc: bonusRunSvc, userRepo: userRepo}
}

func (h *BonusRunHandler) adminEmail(c *gin.Context) string {
	adminID, ok := middleware.GetUserID(c)
	if !ok {
		return "admin"
	}
	if u, err := h.userRepo.FindByID(adminID); err == nil && u != nil {
		return u.Email
	}
	return "admin"
}

func (h *BonusRunHandler) CalculateDailyBonus(c *gin.Context) {
	var req domain.CalculateBonusRunRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.bonusRunSvc.CalculateDailyBonus(req, h.adminEmail(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *BonusRunHandler) ConfirmDailyBonus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bonus run ID"})
		return
	}
	res, err := h.bonusRunSvc.ConfirmDailyBonus(id, h.adminEmail(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *BonusRunHandler) ListBonusRuns(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	runs, total, err := h.bonusRunSvc.ListBonusRuns(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": runs, "total": total, "page": page, "pageSize": pageSize})
}

func (h *BonusRunHandler) GetBonusRunDetail(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bonus run ID"})
		return
	}
	res, err := h.bonusRunSvc.GetBonusRunDetail(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *BonusRunHandler) ListMyBonusStatements(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	items, total, err := h.bonusRunSvc.ListMyBonusStatements(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "pageSize": pageSize})
}

func (h *BonusRunHandler) GetMyBonusStatementDetail(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid statement ID"})
		return
	}
	res, err := h.bonusRunSvc.GetBonusStatementDetail(id, userID, false)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *BonusRunHandler) GetAdminBonusStatementDetail(c *gin.Context) {
	adminID, _ := middleware.GetUserID(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid statement ID"})
		return
	}
	res, err := h.bonusRunSvc.GetBonusStatementDetail(id, adminID, true)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
