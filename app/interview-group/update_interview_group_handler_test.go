package interviewgroup_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	interviewgroup "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group"
	interviewgroupaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group/access"
	accessmocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateInterviewGroup(t *testing.T) {

	_ = require.New(t)

	gid := uuid.New()
	pid := uuid.New()
	rid := uuid.New()

	type mockArgs struct {
		interviewGroupStorage *accessmocks.InterviewGroupStorageMock
	}

	type args struct {
		ctx context.Context
		req interviewgroup.UpdateInterviewGroupRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[interviewgroup.UpdateInterviewGroupsResponse]
	}

	test := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case valid request to update interview group",
			prepare: func(m mockArgs, args args) {
				m.interviewGroupStorage.
					EXPECT().
					GetInterviewGroup(args.ctx, args.req.InterviewGroupID).
					Return(interviewgroupaccess.InterviewGroup{
						InterviewGroupID:  gid.String(),
						PersonaID:         pid.String(),
						InsightResearchID: rid.String(),
					}, nil)

				m.interviewGroupStorage.
					EXPECT().
					UpdateInterviewGroup(args.ctx, interviewgroupaccess.InterviewGroup{
						InterviewGroupID:       gid.String(),
						PersonaID:              pid.String(),
						InsightResearchID:      rid.String(),
						GeneratedPersonaOutput: args.req.Output.PersonaGenerationRationale,
					}).
					Return(nil)
			},
			args: args{
				req: interviewgroup.UpdateInterviewGroupRequest{
					InterviewGroupID:  gid.String(),
					PersonaID:         pid,
					InsightResearchID: rid,
					Output: interviewgroup.UpdateInterviewGroupDetail{
						PersonaGenerationRationale: interviewgroup.PersonaGenerationRationale{
							WhyThisPersonaSetExists:  "w1",
							KeyDifferentiationLogic:  []string{"k1", "k2"},
							ResearchGroundingSummary: []string{"r1", "r2"},
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
			},
		},
		{
			name: "fail, case bad request with missing required fields",
			args: args{
				req: interviewgroup.UpdateInterviewGroupRequest{},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case get interview group storage error",
			prepare: func(m mockArgs, args args) {
				m.interviewGroupStorage.
					EXPECT().
					GetInterviewGroup(args.ctx, args.req.InterviewGroupID).
					Return(interviewgroupaccess.InterviewGroup{
						InterviewGroupID:  gid.String(),
						PersonaID:         pid.String(),
						InsightResearchID: rid.String(),
					}, assert.AnError)
			},
			args: args{
				req: interviewgroup.UpdateInterviewGroupRequest{
					InterviewGroupID:  gid.String(),
					PersonaID:         pid,
					InsightResearchID: rid,
					Output: interviewgroup.UpdateInterviewGroupDetail{
						PersonaGenerationRationale: interviewgroup.PersonaGenerationRationale{
							WhyThisPersonaSetExists:  "w1",
							KeyDifferentiationLogic:  []string{"k1", "k2"},
							ResearchGroundingSummary: []string{"r1", "r2"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case interview group not found",
			prepare: func(m mockArgs, args args) {
				m.interviewGroupStorage.
					EXPECT().
					GetInterviewGroup(args.ctx, args.req.InterviewGroupID).
					Return(interviewgroupaccess.InterviewGroup{
						InterviewGroupID: "",
					}, nil)
			},
			args: args{
				req: interviewgroup.UpdateInterviewGroupRequest{
					InterviewGroupID:  gid.String(),
					PersonaID:         pid,
					InsightResearchID: rid,
					Output: interviewgroup.UpdateInterviewGroupDetail{
						PersonaGenerationRationale: interviewgroup.PersonaGenerationRationale{
							WhyThisPersonaSetExists:  "w1",
							KeyDifferentiationLogic:  []string{"k1", "k2"},
							ResearchGroundingSummary: []string{"r1", "r2"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeNotFound,
				message: app.MessageNotFound,
			},
		},
		{
			name: "fail, case update interview group storage error",
			prepare: func(m mockArgs, args args) {
				m.interviewGroupStorage.
					EXPECT().
					GetInterviewGroup(args.ctx, args.req.InterviewGroupID).
					Return(interviewgroupaccess.InterviewGroup{
						InterviewGroupID:  gid.String(),
						PersonaID:         pid.String(),
						InsightResearchID: rid.String(),
					}, nil)

				m.interviewGroupStorage.
					EXPECT().
					UpdateInterviewGroup(args.ctx, interviewgroupaccess.InterviewGroup{
						InterviewGroupID:       gid.String(),
						PersonaID:              pid.String(),
						InsightResearchID:      rid.String(),
						GeneratedPersonaOutput: args.req.Output.PersonaGenerationRationale,
					}).
					Return(assert.AnError)
			},
			args: args{
				req: interviewgroup.UpdateInterviewGroupRequest{
					InterviewGroupID:  gid.String(),
					PersonaID:         pid,
					InsightResearchID: rid,
					Output: interviewgroup.UpdateInterviewGroupDetail{
						PersonaGenerationRationale: interviewgroup.PersonaGenerationRationale{
							WhyThisPersonaSetExists:  "w1",
							KeyDifferentiationLogic:  []string{"k1", "k2"},
							ResearchGroundingSummary: []string{"r1", "r2"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/interview-group/update", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				interviewGroupStorage: accessmocks.NewInterviewGroupStorageMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := interviewgroup.NewHandler(interviewgroup.HandlerConfig{
				InterviewGroupStorage: m.interviewGroupStorage,
			})

			// Act
			h.UpdateInterviewGroup(ctx)

			// Assert
			var resp wrapper.ResponseOption[interviewgroup.UpdateInterviewGroupsResponse]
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
