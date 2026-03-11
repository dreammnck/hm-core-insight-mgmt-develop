package persona

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GetPersonaRequest struct {
	PersonaID         uuid.UUID `json:"personaId" binding:"required,uuid"`
	InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
}

type GetPersonaResponse struct {
	Persona access.Persona `json:"persona"`
}

func (h *handler) GetPersona(c *gin.Context) {

	ctx := c.Request.Context()

	var req GetPersonaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetPersonaResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	persona, err := h.personaStorage.GetPersona(ctx, req.PersonaID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetPersonaResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.PersonaID.String(),
			Err:     err,
		})
		return
	}

	if persona.InsightResearchID != req.InsightResearchID.String() {
		wrapper.Respond(c, wrapper.ResponseOption[GetPersonaResponse]{
			HTTPStatus: http.StatusNotFound,
			Code:       app.CodeNotFound,
			Message:    app.MessageNotFound,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[GetPersonaResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &GetPersonaResponse{
			Persona: persona,
		},

		TraceID: req.PersonaID.String(),
	})

}
