package interviewgroup

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UpdateInterviewGroupRequest struct {
	InterviewGroupID  string                     `json:"interview_group_id" binding:"required"`
	PersonaID         uuid.UUID                  `json:"persona_id" binding:"required"`
	InsightResearchID uuid.UUID                  `json:"insightResearchID" binding:"required"`
	Output            UpdateInterviewGroupDetail `json:"output" binding:"required"`
}

type UpdateInterviewGroupDetail struct {
	PersonaGenerationRationale PersonaGenerationRationale `json:"personaGenerationRationale" binding:"required"`
}

type PersonaGenerationRationale struct {
	WhyThisPersonaSetExists  string   `json:"whyThisPersonaSetExists"`
	KeyDifferentiationLogic  []string `json:"keyDifferentiationLogic"`
	ResearchGroundingSummary []string `json:"researchGroundingSummary"`
}

type UpdateInterviewGroupsResponse struct{}

func (h *handler) UpdateInterviewGroup(c *gin.Context) {

	ctx := c.Request.Context()

	var req UpdateInterviewGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[UpdateInterviewGroupsResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	interviewGroup, err := h.interviewGroupStorage.GetInterviewGroup(ctx, req.InterviewGroupID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[UpdateInterviewGroupsResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID.String(),
			Err:        err,
		})
		return
	}

	if interviewGroup.InterviewGroupID == "" {
		wrapper.Respond(c, wrapper.ResponseOption[UpdateInterviewGroupsResponse]{
			HTTPStatus: http.StatusNotFound,
			Code:       app.CodeNotFound,
			Message:    app.MessageNotFound,
			TraceID:    req.InsightResearchID.String(),
		})
		return
	}

	interviewGroup.GeneratedPersonaOutput = req.Output.PersonaGenerationRationale

	if err := h.interviewGroupStorage.UpdateInterviewGroup(ctx, interviewGroup); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[UpdateInterviewGroupsResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID.String(),
			Err:        err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[UpdateInterviewGroupsResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		TraceID:    req.InsightResearchID.String(),
	})

}
