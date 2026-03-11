package persona

import (
	"fmt"
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GeneratePersonasRequest struct {
	InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
}

func (h *handler) GeneratePersonas(c *gin.Context) {
	ctx := c.Request.Context()

	var req GeneratePersonasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	// Implementation for generating personas goes here
	insightResearch, err := h.researchReader.GetResearch(ctx, req.InsightResearchID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID.String(),
			Err:     err,
		})
		return
	}

	resp, err := h.personaClient.GeneratePersona(ctx, access.GeneratePersonaRequest{
		SessionId:          uuid.NewString(),
		InsightResearchId:  insightResearch.InsightResearchID,
		ProductDescription: insightResearch.ProductDescription,
		ProductObjective:   insightResearch.ProductObjective,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID.String(),
			Err:     err,
		})
		return
	}

	if resp.Code >= http.StatusBadRequest {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID.String(),
			Err:     fmt.Errorf("fail to call webhook with http response code: %d", resp.Code),
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[any]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,

		TraceID: req.InsightResearchID.String(),
	})
}
