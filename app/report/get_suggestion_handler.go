package report

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/report/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GetSuggestionRequest struct {
	InsightResearchId uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
}

type GetSuggestionResponse struct {
	SuggestionDocument access.SuggestionDocument `json:"suggestionDocument"`
}

func (h *handler) GetSuggestionHandler(c *gin.Context) {
	ctx := c.Request.Context()

	var req GetSuggestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetSuggestionResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	suggestion, err := h.suggestionStorage.GetByInsightResearchId(ctx, req.InsightResearchId)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetSuggestionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchId.String(),
			Err:     err,
		})
		return
	}

	if suggestion == nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetSuggestionResponse]{
			HTTPStatus: http.StatusNotFound,
			Code:       app.CodeNotFound,
			Message:    app.MessageNotFound,

			TraceID: req.InsightResearchId.String(),
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[GetSuggestionResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &GetSuggestionResponse{
			SuggestionDocument: *suggestion,
		},

		TraceID: req.InsightResearchId.String(),
	})

}
