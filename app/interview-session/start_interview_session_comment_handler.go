package interviewsession

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access"

	"github.com/gin-gonic/gin"
)

type StartInterviewSessionCommentRequest struct {
	InsightResearchID  string   `json:"insightResearchID" binding:"required"`
	InterviewSessionID string   `json:"interviewSessionID" binding:"required"`
	InterviewGroupID   string   `json:"interviewGroupID" binding:"required"`
	PersonaID          string   `json:"personaID" binding:"required"`
	ProductDescription string   `json:"productDescription" binding:"required"`
	ProductObjective   string   `json:"productObjective" binding:"required"`
	Goals              []string `json:"goals" binding:"required"`
	Frustrations       []string `json:"frustrations" binding:"required"`
	Behaviors          []string `json:"behaviors" binding:"required"`
	Flows              []string `json:"flows" binding:"required"`
	SessionID          string   `json:"sessionId" binding:"required"`
}

type StartInterviewSessionCommentResponse struct{}

func (h *handler) StartInterviewSessionComment(c *gin.Context) {

	ctx := c.Request.Context()

	var req StartInterviewSessionCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[StartInterviewSessionCommentResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	commentReq := access.ClientStartInterviewSessionCommentRequest{
		InterviewSessionID: req.InterviewSessionID,
		InterviewGroupID:   req.InterviewGroupID,
		InsightResearchID:  req.InsightResearchID,
		PersonaID:          req.PersonaID,
		ProductDescription: req.ProductDescription,
		ProductObjective:   req.ProductObjective,
		Goals:              req.Goals,
		Frustrations:       req.Frustrations,
		Behaviors:          req.Behaviors,
		Flows:              req.Flows,
		SessionID:          req.SessionID,
	}

	resp, err := h.interviewSessionClient.StartInterviewSessionComment(ctx, commentReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID,
			Err:     err,
		})
		return
	}

	if resp.Code >= http.StatusBadRequest {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: resp.Code,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[StartInterviewSessionCommentResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,

		TraceID: req.InsightResearchID,
	})

}
