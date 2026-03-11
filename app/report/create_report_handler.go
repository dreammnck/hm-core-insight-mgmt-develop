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

type CreateReportRequest struct {
	InsightResearchId uuid.UUID    `json:"insightResearchId" binding:"required,uuid"`
	KeyInsights       []KeyInsight `json:"keyInsights" binding:"required,dive"`
}

type KeyInsight struct {
	PersonaId         uuid.UUID        `json:"personaId" binding:"required,uuid"`
	Summary           string           `json:"summary"`
	Statement         string           `json:"statement"`
	StrategicTension  StrategicTension `json:"strategicTension"`
	ShortTermPlanning TermPlaning      `json:"shortTermPlanning"`
	MidTermPlanning   TermPlaning      `json:"midTermPlanning"`
	LongTermPlanning  TermPlaning      `json:"longTermPlanning"`
}

type StrategicTension struct {
	GrowthGoal string `json:"growthGoal"`
	CoreValue  string `json:"coreValue"`
	Resolution string `json:"resolution"`
}

type TermPlaning struct {
	TimeFrame           string   `json:"timeFrame"`
	Focus               string   `json:"focus"`
	FromInsightToAction string   `json:"fromInsightToAction"`
	Suggestion          []string `json:"suggestion"`
	Metric              []string `json:"metric"`
	Limitation          []string `json:"limitation"`
	Ref                 []string `json:"ref"`
}

type CreateInsightReportResponse struct{}

func (h *handler) CreateReport(c *gin.Context) {
	ctx := c.Request.Context()
	var req CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	slog.Debug(fmt.Sprintf("request %v", req))
	if err := h.reportStorage.CreateReport(ctx, access.InsightReport{
		InsightResearchId: req.InsightResearchId.String(),
		KeyInsights: lo.Map(req.KeyInsights, func(val KeyInsight, _ int) access.KeyInsight {
			return access.KeyInsight{
				PersonaId:         val.PersonaId.String(),
				Statement:         val.Statement,
				Summary:           val.Summary,
				StrategicTension:  access.StrategicTension(val.StrategicTension),
				ShortTermPlanning: access.TermPlaning(val.ShortTermPlanning),
				MidTermPlanning:   access.TermPlaning(val.MidTermPlanning),
				LongTermPlanning:  access.TermPlaning(val.LongTermPlanning),
			}
		}),
	}); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchId.String(),
			Err:        err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,

		TraceID: req.InsightResearchId.String(),
	})
}
