package interviewgroup

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group/access"
	interviewgroupaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group/access"
)

type StartInterviewGroupsRequest struct {
	InsightResearchID    uuid.UUID              `json:"insightResearchID" binding:"required"`
	InterviewGroupDetail []InterviewGroupDetail `json:"personaList" binding:"required"`
}

type InterviewGroupDetail struct {
	PersonaID          uuid.UUID `json:"personaID" binding:"required"`
	PersonaDescription string    `json:"personaDescription" binding:"required"`
	Goals              []string  `json:"goals" binding:"required"`
	Fructuations       []string  `json:"fructuations" binding:"required"`
	Behaviors          []string  `json:"behaviors" binding:"required"`
	UserAmount         int       `json:"userAmount" binding:"required"`
}

type StartInterviewGroupsResponse struct{}

func (h *handler) StartInterviewGroups(c *gin.Context) {

	ctx := c.Request.Context()

	var req StartInterviewGroupsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[StartInterviewGroupsResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	var interviewGroups []interviewgroupaccess.InterviewGroup
	var startInterviewGroupRequests []*interviewgroupaccess.StartInterviewGroupRequest
	for _, g := range req.InterviewGroupDetail {
		interviewGroups = append(interviewGroups, interviewgroupaccess.InterviewGroup{
			PersonaID:         g.PersonaID.String(),
			InsightResearchID: req.InsightResearchID.String(),
			UserAmount:        g.UserAmount,
		})
		request := access.StartInterviewGroupRequest{
			SessionID:          uuid.NewString(),
			PersonaID:          g.PersonaID.String(),
			InsightResearchID:  req.InsightResearchID.String(),
			PersonaDescription: g.PersonaDescription,
			Goals:              g.Goals,
			Frustrations:       g.Fructuations,
			Behaviors:          g.Behaviors,
			UserAmount:         g.UserAmount,
		}
		startInterviewGroupRequests = append(startInterviewGroupRequests, &request)
	}

	if err := h.interviewGroupStorage.BulkCreateInterviewGroups(ctx, interviewGroups, startInterviewGroupRequests); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[StartInterviewGroupsResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID.String(),
			Err:        err,
		})
		return
	}

	for _, n8nRequest := range startInterviewGroupRequests {
		resp, err := h.interviewGroupClient.StartInterviewGroup(ctx, *n8nRequest)
		if err != nil {
			wrapper.Respond(c, wrapper.ResponseOption[any]{
				HTTPStatus: http.StatusInternalServerError,
				Code:       app.CodeInternalError,
				Message:    app.MessageInternalError,
				TraceID:    req.InsightResearchID.String(),
				Err:        err,
			})
			return
		}

		if resp.Code >= http.StatusBadRequest {
			wrapper.Respond(c, wrapper.ResponseOption[any]{
				HTTPStatus: resp.Code,
				Code:       app.CodeInternalError,
				Message:    app.MessageInternalError,
				TraceID:    req.InsightResearchID.String(),
			})
			return
		}
	}

	wrapper.Respond(c, wrapper.ResponseOption[StartInterviewGroupsResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		TraceID:    req.InsightResearchID.String(),
	})

}
