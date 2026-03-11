package persona

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BulkCreatePersonasRequest struct {
	InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
	Personas          []Persona `json:"personas" binding:"required,dive,required"`
}

type Persona struct {
	ImageKey               string   `json:"imageKey"`
	PersonaName            string   `json:"personaName" binding:"required"`
	AgeRange               string   `json:"ageRange" binding:"required"`
	PersonaDescription     string   `json:"personaDescription" binding:"required"`
	Goals                  []string `json:"goals" binding:"required,dive,required"`
	FrustrationsPainPoints []string `json:"frustrationsPainPoints" binding:"required,dive,required"`
	ProductUsageBehaviors  []string `json:"productUsageBehaviors" binding:"required,dive,required"`
}

type BulkCreatePersonasResponse struct{}

func (h *handler) BulkCreatePersonas(c *gin.Context) {

	ctx := c.Request.Context()

	var req BulkCreatePersonasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[BulkCreatePersonasResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	var personas []access.Persona
	for _, p := range req.Personas {
		personas = append(personas, access.Persona{
			InsightResearchID:      req.InsightResearchID.String(),
			PersonaName:            p.PersonaName,
			PersonaDescription:     p.PersonaDescription,
			ImageKey:               p.ImageKey,
			AgeRange:               p.AgeRange,
			Goals:                  p.Goals,
			FrustrationsPainPoints: p.FrustrationsPainPoints,
			ProductUsageBehaviors:  p.ProductUsageBehaviors,
		})
	}

	if err := h.personaStorage.BulkCreatePersonas(ctx, personas); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[BulkCreatePersonasResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID.String(),
			Err:     err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[BulkCreatePersonasResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,

		TraceID: req.InsightResearchID.String(),
	})

}
