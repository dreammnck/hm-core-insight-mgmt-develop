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

func TestUpdateResearchStage(t *testing.T) {

	_ = require.New(t)

	rid := uuid.New()
	orgID := uuid.New()
	differentOrgID := uuid.New()

	type mockArgs struct {
		researchStorage *researchmocks.ResearchStorageMock
	}

	type args struct {
		ctx context.Context
		req research.UpdateResearchStageRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[research.UpdateResearchStageResponse]
	}

	test := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case valid request to update to next stage",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID:  args.req.InsightResearchID.String(),
						OrganizationID:     orgID.String(),
						Status:             "DRAFT",
					}, nil)

				m.researchStorage.
					EXPECT().
					UpdateResearch(args.ctx, researchaccess.Research{
						InsightResearchID:  args.req.InsightResearchID.String(),
						OrganizationID:     orgID.String(),
						Status:             "SUBMIT",
					}).
					Return(nil)
			},
			args: args{
				req: research.UpdateResearchStageRequest{
					InsightResearchID: rid,
					OrganizationID:    orgID,
					NewStage:          "SUBMIT",
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[research.UpdateResearchStageResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
				},
			},
		},
		{
			name: "fail, case invalid request with empty research id",
			args: args{
				req: research.UpdateResearchStageRequest{
					InsightResearchID: uuid.Nil,
					OrganizationID:    orgID,
					NewStage:          "SUBMIT",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case invalid request with empty organization id",
			args: args{
				req: research.UpdateResearchStageRequest{
					InsightResearchID: rid,
					OrganizationID:    uuid.Nil,
					NewStage:          "SUBMIT",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case organization id mismatch",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID:  args.req.InsightResearchID.String(),
						OrganizationID:     orgID.String(),
						Status:             "DRAFT",
					}, nil)
			},
			args: args{
				req: research.UpdateResearchStageRequest{
					InsightResearchID: rid,
					OrganizationID:    differentOrgID,
					NewStage:          "SUBMIT",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeForbidden,
				message: app.MessageForbidden,
			},
		},
		{
			name: "fail, case invalid request with invalid stage transition",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID:  args.req.InsightResearchID.String(),
						OrganizationID:     orgID.String(),
						Status:             "SUBMIT",
					}, nil)
			},
			args: args{
				req: research.UpdateResearchStageRequest{
					InsightResearchID: rid,
					OrganizationID:    orgID,
					NewStage:          "DRAFT",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case research not found",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(researchaccess.Research{}, assert.AnError)
			},
			args: args{
				req: research.UpdateResearchStageRequest{
					InsightResearchID: rid,
					OrganizationID:    orgID,
					NewStage:          "SUBMIT",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case update research fails",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID:  args.req.InsightResearchID.String(),
						OrganizationID:     orgID.String(),
						Status:             "DRAFT",
					}, nil)

				m.researchStorage.
					EXPECT().
					UpdateResearch(args.ctx, researchaccess.Research{
						InsightResearchID:  args.req.InsightResearchID.String(),
						OrganizationID:     orgID.String(),
						Status:             "SUBMIT",
					}).
					Return(assert.AnError)
			},
			args: args{
				req: research.UpdateResearchStageRequest{
					InsightResearchID: rid,
					OrganizationID:    orgID,
					NewStage:          "SUBMIT",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case invalid new stage",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID:  args.req.InsightResearchID.String(),
						OrganizationID:     orgID.String(),
						Status:             "DRAFT",
					}, nil)
			},
			args: args{
				req: research.UpdateResearchStageRequest{
					InsightResearchID: rid,
					OrganizationID:    orgID,
					NewStage:          "INVALID_STAGE",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(w)

			// Arrange
			var payload bytes.Buffer
			json.NewEncoder(&payload).Encode(tt.args.req)

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/save-stage", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				researchStorage: researchmocks.NewResearchStorageMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := research.NewHandler(research.HandlerConfig{
				ResearchStorage: m.researchStorage,
			})

			// Act
			h.UpdateResearchStage(ctx)

			// Assert
			var resp wrapper.ResponseOption[research.UpdateResearchStageResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				require.NotEqual(t, http.StatusOK, w.Code)
				require.Equal(t, tt.want.code, resp.Code)
				require.Equal(t, tt.want.message, resp.Message)
			} else {
				require.Equal(t, http.StatusOK, w.Code)
				require.Equal(t, tt.want.code, resp.Code)
				require.Equal(t, tt.want.message, resp.Message)
				require.Equal(t, tt.want.data.Data, resp.Data)
			}
		})
	}
}
