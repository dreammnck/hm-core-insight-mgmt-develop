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

func TestSubmitResearch(t *testing.T) {

	_ = require.New(t)

	rid := uuid.New()
	orgID := uuid.New()
	differentOrgID := uuid.New()

	type mockArgs struct {
		researchStorage *researchmocks.ResearchStorageMock
	}

	type args struct {
		ctx context.Context
		req research.SubmitResearchRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[research.SubmitResearchResponse]
	}

	test := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case valid request",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID: args.req.InsightResearchID.String(),
						OrganizationID:    orgID.String(),
						Status:            "DRAFT",
					}, nil)

				m.researchStorage.
					EXPECT().
					UpdateResearch(args.ctx, researchaccess.Research{
						InsightResearchID: args.req.InsightResearchID.String(),
						OrganizationID:    orgID.String(),
						Status:            "SUBMIT",
					}).
					Return(nil)
			},
			args: args{
				req: research.SubmitResearchRequest{
					InsightResearchID: rid,
					OrganizationID:    orgID,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[research.SubmitResearchResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &research.SubmitResearchResponse{
						InsightResearchID: rid,
						Status:            "SUBMIT",
					},
				},
			},
		},
		{
			name: "success, case unknown current status",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID: args.req.InsightResearchID.String(),
						OrganizationID:    orgID.String(),
						Status:            "CORRUPT_STATUS",
					}, nil)

				m.researchStorage.
					EXPECT().
					UpdateResearch(args.ctx, researchaccess.Research{
						InsightResearchID: args.req.InsightResearchID.String(),
						OrganizationID:    orgID.String(),
						Status:            "SUBMIT",
					}).
					Return(nil)
			},
			args: args{
				req: research.SubmitResearchRequest{
					InsightResearchID: rid,
					OrganizationID:    orgID,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[research.SubmitResearchResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &research.SubmitResearchResponse{
						InsightResearchID: rid,
						Status:            "SUBMIT",
					},
				},
			},
		},
		{
			name: "fail, case invalid request with empty research id",
			args: args{
				req: research.SubmitResearchRequest{
					InsightResearchID: uuid.Nil,
					OrganizationID:    orgID,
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
				req: research.SubmitResearchRequest{
					InsightResearchID: rid,
					OrganizationID:    uuid.Nil,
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
						InsightResearchID: args.req.InsightResearchID.String(),
						OrganizationID:    orgID.String(),
						Status:            "DRAFT",
					}, nil)
			},
			args: args{
				req: research.SubmitResearchRequest{
					InsightResearchID: rid,
					OrganizationID:    differentOrgID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeForbidden,
				message: app.MessageForbidden,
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
				req: research.SubmitResearchRequest{
					InsightResearchID: rid,
					OrganizationID:    orgID,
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
						InsightResearchID: args.req.InsightResearchID.String(),
						OrganizationID:    orgID.String(),
						Status:            "DRAFT",
					}, nil)

				m.researchStorage.
					EXPECT().
					UpdateResearch(args.ctx, researchaccess.Research{
						InsightResearchID: args.req.InsightResearchID.String(),
						OrganizationID:    orgID.String(),
						Status:            "SUBMIT",
					}).
					Return(assert.AnError)
			},
			args: args{
				req: research.SubmitResearchRequest{
					InsightResearchID: rid,
					OrganizationID:    orgID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case invalid stage transition",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(researchaccess.Research{
						InsightResearchID: args.req.InsightResearchID.String(),
						OrganizationID:    orgID.String(),
						Status:            "SUBMIT",
					}, nil)
			},
			args: args{
				req: research.SubmitResearchRequest{
					InsightResearchID: rid,
					OrganizationID:    orgID,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/submit", &payload)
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
			h.SubmitResearch(ctx)

			// Assert
			var resp wrapper.ResponseOption[research.SubmitResearchResponse]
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
