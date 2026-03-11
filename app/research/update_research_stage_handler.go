package research

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UpdateResearchStageRequest struct {
	InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
	OrganizationID    uuid.UUID `json:"organizationId" binding:"required,uuid"`
	NewStage          string    `json:"newStage" binding:"required"`
}

type UpdateResearchStageResponse struct{}

// prevent saving a previous/earlier stage (update order list as needed)
var stageOrder = map[string]int{
	"DRAFT":                1,
	"SUBMIT":               2,
	"GENERATE_PERSONA":     3,
	"PERSONA_GENERATED":    4,
	"PROCESSING_INTERVIEW": 5,
	"GENERATE_SUGGESTION":  6,
	"INTERVIEW_COMPLETED":  7,
}

func (h *handler) UpdateResearchStage(c *gin.Context) {

	ctx := c.Request.Context()

	var req UpdateResearchStageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[UpdateResearchStageResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	research, err := h.researchStorage.GetResearch(ctx, req.InsightResearchID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[UpdateResearchStageResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID.String(),
			Err:     err,
		})
		return
	}

	if research.GetOrganizationID() != req.OrganizationID {
		wrapper.Respond(c, wrapper.ResponseOption[UpdateResearchStageResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeForbidden,
			Message:    app.MessageForbidden,
		})
		return
	}

	newOrder, newOk := stageOrder[req.NewStage]
	currentOrder, currentOk := stageOrder[research.Status]
	if !newOk {
		wrapper.Respond(c, wrapper.ResponseOption[UpdateResearchStageResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
		})
		return
	}
	if currentOk && newOrder <= currentOrder {
		wrapper.Respond(c, wrapper.ResponseOption[UpdateResearchStageResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	research.Status = req.NewStage

	err = h.researchStorage.UpdateResearch(ctx, research)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[UpdateResearchStageResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID.String(),
			Err:     err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[UpdateResearchStageResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,

		TraceID: req.InsightResearchID.String(),
	})

}
