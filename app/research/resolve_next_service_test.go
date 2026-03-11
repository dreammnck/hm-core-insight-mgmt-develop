package research

import (
	"context"
	"testing"

	researchaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access"
	researchmocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access/mocks"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTryResolveNextStep(t *testing.T) {
	r := require.New(t)

	flowID := uuid.New()
	nextStepID := uuid.New()

	type mockArgs struct {
		stepStorage *researchmocks.StepStorageMock
	}

	type args struct {
		ctx context.Context
		req ResolveNextRequest
	}

	type want struct {
		err  bool
		data *ResolveNextResponse
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case next step found",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, args.req.FlowID, args.req.OrderNo+1).
					Return(
						researchaccess.Step{
							StepID:  nextStepID.String(),
							FlowID:  flowID.String(),
							OrderNo: args.req.OrderNo + 1,
						},
						nil,
					)

				m.stepStorage.EXPECT().
					UpdateStepStatus(args.ctx, nextStepID.String(), researchaccess.StepStatusReady).
					Return(nil)
			},
			args: args{
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:  flowID.String(),
					OrderNo: 1,
				},
			},
			want: want{
				err: false,
				data: &ResolveNextResponse{
					Result:     ResolveNextResultNextStep,
					NextStepID: nextStepID.String(),
				},
			},
		},
		{
			name: "success, case no next step",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, args.req.FlowID, args.req.OrderNo+1).
					Return(researchaccess.Step{}, researchaccess.ErrStepNotFound)
			},
			args: args{
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:  flowID.String(),
					OrderNo: 1,
				},
			},
			want: want{
				err:  false,
				data: nil,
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
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:  flowID.String(),
					OrderNo: 1,
				},
			},
			want: want{
				err:  true,
				data: nil,
			},
		},
		{
			name: "fail, case update status error",
			prepare: func(m mockArgs, args args) {
				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, args.req.FlowID, args.req.OrderNo+1).
					Return(
						researchaccess.Step{
							StepID:  nextStepID.String(),
							FlowID:  flowID.String(),
							OrderNo: args.req.OrderNo + 1,
						},
						nil,
					)

				m.stepStorage.EXPECT().
					UpdateStepStatus(args.ctx, nextStepID.String(), researchaccess.StepStatusReady).
					Return(assert.AnError)
			},
			args: args{
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:  flowID.String(),
					OrderNo: 1,
				},
			},
			want: want{
				err:  true,
				data: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := mockArgs{stepStorage: researchmocks.NewStepStorageMock(t)}

			if tt.prepare != nil {
				tt.prepare(m, tt.args)
			}

			h := NewHandler(HandlerConfig{StepStorage: m.stepStorage})

			data, err := h.tryResolveNextStep(tt.args.ctx, tt.args.req)

			if tt.want.err {
				r.Error(err)
				r.Nil(data)
			} else {
				r.NoError(err)
				r.Equal(tt.want.data, data)
			}
		})
	}
}

