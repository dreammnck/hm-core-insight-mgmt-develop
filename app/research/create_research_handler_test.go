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
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateResearch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	orgID := uuid.New()
	researchID := uuid.New()
	flowID := uuid.New()
	stepID := uuid.New()

	type mockArgs struct {
		researchStorage *researchmocks.ResearchStorageMock
		flowStorage     *researchmocks.FlowStorageMock
		stepStorage     *researchmocks.StepStorageMock
	}

	type args struct {
		ctx context.Context
		req research.CreateResearchRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, create research with flows and steps",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					CreateResearch(mock.Anything, mock.MatchedBy(func(r researchaccess.Research) bool {
						return r.OrganizationID == args.req.OrganizationID.String() &&
							r.ResearchName == args.req.ResearchName &&
							r.ProductDescription == args.req.ProductDescription &&
							r.ProductObjective == args.req.ProductObjective &&
							r.Industry == "retail" &&
							r.Status == "DRAFT" &&
							r.SampleType == "COMPARE"
					})).
					Return(researchaccess.Research{
						InsightResearchID:  researchID.String(),
						OrganizationID:     args.req.OrganizationID.String(),
						ResearchName:       args.req.ResearchName,
						ProductDescription: args.req.ProductDescription,
						ProductObjective:   args.req.ProductObjective,
						Status:             "DRAFT",
						SampleType:         "COMPARE",
					}, nil)

				m.flowStorage.
					EXPECT().
					BulkCreateFlows(mock.Anything, mock.MatchedBy(func(flows []researchaccess.Flow) bool {
						return len(flows) == 1 &&
							flows[0].ResearchID == researchID.String() &&
							flows[0].FlowKey == "onboarding" &&
							flows[0].OrderNo == 1
					})).
					Return([]researchaccess.Flow{
						{
							FlowID:     flowID.String(),
							ResearchID: researchID.String(),
							FlowKey:    "onboarding",
							OrderNo:    1,
						},
					}, nil)

				m.stepStorage.
					EXPECT().
					BulkCreateSteps(mock.Anything, mock.MatchedBy(func(steps []researchaccess.Step) bool {
						return len(steps) == 2 &&
							steps[0].FlowID == flowID.String() &&
							steps[0].StepKey == "welcome" &&
							steps[0].OrderNo == 1 &&
							steps[1].FlowID == flowID.String() &&
							steps[1].StepKey == "profile" &&
							steps[1].OrderNo == 2
					})).
					Return([]researchaccess.Step{
						{
							StepID:  stepID.String(),
							FlowID:  flowID.String(),
							StepKey: "welcome",
							OrderNo: 1,
							Status:  "READY",
						},
						{
							StepID:  uuid.New().String(),
							FlowID:  flowID.String(),
							StepKey: "profile",
							OrderNo: 2,
							Status:  "LOCKED",
						},
					}, nil)
			},
			args: args{
				req: research.CreateResearchRequest{
					OrganizationID:     orgID,
					ResearchName:       "Test Research",
					ProductDescription: "A mobile app for online shopping",
					ProductObjective:   "To provide a seamless shopping experience",
					Industry:           "retail",
					Flows: []research.FlowRequest{
						{
							FlowKey: "onboarding",
							OrderNo: 1,
							Steps: []research.StepRequest{
								{StepKey: "welcome", OrderNo: 1},
								{StepKey: "profile", OrderNo: 2},
							},
						},
					},
					SampleType: "COMPARE",
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
			},
		},
		{
			name: "fail, invalid request with missing organization id",
			args: args{
				req: research.CreateResearchRequest{
					OrganizationID:     uuid.Nil,
					ResearchName:       "Test Research",
					ProductDescription: "A mobile app",
					ProductObjective:   "To provide experience",
					Flows:              []research.FlowRequest{},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, invalid request with missing product description",
			args: args{
				req: research.CreateResearchRequest{
					OrganizationID:     orgID,
					ResearchName:       "Test Research",
					ProductDescription: "",
					ProductObjective:   "To provide experience",
					Flows: []research.FlowRequest{
						{
							FlowKey: "onboarding",
							OrderNo: 1,
							Steps: []research.StepRequest{
								{StepKey: "welcome", OrderNo: 1},
							},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, create research storage error",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					CreateResearch(mock.Anything, mock.Anything).
					Return(researchaccess.Research{}, assert.AnError)
			},
			args: args{
				req: research.CreateResearchRequest{
					OrganizationID:     orgID,
					ResearchName:       "Test Research",
					ProductDescription: "A mobile app",
					ProductObjective:   "To provide experience",
					Flows: []research.FlowRequest{
						{
							FlowKey: "onboarding",
							OrderNo: 1,
							Steps: []research.StepRequest{
								{StepKey: "welcome", OrderNo: 1},
							},
						},
					},
					SampleType: "COMPARE",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, bulk create flows storage error",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					CreateResearch(mock.Anything, mock.Anything).
					Return(researchaccess.Research{
						InsightResearchID:  researchID.String(),
						OrganizationID:     args.req.OrganizationID.String(),
						ResearchName:       args.req.ResearchName,
						ProductDescription: args.req.ProductDescription,
						ProductObjective:   args.req.ProductObjective,
						Status:             "DRAFT",
						SampleType:         "COMPARE",
					}, nil)

				m.flowStorage.
					EXPECT().
					BulkCreateFlows(mock.Anything, mock.Anything).
					Return(nil, assert.AnError)
			},
			args: args{
				req: research.CreateResearchRequest{
					OrganizationID:     orgID,
					ResearchName:       "Test Research",
					ProductDescription: "A mobile app",
					ProductObjective:   "To provide experience",
					Flows: []research.FlowRequest{
						{
							FlowKey: "onboarding",
							OrderNo: 1,
							Steps: []research.StepRequest{
								{StepKey: "welcome", OrderNo: 1},
							},
						},
					},
					SampleType: "COMPARE",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, bulk create steps storage error",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					CreateResearch(mock.Anything, mock.Anything).
					Return(researchaccess.Research{
						InsightResearchID:  researchID.String(),
						OrganizationID:     args.req.OrganizationID.String(),
						ResearchName:       args.req.ResearchName,
						ProductDescription: args.req.ProductDescription,
						ProductObjective:   args.req.ProductObjective,
						Status:             "DRAFT",
						SampleType:         "COMPARE",
					}, nil)

				m.flowStorage.
					EXPECT().
					BulkCreateFlows(mock.Anything, mock.Anything).
					Return([]researchaccess.Flow{
						{
							FlowID:     flowID.String(),
							ResearchID: researchID.String(),
							FlowKey:    "onboarding",
							OrderNo:    1,
						},
					}, nil)

				m.stepStorage.
					EXPECT().
					BulkCreateSteps(mock.Anything, mock.Anything).
					Return(nil, assert.AnError)
			},
			args: args{
				req: research.CreateResearchRequest{
					OrganizationID:     orgID,
					ResearchName:       "Test Research",
					ProductDescription: "A mobile app",
					ProductObjective:   "To provide experience",
					Flows: []research.FlowRequest{
						{
							FlowKey: "onboarding",
							OrderNo: 1,
							Steps: []research.StepRequest{
								{StepKey: "welcome", OrderNo: 1},
							},
						},
					},
					SampleType: "COMPARE",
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/create", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				researchStorage: researchmocks.NewResearchStorageMock(t),
				flowStorage:     researchmocks.NewFlowStorageMock(t),
				stepStorage:     researchmocks.NewStepStorageMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := research.NewHandler(research.HandlerConfig{
				ResearchStorage: m.researchStorage,
				FlowStorage:     m.flowStorage,
				StepStorage:     m.stepStorage,
			})

			// Act
			h.CreateResearch(ctx)

			// Assert
			var resp wrapper.ResponseOption[research.CreateResearchResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				require.NotEqual(t, http.StatusOK, w.Code)
				require.Equal(t, tt.want.code, resp.Code)
				require.Equal(t, tt.want.message, resp.Message)
			} else {
				require.Equal(t, http.StatusOK, w.Code)
				require.Equal(t, tt.want.code, resp.Code)
				require.Equal(t, tt.want.message, resp.Message)
				require.NotNil(t, resp.Data)
				require.NotEqual(t, uuid.Nil, resp.Data.InsightResearchID)
				require.Len(t, resp.Data.Flows, 1)
				require.NotEqual(t, uuid.Nil, resp.Data.Flows[0].FlowID)
				require.Len(t, resp.Data.Flows[0].Steps, 2)
			}
		})
	}
}
