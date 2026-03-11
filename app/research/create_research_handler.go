package research

import (
	"log/slog"
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const ResearchStatusDraft = "DRAFT"

type (
	CreateResearchRequest struct {
		OrganizationID     uuid.UUID     `json:"organizationId" binding:"required,uuid"`
		ResearchName       string        `json:"researchName" binding:"required"`
		ProductDescription string        `json:"productDescription" binding:"required"`
		ProductObjective   string        `json:"productObjective" binding:"required"`
		Industry           string        `json:"industry"`
		Flows              []FlowRequest `json:"flows" binding:"required,dive,required"`
		SampleType         string        `json:"sampleType" binding:"required,oneof=COMPARE COMMENT"`
	}

	FlowRequest struct {
		FlowKey string        `json:"flowKey" binding:"required"`
		OrderNo int           `json:"orderNo" binding:"required"`
		Steps   []StepRequest `json:"steps" binding:"required,dive,required"`
	}

	StepRequest struct {
		StepKey string `json:"stepKey" binding:"required"`
		OrderNo int    `json:"orderNo" binding:"required"`
	}
)

type (
	CreateResearchResponse struct {
		InsightResearchID string         `json:"insightResearchId"`
		Flows             []FlowResponse `json:"flows"`
	}

	FlowResponse struct {
		FlowID  string         `json:"flowId"`
		FlowKey string         `json:"flowKey"`
		OrderNo int            `json:"orderNo"`
		Steps   []StepResponse `json:"steps"`
	}

	StepResponse struct {
		StepID  string `json:"stepId"`
		StepKey string `json:"stepKey"`
		OrderNo int    `json:"orderNo"`
		Status  string `json:"status"`
	}
)

func (h *handler) CreateResearch(c *gin.Context) {
	ctx := c.Request.Context()

	var req CreateResearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Error("fail to bind request", slog.String("err", err.Error()), slog.String("tag", "CreateResearch"))
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	// 1. Create research with DRAFT status
	research := access.Research{
		OrganizationID:     req.OrganizationID.String(),
		ResearchName:       req.ResearchName,
		ProductDescription: req.ProductDescription,
		ProductObjective:   req.ProductObjective,
		Industry:           req.Industry,
		Status:             ResearchStatusDraft,
		SampleType:         req.SampleType,
	}

	createdResearch, err := h.researchStorage.CreateResearch(ctx, research)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	// 2. Bulk create flows
	var flows []access.Flow
	for _, f := range req.Flows {
		flows = append(flows, access.Flow{
			ResearchID: createdResearch.InsightResearchID,
			FlowKey:    f.FlowKey,
			OrderNo:    f.OrderNo,
		})
	}

	createdFlows, err := h.flowStorage.BulkCreateFlows(ctx, flows)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
			TraceID:    createdResearch.InsightResearchID,
		})
		return
	}

	// Build flow key to flow ID mapping
	flowKeyToID := make(map[string]string)
	for _, f := range createdFlows {
		flowKeyToID[f.FlowKey] = f.FlowID
	}

	// 3. Bulk create steps
	var steps []access.Step
	isFirstStepOfFirstFlow := true
	for _, f := range req.Flows {
		flowID := flowKeyToID[f.FlowKey]
		for _, s := range f.Steps {
			stepStatus := access.StepStatusLocked
			// Set first step of first flow (orderNo = 1) to READY
			if isFirstStepOfFirstFlow && f.OrderNo == 1 && s.OrderNo == 1 {
				stepStatus = access.StepStatusReady
				isFirstStepOfFirstFlow = false
			}
			steps = append(steps, access.Step{
				FlowID:  flowID,
				StepKey: s.StepKey,
				OrderNo: s.OrderNo,
				Status:  stepStatus,
			})
		}
	}

	createdSteps, err := h.stepStorage.BulkCreateSteps(ctx, steps)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    createdResearch.InsightResearchID,
			Err:        err,
		})
		return
	}

	// Build flow ID to steps mapping
	flowIDToSteps := make(map[string][]StepResponse)
	for _, s := range createdSteps {
		flowIDToSteps[s.FlowID] = append(flowIDToSteps[s.FlowID], StepResponse{
			StepID:  s.StepID,
			StepKey: s.StepKey,
			OrderNo: s.OrderNo,
			Status:  s.Status,
		})
	}

	// Build response
	var flowResponses []FlowResponse
	for _, f := range createdFlows {
		flowResponses = append(flowResponses, FlowResponse{
			FlowID:  f.FlowID,
			FlowKey: f.FlowKey,
			OrderNo: f.OrderNo,
			Steps:   flowIDToSteps[f.FlowID],
		})
	}

	wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &CreateResearchResponse{
			InsightResearchID: createdResearch.InsightResearchID,
			Flows:             flowResponses,
		},
		TraceID: createdResearch.InsightResearchID,
	})
}
