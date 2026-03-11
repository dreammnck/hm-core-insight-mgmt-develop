package interviewsession_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	interviewsession "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session"
	interviewsessionaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access"
	interviewsessionmocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveInterviewSession(t *testing.T) {

	_ = require.New(t)

	sid := uuid.New().String()
	gid := uuid.New().String()
	pid := uuid.New().String()
	rid := uuid.New().String()

	type mockArgs struct {
		interviewSessionStorage *interviewsessionmocks.InterviewSessionStorageMock
	}

	type args struct {
		ctx context.Context
		req interviewsession.SaveInterviewSessionsRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[interviewsession.SaveInterviewSessionsResponse]
	}

	test := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case valid request to save interview session",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					GetInterviewSession(args.ctx, args.req.InterviewSessionID).
					Return(interviewsessionaccess.InterviewSession{
						InterviewSessionID: sid,
						InterviewGroupID:   gid,
						PersonaID:          pid,
						InsightResearchID:  rid,
					}, nil)

				m.interviewSessionStorage.
					EXPECT().
					UpdateInterviewSession(args.ctx, interviewsessionaccess.InterviewSession{
						InterviewSessionID: sid,
						InterviewGroupID:   gid,
						PersonaID:          pid,
						InsightResearchID:  rid,
						RawResultResponse:  args.req.Output,
					}).
					Return(nil)
			},
			args: args{
				req: interviewsession.SaveInterviewSessionsRequest{
					InterviewSessionID: sid,
					InterviewGroupID:   gid,
					PersonaID:          pid,
					InsightResearchID:  rid,
					Output: interviewsession.SaveInterviewSessionDetail{
						Mode: "compare",
						Decision: interviewsession.Decision{
							Winner:     "A",
							Status:     "status",
							Confidence: 0.85,
						},
						Evidence: []interviewsession.Evidence{
							{
								Id: "id",
							},
						},
						Summary: interviewsession.Summary{
							AlignWithProductObjective: "align",
						},
						Note: "note",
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
				req: interviewsession.SaveInterviewSessionsRequest{},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case get interview session storage error",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					GetInterviewSession(args.ctx, args.req.InterviewSessionID).
					Return(interviewsessionaccess.InterviewSession{
						InterviewSessionID: sid,
						InterviewGroupID:   gid,
						PersonaID:          pid,
						InsightResearchID:  rid,
					}, assert.AnError)
			},
			args: args{
				req: interviewsession.SaveInterviewSessionsRequest{
					InterviewSessionID: sid,
					InterviewGroupID:   gid,
					PersonaID:          pid,
					InsightResearchID:  rid,
					Output: interviewsession.SaveInterviewSessionDetail{
						Mode: "compare",
						Decision: interviewsession.Decision{
							Winner:     "A",
							Status:     "status",
							Confidence: 0.85,
						},
						Evidence: []interviewsession.Evidence{
							{
								Id: "id",
							},
						},
						Summary: interviewsession.Summary{
							AlignWithProductObjective: "align",
						},
						Note: "note",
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
			name: "fail, case interview session not found",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					GetInterviewSession(args.ctx, args.req.InterviewSessionID).
					Return(interviewsessionaccess.InterviewSession{
						InterviewSessionID: "",
					}, nil)

			},
			args: args{
				req: interviewsession.SaveInterviewSessionsRequest{
					InterviewSessionID: sid,
					InterviewGroupID:   gid,
					PersonaID:          pid,
					InsightResearchID:  rid,
					Output: interviewsession.SaveInterviewSessionDetail{
						Mode: "compare",
						Decision: interviewsession.Decision{
							Winner:     "A",
							Status:     "status",
							Confidence: 0.85,
						},
						Evidence: []interviewsession.Evidence{
							{
								Id: "id",
							},
						},
						Summary: interviewsession.Summary{
							AlignWithProductObjective: "align",
						},
						Note: "note",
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
			name: "fail, case update interview session storage error",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					GetInterviewSession(args.ctx, args.req.InterviewSessionID).
					Return(interviewsessionaccess.InterviewSession{
						InterviewSessionID: sid,
						InterviewGroupID:   gid,
						PersonaID:          pid,
						InsightResearchID:  rid,
					}, nil)

				m.interviewSessionStorage.
					EXPECT().
					UpdateInterviewSession(args.ctx, interviewsessionaccess.InterviewSession{
						InterviewSessionID: sid,
						InterviewGroupID:   gid,
						PersonaID:          pid,
						InsightResearchID:  rid,
						RawResultResponse:  args.req.Output,
					}).
					Return(assert.AnError)
			},
			args: args{
				req: interviewsession.SaveInterviewSessionsRequest{
					InterviewSessionID: sid,
					InterviewGroupID:   gid,
					PersonaID:          pid,
					InsightResearchID:  rid,
					Output: interviewsession.SaveInterviewSessionDetail{
						Mode: "compare",
						Decision: interviewsession.Decision{
							Winner:     "A",
							Status:     "status",
							Confidence: 0.85,
						},
						Evidence: []interviewsession.Evidence{
							{
								Id: "id",
							},
						},
						Summary: interviewsession.Summary{
							AlignWithProductObjective: "align",
						},
						Note: "note",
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/interview-session/save", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				interviewSessionStorage: interviewsessionmocks.NewInterviewSessionStorageMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := interviewsession.NewHandler(interviewsession.HandlerConfig{
				InterviewSessionStorage: m.interviewSessionStorage,
			})

			// Act
			h.SaveInterviewSession(ctx)

			// Assert
			var resp wrapper.ResponseOption[interviewsession.SaveInterviewSessionsResponse]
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
