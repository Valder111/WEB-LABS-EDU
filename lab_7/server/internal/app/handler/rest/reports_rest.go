package rest

import (
	"net/http"

	"invent-web-app/internal/api/response"

	"github.com/gin-gonic/gin"
)

// ReportEquipmentStatus — отчёт: количество оборудования по статусам.
// @Summary Отчёт: количество оборудования по статусам
// @Tags Reports
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /api/reports/equipment-status [get]
func (h *REST) ReportEquipmentStatus(c *gin.Context) {
	data, meta, err := h.svc.ReportEquipmentStatus(c.Request.Context(), caller(c))
	if writeAppError(c, err) {
		return
	}
	setCacheHeader(c, meta)
	response.OK(c, data, meta)
}

// ReportLaborantLoad — отчёт: нагрузка лаборантов.
// @Summary Отчёт: нагрузка лаборантов (завершённые заявки)
// @Tags Reports
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /api/reports/laborant-load [get]
func (h *REST) ReportLaborantLoad(c *gin.Context) {
	data, err := h.svc.ReportLaborantLoad(c.Request.Context(), caller(c))
	if writeAppError(c, err) {
		return
	}
	response.OK(c, data, nil)
}

// ReportEquipmentStatusPDF — PDF: оборудование по статусам (admin / inventory_manager).
// @Summary PDF-отчёт: оборудование по статусам
// @Tags Reports
// @Security BearerAuth
// @Produce application/pdf
// @Success 200 {file} file
// @Failure 403 {object} response.Error
// @Router /api/reports/equipment-status.pdf [get]
func (h *REST) ReportEquipmentStatusPDF(c *gin.Context) {
	b, err := h.svc.ReportEquipmentStatusPDF(c.Request.Context(), caller(c))
	if writeAppError(c, err) {
		return
	}
	c.Header("Content-Disposition", `attachment; filename="equipment-status.pdf"`)
	c.Data(http.StatusOK, "application/pdf", b)
}

// ReportLaborantLoadPDF — PDF: нагрузка лаборантов (admin / inventory_manager).
// @Summary PDF-отчёт: нагрузка лаборантов
// @Tags Reports
// @Security BearerAuth
// @Produce application/pdf
// @Success 200 {file} file
// @Failure 403 {object} response.Error
// @Router /api/reports/laborant-load.pdf [get]
func (h *REST) ReportLaborantLoadPDF(c *gin.Context) {
	b, err := h.svc.ReportLaborantLoadPDF(c.Request.Context(), caller(c))
	if writeAppError(c, err) {
		return
	}
	c.Header("Content-Disposition", `attachment; filename="laborant-load.pdf"`)
	c.Data(http.StatusOK, "application/pdf", b)
}
