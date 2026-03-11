package persona

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ListPersonasRequest struct {
	InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
}

type ListPersonasResponse struct {
	Personas []access.Persona `json:"personas"`
}

func (h *handler) ListPersonas(c *gin.Context) {
	ctx := c.Request.Context()

	var req ListPersonasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListPersonasResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	personas, err := h.personaStorage.ListPersonas(ctx, req.InsightResearchID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListPersonasResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID.String(),
			Err:     err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[ListPersonasResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &ListPersonasResponse{
			Personas: personas,
		},

		TraceID: req.InsightResearchID.String(),
	})
}
