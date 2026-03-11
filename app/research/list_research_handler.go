package research

import (
	"net/http"
	"time"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ListResearchRequest struct {
	OrganizationID uuid.UUID `json:"organizationId" binding:"required,uuid"`
}

type ListResearchResponse struct {
	Researches []ResearchSummary `json:"researches"`
}

type ResearchSummary struct {
	InsightResearchID  string    `json:"insightResearchId"`
	ResearchName       string    `json:"researchName"`
	OrganizationID     string    `json:"organizationId"`
	ProductDescription string    `json:"productDescription"`
	ProductObjective   string    `json:"productObjective"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

func (h *handler) ListResearch(c *gin.Context) {
	ctx := c.Request.Context()

	var req ListResearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	researches, err := h.researchStorage.ListResearchByOrganizationID(ctx, req.OrganizationID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	response := ListResearchResponse{
		Researches: make([]ResearchSummary, len(researches)),
	}
	for i, research := range researches {
		response.Researches[i] = ResearchSummary{
			InsightResearchID:  research.InsightResearchID,
			ResearchName:       research.ResearchName,
			OrganizationID:     research.OrganizationID,
			ProductDescription: research.ProductDescription,
			ProductObjective:   research.ProductObjective,
			Status:             research.Status,
			CreatedAt:          research.CreatedAt,
			UpdatedAt:          research.UpdatedAt,
		}
	}

	wrapper.Respond(c, wrapper.ResponseOption[ListResearchResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data:       &ListResearchResponse{Researches: response.Researches},
	})
}
