package handler

import (
	"net/http"
	"no10-clean-architect/internal/usecase"

	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	uc usecase.ReportUsecase
}

func NewReportHandler(uc usecase.ReportUsecase) *ReportHandler {
	return &ReportHandler{uc: uc}
}

func (h *ReportHandler) GetNegativeBalanceReport(c *gin.Context) {
	result := h.uc.GenerateNegativeBalanceReport()
	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
