package report

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	interviewsession "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/report/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type StartSuggestionWorkflowRequest struct {
	InsightResearchId  uuid.UUID                                 `json:"insightResearchId" binding:"required,uuid"`
	ProductDescription string                                    `json:"productDescription" binding:"required"`
	ProductObjective   string                                    `json:"productObjective" binding:"required"`
	InterviewSessions  []interviewsession.InterviewSessionDetail `json:"interviewSessions" binding:"required"`
	RefImages          []string                                  `json:"refImages" binding:"required"`
}

type StartSuggestionWorkflowResponse struct{}

func (h handler) StartSuggestionHandler(c *gin.Context) {

	ctx := c.Request.Context()
	var req StartSuggestionWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[StartSuggestionWorkflowResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	workflowReq := access.GenerateSuggestionRequest{
		InsightResearchId:  req.InsightResearchId.String(),
		ProductDescription: req.ProductDescription,
		ProductObjective:   req.ProductObjective,
		RefImages:          req.RefImages,
	}

	data := []access.GenerateSuggestionRequestData{}
	interviewSessionMap := map[string][]string{}
	for _, interviewSession := range req.InterviewSessions {
		interviewSessionMap[interviewSession.PersonaID] =
			append(interviewSessionMap[interviewSession.PersonaID], interviewSession.InterviewSessionID)
	}

	for key, val := range interviewSessionMap {
		data = append(data, access.GenerateSuggestionRequestData{
			PersonaId:          key,
			InterviewSessionId: val,
		})
	}

	workflowReq.Data = data
	if _, err := h.workflowClient.GenerateSuggestion(ctx, workflowReq); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[StartSuggestionWorkflowResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchId.String(),
			Err:        err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[StartSuggestionWorkflowResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,

		TraceID: req.InsightResearchId.String(),
	})

}
