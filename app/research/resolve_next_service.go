package research

import (
	"context"
	"errors"

	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access"
)

func (h *handler) tryResolveNextStep(ctx context.Context, req ResolveNextRequest) (*ResolveNextResponse, error) {
	nextStep, err := h.stepStorage.GetStepByFlowIDAndOrderNo(ctx, req.FlowID, req.OrderNo+1)
	if err != nil {
		if errors.Is(err, access.ErrStepNotFound) {
			return nil, nil
		}
		return nil, err
	}

	if err := h.stepStorage.UpdateStepStatus(ctx, nextStep.StepID, access.StepStatusReady); err != nil {
		return nil, err
	}

	return &ResolveNextResponse{
		Result:     ResolveNextResultNextStep,
		NextStepID: nextStep.StepID,
	}, nil
}

func (h *handler) tryResolveNextFlow(ctx context.Context, req ResolveNextRequest) (*ResolveNextResponse, error) {
	flow, err := h.flowStorage.GetFlow(ctx, req.FlowID)
	if err != nil {
		return nil, err
	}

	nextFlow, err := h.flowStorage.GetFlowByResearchIDAndOrderNo(ctx, req.ResearchID, flow.OrderNo+1)
	if err != nil {
		if errors.Is(err, access.ErrFlowNotFound) {
			return nil, nil
		}
		return nil, err
	}

	firstStep, err := h.stepStorage.GetStepByFlowIDAndOrderNo(ctx, nextFlow.FlowID, 1)
	if err != nil {
		if errors.Is(err, access.ErrStepNotFound) {
			return nil, nil
		}
		return nil, err
	}

	if err := h.stepStorage.UpdateStepStatus(ctx, firstStep.StepID, access.StepStatusReady); err != nil {
		return nil, err
	}

	return &ResolveNextResponse{
		Result:     ResolveNextResultNextFlow,
		NextStepID: firstStep.StepID,
	}, nil
}
