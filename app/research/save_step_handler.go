package research

import (
	"net/http"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access"

	"github.com/gin-gonic/gin"
	"github.com/samber/lo"
)

type SaveAssetRequest struct {
	StepID    string `json:"stepId" binding:"required,uuid"`
	ObjectKey string `json:"objectKey" binding:"required"`
	MimeType  string `json:"mimeType" binding:"required"`
	FileSize  int    `json:"fileSize" binding:"required,gte=0"`
}

type SaveAssetResponse struct {
	StepID     string `json:"stepId"`
	FlowID     string `json:"flowId"`
	ResearchID string `json:"researchId"`
	OrderNo    int    `json:"orderNo"`
}

func (h *handler) SaveAsset(c *gin.Context) {
	ctx := c.Request.Context()

	var req SaveAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveAssetResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	step, err := h.stepStorage.GetStep(ctx, req.StepID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveAssetResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if step.Status != access.StepStatusReady {
		wrapper.Respond(c, wrapper.ResponseOption[SaveAssetResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    "step status must be READY",
		})
		return
	}
	if step.ObjectKey != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveAssetResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    "step already has asset",
		})
		return
	}

	// Update step with file metadata
	step.ObjectKey = lo.ToPtr(req.ObjectKey)
	step.MimeType = lo.ToPtr(req.MimeType)
	step.FileSize = lo.ToPtr(req.FileSize)

	err = h.stepStorage.SaveStepAsset(
		ctx,
		step,
	)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveAssetResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	flow, err := h.flowStorage.GetFlow(ctx, step.FlowID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveAssetResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[SaveAssetResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &SaveAssetResponse{
			StepID:     step.StepID,
			FlowID:     step.FlowID,
			ResearchID: flow.ResearchID,
			OrderNo:    step.OrderNo,
		},
	})
}
