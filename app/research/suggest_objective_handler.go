package research

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access"

	"github.com/gin-gonic/gin"
)

type SuggestObjectiveRequest struct {
	ProductPurpose string `json:"productPurpose" binding:"required"`
	PrimaryUser    string `json:"primaryUser" binding:"required"`
	PersonaHelp    string `json:"personaHelp" binding:"required"`
}

type SuggestObjectiveResponse struct {
	SuggestedObjective string `json:"suggestedObjective"`
}

func (h *handler) SuggestObjective(c *gin.Context) {
	ctx := c.Request.Context()

	var req SuggestObjectiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SuggestObjectiveResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	clientReq := access.SuggestObjectiveRequest{
		ProductPurpose: req.ProductPurpose,
		PrimaryUser:    req.PrimaryUser,
		PersonaHelp:    req.PersonaHelp,
	}

	resp, err := h.geminiClient.SuggestObjective(ctx, clientReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SuggestObjectiveResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[SuggestObjectiveResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &SuggestObjectiveResponse{
			SuggestedObjective: resp.SuggestedObjective,
		},
	})
}
