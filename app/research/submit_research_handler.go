package research

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SubmitResearchRequest struct {
	InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
	OrganizationID    uuid.UUID `json:"organizationId" binding:"required,uuid"`
}

type SubmitResearchResponse struct {
	InsightResearchID uuid.UUID `json:"insightResearchId"`
	Status            string    `json:"status"`
}

const (
	stageSubmit = "SUBMIT"
)

func (h *handler) SubmitResearch(c *gin.Context) {
	ctx := c.Request.Context()

	var req SubmitResearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	research, err := h.researchStorage.GetResearch(ctx, req.InsightResearchID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID.String(),
			Err:        err,
		})
		return
	}

	if research.GetOrganizationID() != req.OrganizationID {
		wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeForbidden,
			Message:    app.MessageForbidden,
		})
		return
	}

	newOrder, _ := stageOrder[stageSubmit]
	currentOrder, currentOk := stageOrder[research.Status]
	if currentOk && newOrder <= currentOrder {
		wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			TraceID:    req.InsightResearchID.String(),
		})
		return
	}

	research.Status = stageSubmit
	if err := h.researchStorage.UpdateResearch(ctx, research); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID.String(),
			Err:        err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &SubmitResearchResponse{
			InsightResearchID: req.InsightResearchID,
			Status:            stageSubmit,
		},
		TraceID: req.InsightResearchID.String(),
	})
}
