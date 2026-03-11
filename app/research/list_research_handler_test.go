package research_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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
	"github.com/stretchr/testify/require"
)

func TestListResearch(t *testing.T) {

	r := require.New(t)

	rid := uuid.New().String()
	oid := uuid.New().String()

	type mockArgs struct {
		researchStorage *researchmocks.ResearchStorageMock
	}

	type args struct {
		ctx context.Context
		req research.ListResearchRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[research.ListResearchResponse]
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
				m.researchStorage.
					EXPECT().
					ListResearchByOrganizationID(args.ctx, args.req.OrganizationID).
					Return([]researchaccess.Research{
						{
							InsightResearchID:  rid,
							OrganizationID:     oid,
							ResearchName:       "Research 1",
							ProductDescription: "Description 1",
							ProductObjective:   "Objective 1",
							Status:             "InProgress",
						},
						{
							InsightResearchID:  rid,
							OrganizationID:     oid,
							ResearchName:       "Research 2",
							ProductDescription: "Description 2",
							ProductObjective:   "Objective 2",
							Status:             "Completed",
						},
					}, nil)
			},
			args: args{
				ctx: context.Background(),
				req: research.ListResearchRequest{
					OrganizationID: uuid.MustParse(oid),
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[research.ListResearchResponse]{
					Data: &research.ListResearchResponse{
						Researches: []research.ResearchSummary{
							{
								InsightResearchID:  rid,
								OrganizationID:     oid,
								ResearchName:       "Research 1",
								ProductDescription: "Description 1",
								ProductObjective:   "Objective 1",
								Status:             "InProgress",
							},
							{
								InsightResearchID:  rid,
								OrganizationID:     oid,
								ResearchName:       "Research 2",
								ProductDescription: "Description 2",
								ProductObjective:   "Objective 2",
								Status:             "Completed",
							},
						},
					},
				},
			},
		},
		{
			name: "fail, case invalid request missing organization id",
			prepare: func(m mockArgs, args args) {
				// no db call
			},
			args: args{
				ctx: context.Background(),
				req: research.ListResearchRequest{
					OrganizationID: uuid.Nil,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case list research error",
			prepare: func(m mockArgs, args args) {
				m.researchStorage.
					EXPECT().
					ListResearchByOrganizationID(args.ctx, args.req.OrganizationID).
					Return(nil, errors.New("db error"))
			},
			args: args{
				ctx: context.Background(),
				req: research.ListResearchRequest{
					OrganizationID: uuid.MustParse(oid),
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/list", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			mocks := mockArgs{
				researchStorage: researchmocks.NewResearchStorageMock(t),
			}

			if tt.prepare != nil {
				tt.prepare(mocks, tt.args)
			}

			h := research.NewHandler(research.HandlerConfig{
				ResearchStorage: mocks.researchStorage,
			})

			// Act
			h.ListResearch(ctx)

			// Assert
			var resp wrapper.ResponseOption[research.ListResearchResponse]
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
