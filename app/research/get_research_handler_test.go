package research_test

import (
	"bytes"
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

func TestGetResearch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	researchID := uuid.New()
	orgID := uuid.New()
	flowID := uuid.New().String()
	stepID := uuid.New().String()
	objectKey := "test-object-key"

	type mockArgs struct {
		researchStorage *researchmocks.ResearchStorageMock
		flowStorage     *researchmocks.FlowStorageMock
		stepStorage     *researchmocks.StepStorageMock
	}

	type args struct {
		req research.GetResearchRequest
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
			name: "success, get research",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(mock.Anything, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID:  researchID.String(),
						OrganizationID:     orgID.String(),
						ResearchName:       "Test Research",
						ProductDescription: "A mobile app for online shopping",
						ProductObjective:   "To provide a seamless shopping experience",
						Status:             "DRAFT",
					}, nil)

				m.flowStorage.
					EXPECT().
					GetFlowByResearchID(mock.Anything, researchID.String()).
					Return([]researchaccess.Flow{
						{
							FlowID:     flowID,
							ResearchID: researchID.String(),
							FlowKey:    "flow-1",
							OrderNo:    1,
						},
					}, nil)

				m.stepStorage.
					EXPECT().
					ListStepsByFlowID(mock.Anything, flowID).
					Return([]researchaccess.Step{
						{
							StepID:    stepID,
							FlowID:    flowID,
							StepKey:   "step-1",
							OrderNo:   1,
							Status:    "READY",
							ObjectKey: &objectKey,
						},
					}, nil)
			},
			args: args{
				req: research.GetResearchRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
			},
		},
		{
			name: "fail, invalid request with empty research id",
			args: args{
				req: research.GetResearchRequest{
					InsightResearchID: uuid.Nil,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, research not found",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(mock.Anything, args.req.InsightResearchID).
					Return(researchaccess.Research{}, assert.AnError)
			},
			args: args{
				req: research.GetResearchRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, get flows error",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(mock.Anything, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID:  researchID.String(),
						OrganizationID:     orgID.String(),
						ResearchName:       "Test Research",
						ProductDescription: "A mobile app for online shopping",
						ProductObjective:   "To provide a seamless shopping experience",
						Status:             "DRAFT",
					}, nil)

				m.flowStorage.
					EXPECT().
					GetFlowByResearchID(mock.Anything, researchID.String()).
					Return(nil, assert.AnError)
			},
			args: args{
				req: research.GetResearchRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, list steps error",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(mock.Anything, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID:  researchID.String(),
						OrganizationID:     orgID.String(),
						ResearchName:       "Test Research",
						ProductDescription: "A mobile app for online shopping",
						ProductObjective:   "To provide a seamless shopping experience",
						Status:             "DRAFT",
					}, nil)

				m.flowStorage.
					EXPECT().
					GetFlowByResearchID(mock.Anything, researchID.String()).
					Return([]researchaccess.Flow{
						{
							FlowID:     flowID,
							ResearchID: researchID.String(),
							FlowKey:    "flow-1",
							OrderNo:    1,
						},
					}, nil)

				m.stepStorage.
					EXPECT().
					ListStepsByFlowID(mock.Anything, flowID).
					Return(nil, assert.AnError)
			},
			args: args{
				req: research.GetResearchRequest{
					InsightResearchID: researchID,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/get", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				researchStorage: researchmocks.NewResearchStorageMock(t),
				flowStorage:     researchmocks.NewFlowStorageMock(t),
				stepStorage:     researchmocks.NewStepStorageMock(t),
			}

			if tt.prepare != nil {
				tt.prepare(m, tt.args)
			}

			h := research.NewHandler(research.HandlerConfig{
				ResearchStorage: m.researchStorage,
				FlowStorage:     m.flowStorage,
				StepStorage:     m.stepStorage,
			})

			// Act
			h.GetResearch(ctx)

			// Assert
			var resp wrapper.ResponseOption[research.GetResearchResponse]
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
				require.Equal(t, researchID, resp.Data.InsightResearchID)
				require.Equal(t, orgID, resp.Data.OrganizationID)
				require.Equal(t, "Test Research", resp.Data.ResearchName)
				require.Equal(t, "A mobile app for online shopping", resp.Data.ProductDescription)
				require.Equal(t, "To provide a seamless shopping experience", resp.Data.ProductObjective)
				require.Equal(t, "DRAFT", resp.Data.Status)
			}
		})
	}
}
