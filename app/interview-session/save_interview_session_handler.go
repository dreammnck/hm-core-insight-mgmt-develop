package interviewsession

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/gin-gonic/gin"
)

type SaveInterviewSessionsRequest struct {
	InterviewSessionID string                     `json:"interviewSessionID" binding:"required"`
	InterviewGroupID   string                     `json:"interviewGroupID" binding:"required"`
	PersonaID          string                     `json:"personaID" binding:"required"`
	InsightResearchID  string                     `json:"insightResearchID" binding:"required"`
	Output             SaveInterviewSessionDetail `json:"output" binding:"required"`
}

type SaveInterviewSessionDetail struct {
	Mode     string     `json:"mode"`
	Decision Decision   `json:"decision"`
	Evidence []Evidence `json:"evidence"`
	Summary  Summary    `json:"summary"`
	Note     string     `json:"note"`
}
type Decision struct {
	Winner     string  `json:"winner"`
	Status     string  `json:"status"`
	Confidence float64 `json:"confidence"`
}

type Evidence struct {
	Id              string `json:"id"`
	ImageIndex      int    `json:"imageIndex"`
	Flow            string `json:"flow"`
	Area            string `json:"area"`
	PersonaReaction string `json:"personaReaction"`
	Observation     string `json:"observation"`
	Impact          Impact `json:"impact"`
	Tradeoff        string `json:"tradeoff"`
}

type Impact struct {
	GoalSupport string `json:"goalSupport"`
	Severity    string `json:"severity"`
}

type Summary struct {
	AlignWithProductObjective string   `json:"alignWithProductObjective"`
	OverallRisk               string   `json:"overallRisk"`
	TopReasons                []string `json:"topReasons"`
}
type SaveInterviewSessionsResponse struct{}

func (h *handler) SaveInterviewSession(c *gin.Context) {

	ctx := c.Request.Context()

	var req SaveInterviewSessionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveInterviewSessionsResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	interviewSession, err := h.interviewSessionStorage.GetInterviewSession(ctx, req.InterviewSessionID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveInterviewSessionsResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID,
			Err:        err,
		})
		return
	}

	if interviewSession.InterviewSessionID == "" {
		wrapper.Respond(c, wrapper.ResponseOption[SaveInterviewSessionsResponse]{
			HTTPStatus: http.StatusNotFound,
			Code:       app.CodeNotFound,
			Message:    app.MessageNotFound,
			TraceID:    req.InsightResearchID,
		})
		return
	}

	interviewSession.RawResultResponse = req.Output
	interviewSession.Status = "COMPLETED"
	if err := h.interviewSessionStorage.UpdateInterviewSession(ctx, interviewSession); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveInterviewSessionsResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID,
			Err:        err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[SaveInterviewSessionsResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		TraceID:    req.InsightResearchID,
	})

}
