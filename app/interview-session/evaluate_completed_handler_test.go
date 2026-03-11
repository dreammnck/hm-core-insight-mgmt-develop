package interviewsession_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/httpclient"
	"github.com/dreammnck/hivemind-common/wrapper"

	interviewsession "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session"
	interviewsessionaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access"
	interviewsessionmocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEvaluateCompletedInterviewSession(t *testing.T) {

	r := require.New(t)

	researchID := uuid.NewString()

	type mockArgs struct {
		interviewSessionStorage *interviewsessionmocks.InterviewSessionStorageMock
		interviewSessionClient  *interviewsessionmocks.InterviewSessionClientMock
		researchStorage         *interviewsessionmocks.ResearchStorageMock
	}

	type args struct {
		ctx context.Context
		req interviewsession.EvaluateCompletedInterviewSessionRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case completed and report generated",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					CountInterviewSessionsNotCompletedByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(int64(0), nil)

				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, uuid.MustParse(args.req.InsightResearchID)).
					Return(interviewsessionaccess.Research{
						InsightResearchID: args.req.InsightResearchID,
						OrganizationID:    "org-1",
					}, nil)

				sessions := []interviewsessionaccess.InterviewSession{
					{
						InterviewSessionID: "session-1",
						InsightResearchID:  args.req.InsightResearchID,
						PersonaID:          "persona-1",
						Status:             "completed",
					},
				}

				m.interviewSessionStorage.
					EXPECT().
					ListInterviewSessionsByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(sessions, nil)

				m.interviewSessionClient.
					EXPECT().
					GenerateInsightReport(args.ctx, interviewsessionaccess.GenerateInsightReportRequest{
						InsightResearchID: args.req.InsightResearchID,
						OrganizationID:    "org-1",
						Data: []interviewsessionaccess.InsightReportInput{
							{
								PersonaID:          "persona-1",
								InterviewSessionID: []string{"session-1"},
							},
						},
					}).
					Return(httpclient.Response[any]{
						Code: http.StatusOK,
					}, nil)
			},
			args: args{
				req: interviewsession.EvaluateCompletedInterviewSessionRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &interviewsession.EvaluateCompletedInterviewSessionResponse{
						IsCompleted: true,
					},
				},
			},
		},
		{
			name: "success, case still pending sessions",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					CountInterviewSessionsNotCompletedByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(int64(2), nil)
			},
			args: args{
				req: interviewsession.EvaluateCompletedInterviewSessionRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &interviewsession.EvaluateCompletedInterviewSessionResponse{
						IsCompleted: false,
					},
				},
			},
		},
		{
			name: "fail, case list sessions error",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					CountInterviewSessionsNotCompletedByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(int64(0), nil)

				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, uuid.MustParse(args.req.InsightResearchID)).
					Return(interviewsessionaccess.Research{
						InsightResearchID: args.req.InsightResearchID,
						OrganizationID:    "org-1",
					}, nil)

				m.interviewSessionStorage.
					EXPECT().
					ListInterviewSessionsByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(nil, assert.AnError)
			},
			args: args{
				req: interviewsession.EvaluateCompletedInterviewSessionRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
				data: wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case get research error",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					CountInterviewSessionsNotCompletedByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(int64(0), nil)

				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, uuid.MustParse(args.req.InsightResearchID)).
					Return(interviewsessionaccess.Research{}, assert.AnError)
			},
			args: args{
				req: interviewsession.EvaluateCompletedInterviewSessionRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
				data: wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case generate report error",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					CountInterviewSessionsNotCompletedByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(int64(0), nil)

				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, uuid.MustParse(args.req.InsightResearchID)).
					Return(interviewsessionaccess.Research{
						InsightResearchID: args.req.InsightResearchID,
						OrganizationID:    "org-1",
					}, nil)

				sessions := []interviewsessionaccess.InterviewSession{
					{
						InterviewSessionID: "session-1",
						InsightResearchID:  args.req.InsightResearchID,
						PersonaID:          "persona-1",
						Status:             "completed",
					},
				}

				m.interviewSessionStorage.
					EXPECT().
					ListInterviewSessionsByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(sessions, nil)

				m.interviewSessionClient.
					EXPECT().
					GenerateInsightReport(args.ctx, interviewsessionaccess.GenerateInsightReportRequest{
						InsightResearchID: args.req.InsightResearchID,
						OrganizationID:    "org-1",
						Data: []interviewsessionaccess.InsightReportInput{
							{
								PersonaID:          "persona-1",
								InterviewSessionID: []string{"session-1"},
							},
						},
					}).
					Return(httpclient.Response[any]{
						Code: http.StatusOK,
					}, assert.AnError)
			},
			args: args{
				req: interviewsession.EvaluateCompletedInterviewSessionRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
				data: wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case generate report bad response",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					CountInterviewSessionsNotCompletedByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(int64(0), nil)

				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, uuid.MustParse(args.req.InsightResearchID)).
					Return(interviewsessionaccess.Research{
						InsightResearchID: args.req.InsightResearchID,
						OrganizationID:    "org-1",
					}, nil)

				sessions := []interviewsessionaccess.InterviewSession{
					{
						InterviewSessionID: "session-1",
						InsightResearchID:  args.req.InsightResearchID,
						PersonaID:          "persona-1",
						Status:             "completed",
					},
				}

				m.interviewSessionStorage.
					EXPECT().
					ListInterviewSessionsByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(sessions, nil)

				m.interviewSessionClient.
					EXPECT().
					GenerateInsightReport(args.ctx, interviewsessionaccess.GenerateInsightReportRequest{
						InsightResearchID: args.req.InsightResearchID,
						OrganizationID:    "org-1",
						Data: []interviewsessionaccess.InsightReportInput{
							{
								PersonaID:          "persona-1",
								InterviewSessionID: []string{"session-1"},
							},
						},
					}).
					Return(httpclient.Response[any]{
						Code: http.StatusBadRequest,
					}, nil)
			},
			args: args{
				req: interviewsession.EvaluateCompletedInterviewSessionRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
				data: wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "success, case skip empty session fields",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					CountInterviewSessionsNotCompletedByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(int64(0), nil)

				m.researchStorage.
					EXPECT().
					GetResearch(args.ctx, uuid.MustParse(args.req.InsightResearchID)).
					Return(interviewsessionaccess.Research{
						InsightResearchID: args.req.InsightResearchID,
						OrganizationID:    "org-1",
					}, nil)

				sessions := []interviewsessionaccess.InterviewSession{
					{
						InterviewSessionID: "",
						InsightResearchID:  args.req.InsightResearchID,
						PersonaID:          "persona-1",
						Status:             "completed",
					},
					{
						InterviewSessionID: "session-1",
						InsightResearchID:  args.req.InsightResearchID,
						PersonaID:          "persona-1",
						Status:             "completed",
					},
					{
						InterviewSessionID: "session-2",
						InsightResearchID:  args.req.InsightResearchID,
						PersonaID:          "",
						Status:             "completed",
					},
				}

				m.interviewSessionStorage.
					EXPECT().
					ListInterviewSessionsByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(sessions, nil)

				m.interviewSessionClient.
					EXPECT().
					GenerateInsightReport(args.ctx, interviewsessionaccess.GenerateInsightReportRequest{
						InsightResearchID: args.req.InsightResearchID,
						OrganizationID:    "org-1",
						Data: []interviewsessionaccess.InsightReportInput{
							{
								PersonaID:          "persona-1",
								InterviewSessionID: []string{"session-1"},
							},
						},
					}).
					Return(httpclient.Response[any]{
						Code: http.StatusOK,
					}, nil)
			},
			args: args{
				req: interviewsession.EvaluateCompletedInterviewSessionRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &interviewsession.EvaluateCompletedInterviewSessionResponse{
						IsCompleted: true,
					},
				},
			},
		},
		{
			name: "fail, case invalid request body",
			args: args{
				req: interviewsession.EvaluateCompletedInterviewSessionRequest{},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
				data: wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case storage error",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionStorage.
					EXPECT().
					CountInterviewSessionsNotCompletedByInsightResearchID(args.ctx, args.req.InsightResearchID).
					Return(int64(0), assert.AnError)
			},
			args: args{
				req: interviewsession.EvaluateCompletedInterviewSessionRequest{
					InsightResearchID: researchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
				data: wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/interview-session/evaluate-completed", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				interviewSessionStorage: interviewsessionmocks.NewInterviewSessionStorageMock(t),
				interviewSessionClient:  interviewsessionmocks.NewInterviewSessionClientMock(t),
				researchStorage:         interviewsessionmocks.NewResearchStorageMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := interviewsession.NewHandler(interviewsession.HandlerConfig{
				InterviewSessionStorage: m.interviewSessionStorage,
				InterviewSessionClient:  m.interviewSessionClient,
				ResearchStorage:         m.researchStorage,
			})

			// Act
			h.EvaluateCompletedInterviewSession(ctx)

			// Assert
			var resp wrapper.ResponseOption[interviewsession.EvaluateCompletedInterviewSessionResponse]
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
