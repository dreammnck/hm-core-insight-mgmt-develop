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

func TestSaveAsset(t *testing.T) {

	r := require.New(t)

	flowID := uuid.New()
	researchID := uuid.New()
	sid := uuid.New()

	type mockArgs struct {
		flowStorage *researchmocks.FlowStorageMock
		stepStorage *researchmocks.StepStorageMock
	}

	type args struct {
		ctx context.Context
		req research.SaveAssetRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[research.SaveAssetResponse]
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case valid request",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStep(args.ctx, args.req.StepID).
					Return(
						researchaccess.Step{
							StepID:  args.req.StepID,
							FlowID:  flowID.String(),
							OrderNo: 1,
							Status:  researchaccess.StepStatusReady,
						},
						nil,
					)

				m.stepStorage.
					EXPECT().
					SaveStepAsset(
						args.ctx,
						researchaccess.Step{
							StepID:  args.req.StepID,
							FlowID:  flowID.String(),
							OrderNo: 1,
							Status:  researchaccess.StepStatusReady,
						},
					).
					Return(nil)

				m.flowStorage.
					EXPECT().
					GetFlow(args.ctx, flowID.String()).
					Return(
						researchaccess.Flow{
							FlowID:     flowID.String(),
							ResearchID: researchID.String(),
						},
						nil,
					)
			},
			args: args{
				req: research.SaveAssetRequest{
					StepID:    sid.String(),
					ObjectKey: "s3://bucket/key",
					MimeType:  "image/png",
					FileSize:  2048,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[research.SaveAssetResponse]{
					Data: &research.SaveAssetResponse{
						StepID:     sid.String(),
						FlowID:     flowID.String(),
						ResearchID: researchID.String(),
						OrderNo:    1,
					},
				},
			},
		},
		{
			name: "fail, case invalid request",
			args: args{
				req: research.SaveAssetRequest{
					StepID:    "not-uuid",
					ObjectKey: "s3://bucket/key",
					MimeType:  "image/png",
					FileSize:  2048,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case get step error",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStep(args.ctx, args.req.StepID).
					Return(researchaccess.Step{}, assert.AnError)
			},
			args: args{
				req: research.SaveAssetRequest{
					StepID:    sid.String(),
					ObjectKey: "s3://bucket/key",
					MimeType:  "image/png",
					FileSize:  2048,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case step status not ready",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStep(args.ctx, args.req.StepID).
					Return(
						researchaccess.Step{
							StepID: args.req.StepID,
							Status: researchaccess.StepStatusLocked,
						},
						nil,
					)
			},
			args: args{
				req: research.SaveAssetRequest{
					StepID:    sid.String(),
					ObjectKey: "s3://bucket/key",
					MimeType:  "image/png",
					FileSize:  2048,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: "step status must be READY",
			},
		},
		{
			name: "fail, case step already has asset",
			prepare: func(m mockArgs, args args) {
				existingObjectKey := "s3://existing"
				m.stepStorage.EXPECT().
					GetStep(args.ctx, args.req.StepID).
					Return(
						researchaccess.Step{
							StepID:    args.req.StepID,
							Status:    researchaccess.StepStatusReady,
							ObjectKey: &existingObjectKey,
						},
						nil,
					)
			},
			args: args{
				req: research.SaveAssetRequest{
					StepID:    sid.String(),
					ObjectKey: "s3://bucket/key",
					MimeType:  "image/png",
					FileSize:  2048,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: "step already has asset",
			},
		},
		{
			name: "fail, case complete step error",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStep(args.ctx, args.req.StepID).
					Return(
						researchaccess.Step{
							StepID:  args.req.StepID,
							FlowID:  flowID.String(),
							OrderNo: 1,
							Status:  researchaccess.StepStatusReady,
						},
						nil,
					)

				m.stepStorage.
					EXPECT().
					SaveStepAsset(
						args.ctx,
						researchaccess.Step{
							StepID:  args.req.StepID,
							FlowID:  flowID.String(),
							OrderNo: 1,
							Status:  researchaccess.StepStatusReady,
						},
					).
					Return(assert.AnError)
			},
			args: args{
				req: research.SaveAssetRequest{
					StepID:    sid.String(),
					ObjectKey: "s3://bucket/key",
					MimeType:  "image/png",
					FileSize:  2048,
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
					GetStep(args.ctx, args.req.StepID).
					Return(
						researchaccess.Step{
							StepID:  args.req.StepID,
							FlowID:  flowID.String(),
							OrderNo: 1,
							Status:  researchaccess.StepStatusReady,
						},
						nil,
					)

				m.stepStorage.
					EXPECT().
					SaveStepAsset(
						args.ctx,
						researchaccess.Step{
							StepID:  args.req.StepID,
							FlowID:  flowID.String(),
							OrderNo: 1,
							Status:  researchaccess.StepStatusReady,
						},
					).
					Return(nil)

				m.flowStorage.
					EXPECT().
					GetFlow(args.ctx, flowID.String()).
					Return(researchaccess.Flow{}, assert.AnError)
			},
			args: args{
				req: research.SaveAssetRequest{
					StepID:    sid.String(),
					ObjectKey: "s3://bucket/key",
					MimeType:  "image/png",
					FileSize:  2048,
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

			// Arrange
			var payload bytes.Buffer
			json.NewEncoder(&payload).Encode(tt.args.req)

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/save-step", &payload)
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

			// Act
			h.SaveAsset(ctx)

			// Assert
			var resp wrapper.ResponseOption[research.SaveAssetResponse]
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
