package research

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/gin-gonic/gin"
)

const (
	ResolveNextResultNextStep     = "NEXT_STEP"
	ResolveNextResultNextFlow     = "NEXT_FLOW"
	ResolveNextResultAllCompleted = "ALL_COMPLETED"
)

type ResolveNextRequest struct {
	StepID     string `json:"stepId" binding:"omitempty,uuid"`
	FlowID     string `json:"flowId" binding:"required,uuid"`
	ResearchID string `json:"researchId" binding:"required,uuid"`
	OrderNo    int    `json:"orderNo" binding:"required,gte=1"`
}

type ResolveNextResponse struct {
	Result     string `json:"result"`
	NextStepID string `json:"nextStepId,omitempty"`
}

func (h *handler) ResolveNext(c *gin.Context) {
	ctx := c.Request.Context()

	var req ResolveNextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ResolveNextResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	if data, err := h.tryResolveNextStep(ctx, req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ResolveNextResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	} else if data != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ResolveNextResponse]{
			HTTPStatus: http.StatusOK,
			Code:       app.CodeSuccess,
			Message:    app.MessageSuccess,
			Data:       data,
		})
		return
	}

	if data, err := h.tryResolveNextFlow(ctx, req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ResolveNextResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	} else if data != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ResolveNextResponse]{
			HTTPStatus: http.StatusOK,
			Code:       app.CodeSuccess,
			Message:    app.MessageSuccess,
			Data:       data,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[ResolveNextResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data:       &ResolveNextResponse{Result: ResolveNextResultAllCompleted},
	})
}
