package research

import (
	"log/slog"
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type GetResearchRequest struct {
	InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
}

type GetResearchResponse struct {
	InsightResearchID  uuid.UUID    `json:"insightResearchId"`
	OrganizationID     uuid.UUID    `json:"organizationId"`
	ResearchName       string       `json:"researchName"`
	ProductDescription string       `json:"productDescription"`
	ProductObjective   string       `json:"productObjective"`
	Status             string       `json:"status"`
	SampleType         string       `json:"sampleType"`
	Flows              []FlowDetail `json:"flows"`
}

type FlowDetail struct {
	FlowID  string       `json:"flowId"`
	FlowKey string       `json:"flowKey"`
	OrderNo int          `json:"orderNo"`
	Steps   []StepDetail `json:"steps"`
}

type StepDetail struct {
	StepID    string `json:"stepId"`
	StepKey   string `json:"stepKey"`
	OrderNo   int    `json:"orderNo"`
	Status    string `json:"status"`
	ObjectKey string `json:"objectKey"`
}

func (h *handler) GetResearch(c *gin.Context) {
	ctx := c.Request.Context()

	var req GetResearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Error("fail to bind request", slog.String("err", err.Error()), slog.String("tag", "GetResearch"))
		wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	// 1. Get research
	research, err := h.researchStorage.GetResearch(ctx, req.InsightResearchID)
	if err != nil {
		slog.Error("fail to get research", slog.String("err", err.Error()), slog.String("tag", "GetResearch"))
		wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	// 2. Get flows
	flowList, err := h.flowStorage.GetFlowByResearchID(ctx, research.InsightResearchID)
	if err != nil {
		slog.Error("fail to get flows", slog.String("err", err.Error()), slog.String("tag", "GetResearch"))
		wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	// 3. List steps for each flow
	var flows []FlowDetail
	for _, f := range flowList {
		stepList, err := h.stepStorage.ListStepsByFlowID(ctx, f.FlowID)
		if err != nil {
			slog.Error("fail to list steps by flow id", slog.String("flow id", f.FlowID), slog.String("err", err.Error()), slog.String("tag", "GetResearch"))
			wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
				HTTPStatus: http.StatusInternalServerError,
				Code:       app.CodeInternalError,
				Message:    app.MessageInternalError,
				Err:        err,
			})
			return
		}
		var steps []StepDetail
		for _, s := range stepList {
			steps = append(steps, StepDetail{
				StepID:    s.StepID,
				StepKey:   s.StepKey,
				OrderNo:   s.OrderNo,
				Status:    s.Status,
				ObjectKey: lo.FromPtr(s.ObjectKey),
			})
		}

		flows = append(flows, FlowDetail{
			FlowID:  f.FlowID,
			FlowKey: f.FlowKey,
			OrderNo: f.OrderNo,
			Steps:   steps,
		})

	}

	result := GetResearchResponse{
		InsightResearchID:  req.InsightResearchID,
		OrganizationID:     uuid.MustParse(research.OrganizationID),
		ResearchName:       research.ResearchName,
		ProductDescription: research.ProductDescription,
		ProductObjective:   research.ProductObjective,
		Status:             research.Status,
		SampleType:         research.SampleType,
		Flows:              flows,
	}

	wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data:       &result,
		TraceID:    research.InsightResearchID,
	})
}
