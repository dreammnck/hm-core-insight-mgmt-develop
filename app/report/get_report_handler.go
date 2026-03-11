package report

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/report/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GetReportRequest struct {
	InsightResearchId uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
}

type GetReportResponse struct {
	InsightReport access.InsightReport `json:"insightReport"`
}

func (h *handler) GetReportByResearchId(c *gin.Context) {
	ctx := c.Request.Context()

	var req GetReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetReportResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	insightReport, err := h.reportStorage.GetByInsightResearchId(ctx, req.InsightResearchId)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetReportResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchId.String(),
			Err:     err,
		})
		return
	}

	if insightReport == nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetReportResponse]{
			HTTPStatus: http.StatusNotFound,
			Code:       app.CodeNotFound,
			Message:    app.MessageNotFound,

			TraceID: req.InsightResearchId.String(),
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[GetReportResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &GetReportResponse{
			InsightReport: *insightReport,
		},

		TraceID: req.InsightResearchId.String(),
	})
}