func TestTryResolveNextFlow(t *testing.T) {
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
		req ResolveNextRequest
	}

	type want struct {
		err  bool
		data *ResolveNextResponse
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case next flow step found",
			prepare: func(m mockArgs, args args) {
				m.flowStorage.EXPECT().
					GetFlow(args.ctx, args.req.FlowID).
					Return(
						researchaccess.Flow{
							FlowID:     flowID.String(),
							ResearchID: researchID.String(),
							OrderNo:    1,
						},
						nil,
					)

				m.flowStorage.EXPECT().
					GetFlowByResearchIDAndOrderNo(args.ctx, args.req.ResearchID, 2).
					Return(
						researchaccess.Flow{
							FlowID:     nextFlowID.String(),
							ResearchID: researchID.String(),
							OrderNo:    2,
						},
						nil,
					)

				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, nextFlowID.String(), 1).
					Return(
						researchaccess.Step{
							StepID:  nextStepID.String(),
							FlowID:  nextFlowID.String(),
							OrderNo: 1,
						},
						nil,
					)

				m.stepStorage.EXPECT().
					UpdateStepStatus(args.ctx, nextStepID.String(), researchaccess.StepStatusReady).
					Return(nil)
			},
			args: args{
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err: false,
				data: &ResolveNextResponse{
					Result:     ResolveNextResultNextFlow,
					NextStepID: nextStepID.String(),
				},
			},
		},
		{
			name: "success, case next flow not found",
			prepare: func(m mockArgs, args args) {
				m.flowStorage.EXPECT().
					GetFlow(args.ctx, args.req.FlowID).
					Return(
						researchaccess.Flow{
							FlowID:     flowID.String(),
							ResearchID: researchID.String(),
							OrderNo:    1,
						},
						nil,
					)

				m.flowStorage.EXPECT().
					GetFlowByResearchIDAndOrderNo(args.ctx, args.req.ResearchID, 2).
					Return(researchaccess.Flow{}, researchaccess.ErrFlowNotFound)
			},
			args: args{
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:  false,
				data: nil,
			},
		},
		{
			name: "success, case first step not found",
			prepare: func(m mockArgs, args args) {
				m.flowStorage.EXPECT().
					GetFlow(args.ctx, args.req.FlowID).
					Return(
						researchaccess.Flow{
							FlowID:     flowID.String(),
							ResearchID: researchID.String(),
							OrderNo:    1,
						},
						nil,
					)

				m.flowStorage.EXPECT().
					GetFlowByResearchIDAndOrderNo(args.ctx, args.req.ResearchID, 2).
					Return(
						researchaccess.Flow{FlowID: nextFlowID.String()},
						nil,
					)

				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, nextFlowID.String(), 1).
					Return(researchaccess.Step{}, researchaccess.ErrStepNotFound)
			},
			args: args{
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:  false,
				data: nil,
			},
		},
		{
			name: "fail, case get flow error",
			prepare: func(m mockArgs, args args) {
				m.flowStorage.EXPECT().
					GetFlow(args.ctx, args.req.FlowID).
					Return(researchaccess.Flow{}, assert.AnError)
			},
			args: args{
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:  true,
				data: nil,
			},
		},
		{
			name: "fail, case update status error",
			prepare: func(m mockArgs, args args) {
				m.flowStorage.EXPECT().
					GetFlow(args.ctx, args.req.FlowID).
					Return(
						researchaccess.Flow{
							FlowID:     flowID.String(),
							ResearchID: researchID.String(),
							OrderNo:    1,
						},
						nil,
					)

				m.flowStorage.EXPECT().
					GetFlowByResearchIDAndOrderNo(args.ctx, args.req.ResearchID, 2).
					Return(
						researchaccess.Flow{
							FlowID:     nextFlowID.String(),
							ResearchID: researchID.String(),
							OrderNo:    2,
						},
						nil,
					)

				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, nextFlowID.String(), 1).
					Return(
						researchaccess.Step{StepID: nextStepID.String()},
						nil,
					)

				m.stepStorage.EXPECT().
					UpdateStepStatus(args.ctx, nextStepID.String(), researchaccess.StepStatusReady).
					Return(assert.AnError)
			},
			args: args{
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:  true,
				data: nil,
			},
		},
		{
			name: "fail, case get next flow error",
			prepare: func(m mockArgs, args args) {
				m.flowStorage.EXPECT().
					GetFlow(args.ctx, args.req.FlowID).
					Return(
						researchaccess.Flow{
							FlowID:     flowID.String(),
							ResearchID: researchID.String(),
							OrderNo:    1,
						},
						nil,
					)

				m.flowStorage.EXPECT().
					GetFlowByResearchIDAndOrderNo(args.ctx, args.req.ResearchID, 2).
					Return(researchaccess.Flow{}, assert.AnError)
			},
			args: args{
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:  true,
				data: nil,
			},
		},
		{
			name: "fail, case get first step error",
			prepare: func(m mockArgs, args args) {
				m.flowStorage.EXPECT().
					GetFlow(args.ctx, args.req.FlowID).
					Return(
						researchaccess.Flow{
							FlowID:     flowID.String(),
							ResearchID: researchID.String(),
							OrderNo:    1,
						},
						nil,
					)

				m.flowStorage.EXPECT().
					GetFlowByResearchIDAndOrderNo(args.ctx, args.req.ResearchID, 2).
					Return(
						researchaccess.Flow{FlowID: nextFlowID.String()},
						nil,
					)

				m.stepStorage.EXPECT().
					GetStepByFlowIDAndOrderNo(args.ctx, nextFlowID.String(), 1).
					Return(researchaccess.Step{}, assert.AnError)
			},
			args: args{
				ctx: context.Background(),
				req: ResolveNextRequest{
					FlowID:     flowID.String(),
					ResearchID: researchID.String(),
					OrderNo:    1,
				},
			},
			want: want{
				err:  true,
				data: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := mockArgs{
				flowStorage: researchmocks.NewFlowStorageMock(t),
				stepStorage: researchmocks.NewStepStorageMock(t),
			}

			if tt.prepare != nil {
				tt.prepare(m, tt.args)
			}

			h := NewHandler(HandlerConfig{FlowStorage: m.flowStorage, StepStorage: m.stepStorage})

			data, err := h.tryResolveNextFlow(tt.args.ctx, tt.args.req)

			if tt.want.err {
				r.Error(err)
				r.Nil(data)
			} else {
				r.NoError(err)
				r.Equal(tt.want.data, data)
			}
		})
	}
}
