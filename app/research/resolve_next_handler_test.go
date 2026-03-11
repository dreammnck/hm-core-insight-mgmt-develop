package research_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/research"
	researchaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access"
	researchmocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveNext(t *testing.T) {
	r := require.New(t)

	flowID := uuid.New()
	researchID := uuid.New()
	nextFlowID := uuid.New()
	nextStepID := uuid.New()

	type mockArgs struct {
		flowStorage *researchmocks.FlowStorageMock
		stepStorage *researchmocks.StepStorageMock
	}

	type args struct {
		ctx context.Context
		req research.ResolveNextRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[research.ResolveNextResponse]
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "fail, case invalid request body",
			args: args{
				req: research.ResolveNextRequest{},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "success, case next step",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, args.req.FlowID, args.req.OrderNo+1).
					Return(
						researchaccess.Step{StepID: nextStepID.String()},
						nil,
					)

				m.stepStorage.EXPECT().
					UpdateStepStatus(args.ctx, nextStepID.String(), researchaccess.StepStatusReady).
					Return(nil)
			},
			args: args{
				req: research.ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[research.ResolveNextResponse]{
					Data: &research.ResolveNextResponse{
						Result:     research.ResolveNextResultNextStep,
						NextStepID: nextStepID.String(),
					},
				},
			},
		},
		{
			name: "success, case next flow",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, args.req.FlowID, args.req.OrderNo+1).
					Return(researchaccess.Step{}, researchaccess.ErrStepNotFound)

				m.flowStorage.EXPECT().
					GetFlow(args.ctx, args.req.FlowID).
					Return(
						researchaccess.Flow{FlowID: flowID.String(), ResearchID: researchID.String(), OrderNo: 1},
						nil,
					)

				m.flowStorage.EXPECT().
					GetFlowByResearchIDAndOrderNo(args.ctx, args.req.ResearchID, 2).
					Return(
						researchaccess.Flow{FlowID: nextFlowID.String(), ResearchID: researchID.String(), OrderNo: 2},
						nil,
					)

				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, nextFlowID.String(), 1).
					Return(researchaccess.Step{StepID: nextStepID.String()}, nil)

				m.stepStorage.EXPECT().
					UpdateStepStatus(args.ctx, nextStepID.String(), researchaccess.StepStatusReady).
					Return(nil)
			},
			args: args{
				req: research.ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[research.ResolveNextResponse]{
					Data: &research.ResolveNextResponse{
						Result:     research.ResolveNextResultNextFlow,
						NextStepID: nextStepID.String(),
					},
				},
			},
		},
		{
			name: "success, case all completed",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, args.req.FlowID, args.req.OrderNo+1).
					Return(researchaccess.Step{}, researchaccess.ErrStepNotFound)

				m.flowStorage.EXPECT().
					GetFlow(args.ctx, args.req.FlowID).
					Return(
						researchaccess.Flow{FlowID: flowID.String(), ResearchID: researchID.String(), OrderNo: 1},
						nil,
					)

				m.flowStorage.EXPECT().
					GetFlowByResearchIDAndOrderNo(args.ctx, args.req.ResearchID, 2).
					Return(researchaccess.Flow{}, researchaccess.ErrFlowNotFound)
			},
			args: args{
				req: research.ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[research.ResolveNextResponse]{
					Data: &research.ResolveNextResponse{Result: research.ResolveNextResultAllCompleted},
				},
			},
		},
		{
			name: "fail, case storage error",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, args.req.FlowID, args.req.OrderNo+1).
					Return(researchaccess.Step{}, assert.AnError)
			},
			args: args{
				req: research.ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case get flow error",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, args.req.FlowID, args.req.OrderNo+1).
					Return(researchaccess.Step{}, researchaccess.ErrStepNotFound)

				m.flowStorage.EXPECT().
					GetFlow(args.ctx, args.req.FlowID).
					Return(researchaccess.Flow{}, assert.AnError)
			},
			args: args{
				req: research.ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(w)

			var payload bytes.Buffer
			json.NewEncoder(&payload).Encode(tt.args.req)

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/resolve-next", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				flowStorage: researchmocks.NewFlowStorageMock(t),
				stepStorage: researchmocks.NewStepStorageMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := research.NewHandler(research.HandlerConfig{
				FlowStorage: m.flowStorage,
				StepStorage: m.stepStorage,
			})

			h.ResolveNext(ctx)

			var resp wrapper.ResponseOption[research.ResolveNextResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				r.NotEqual(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.message, resp.Message)
			} else {
				r.Equal(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.message, resp.Message)
				r.Equal(tt.want.data.Data, resp.Data)
			}
		})
	}
}
