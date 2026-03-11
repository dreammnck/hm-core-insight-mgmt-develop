package report

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/report/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type SaveSuggestionRequest struct {
	InsightResearchId uuid.UUID    `json:"insightResearchId" binding:"uuid,required"`
	Suggestions       []Suggestion `json:"suggestions" binding:"required"`
	Trends            []Trend      `json:"trends" binding:"required"`
}

type Suggestion struct {
	PersonaId         string   `json:"personaId" binding:"uuid,required"`
	DesignSuggestions []string `json:"designSuggestion" binding:"required"`
	Images            []string `json:"images" binding:"required"`
}

type Trend struct {
	RelatedTrend string `json:"relatedTrend"`
	Reference    string `json:"reference"`
}

type SaveSuggestionResponse struct{}

func (h *handler) SaveSuggestionHandler(c *gin.Context) {

	ctx := c.Request.Context()
	var req SaveSuggestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveSuggestionResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	slog.Debug(fmt.Sprintf("request %v", req))
	if err := h.suggestionStorage.CreateSuggestion(ctx, access.SuggestionDocument{
		InsightResearchId: req.InsightResearchId.String(),
		Trends: lo.Map(req.Trends, func(val Trend, _ int) access.Trend {
			return access.Trend{
				RelatedTrend: val.RelatedTrend,
				Reference:    val.Reference,
			}
		}),
		Suggestions: lo.Map(req.Suggestions, func(val Suggestion, _ int) access.Suggestion {
			return access.Suggestion{
				PersonaId:        val.PersonaId,
				DesignSuggestion: val.DesignSuggestions,
				Images:           val.Images,
			}
		}),
	}); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveSuggestionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchId.String(),
			Err:        err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[SaveSuggestionResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,

		TraceID: req.InsightResearchId.String(),
	})

}
