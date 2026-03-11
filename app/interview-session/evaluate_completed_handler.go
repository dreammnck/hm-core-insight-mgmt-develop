package interviewsession

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EvaluateCompletedInterviewSessionRequest struct {
	InsightResearchID string `json:"insightResearchID" binding:"required"`
}

type EvaluateCompletedInterviewSessionResponse struct {
	IsCompleted bool `json:"isCompleted"`
}

func (h *handler) EvaluateCompletedInterviewSession(c *gin.Context) {
	ctx := c.Request.Context()

	var req EvaluateCompletedInterviewSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[EvaluateCompletedInterviewSessionResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	sessionCounted, err := h.interviewSessionStorage.CountInterviewSessionsNotCompletedByInsightResearchID(ctx, req.InsightResearchID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[EvaluateCompletedInterviewSessionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	isCompleted := sessionCounted <= 0

	if !isCompleted {
		wrapper.Respond(c, wrapper.ResponseOption[EvaluateCompletedInterviewSessionResponse]{
			HTTPStatus: http.StatusOK,
			Code:       app.CodeSuccess,
			Message:    app.MessageSuccess,
			Data: &EvaluateCompletedInterviewSessionResponse{
				IsCompleted: isCompleted,
			},
		})
		return
	}

	research, err := h.researchStorage.GetResearch(ctx, uuid.MustParse(req.InsightResearchID))
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[EvaluateCompletedInterviewSessionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	sessions, err := h.interviewSessionStorage.ListInterviewSessionsByInsightResearchID(ctx, req.InsightResearchID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[EvaluateCompletedInterviewSessionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	personaSessions := make(map[string][]string)
	for _, session := range sessions {
		if session.PersonaID == "" || session.InterviewSessionID == "" {
			continue
		}
		personaSessions[session.PersonaID] = append(personaSessions[session.PersonaID], session.InterviewSessionID)
	}

	reportData := make([]access.InsightReportInput, 0, len(personaSessions))
	for personaID, sessionIDs := range personaSessions {
		reportData = append(reportData, access.InsightReportInput{
			PersonaID:          personaID,
			InterviewSessionID: sessionIDs,
		})
	}

	resp, err := h.interviewSessionClient.GenerateInsightReport(ctx, access.GenerateInsightReportRequest{
		InsightResearchID: req.InsightResearchID,
		OrganizationID:    research.OrganizationID,
		Data:              reportData,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[EvaluateCompletedInterviewSessionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if resp.Code >= http.StatusBadRequest {
		wrapper.Respond(c, wrapper.ResponseOption[EvaluateCompletedInterviewSessionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[EvaluateCompletedInterviewSessionResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &EvaluateCompletedInterviewSessionResponse{
			IsCompleted: isCompleted,
		},
	})

}
