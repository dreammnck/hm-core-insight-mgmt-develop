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

func TestStartInterviewSessionCompare(t *testing.T) {
	r := require.New(t)
	rid := uuid.New().String()
	sid := uuid.New().String()
	pid := uuid.New().String()
	gid := uuid.New().String()

	type mockArgs struct {
		interviewSessionStorage *interviewsessionmocks.InterviewSessionStorageMock
		interviewSessionClient  *interviewsessionmocks.InterviewSessionClientMock
	}

	type args struct {
		ctx context.Context
		req interviewsession.StartInterviewSessionCompareRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[interviewsession.StartInterviewSessionCompareResponse]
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
				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionCompare(args.ctx, interviewsessionaccess.ClientStartInterviewSessionCompareRequest{
						InterviewSessionID: sid,
						InterviewGroupID:   gid,
						PersonaID:          pid,
						ProductDescription: args.req.ProductDescription,
						ProductObjective:   args.req.ProductObjective,
						Goals:              args.req.Goals,
						Frustrations:       args.req.Frustrations,
						Behaviors:          args.req.Behaviors,
						UiA:                args.req.UiA,
						UiB:                args.req.UiB,
					}).
					Return(httpclient.Response[any]{
						Code: http.StatusOK,
					}, nil)
			},
			args: args{
				req: interviewsession.StartInterviewSessionCompareRequest{
					InsightResearchID:  rid,
					InterviewSessionID: sid,
					InterviewGroupID:   gid,
					PersonaID:          pid,
					ProductDescription: "product desc",
					ProductObjective:   "product obj",
					Goals:              []string{"Goal 1"},
					Frustrations:       []string{"Pain point 1"},
					Behaviors:          []string{"Silly"},
					UiA:                []string{"ui-a-1", "ui-a-2"},
					UiB:                []string{"ui-b-1", "ui-b-2"},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
			},
		},
		{
			name: "fail, case bad request",
			args: args{
				req: interviewsession.StartInterviewSessionCompareRequest{},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case interview session client error",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionCompare(args.ctx, interviewsessionaccess.ClientStartInterviewSessionCompareRequest{
						InterviewSessionID: sid,
						InterviewGroupID:   gid,
						PersonaID:          pid,
						ProductDescription: args.req.ProductDescription,
						ProductObjective:   args.req.ProductObjective,
						Goals:              args.req.Goals,
						Frustrations:       args.req.Frustrations,
						Behaviors:          args.req.Behaviors,
						UiA:                args.req.UiA,
						UiB:                args.req.UiB,
					}).
					Return(httpclient.Response[any]{
						Code: http.StatusInternalServerError,
					}, assert.AnError)
			},
			args: args{
				req: interviewsession.StartInterviewSessionCompareRequest{
					InsightResearchID:  rid,
					InterviewSessionID: sid,
					InterviewGroupID:   gid,
					PersonaID:          pid,
					ProductDescription: "product desc",
					ProductObjective:   "product obj",
					Goals:              []string{"Goal 1"},
					Frustrations:       []string{"Pain point 1"},
					Behaviors:          []string{"Silly"},
					UiA:                []string{"ui-a-1", "ui-a-2"},
					UiB:                []string{"ui-b-1", "ui-b-2"},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case interview session bad request",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionCompare(args.ctx, interviewsessionaccess.ClientStartInterviewSessionCompareRequest{
						InterviewSessionID: sid,
						InterviewGroupID:   gid,
						PersonaID:          pid,
						ProductDescription: args.req.ProductDescription,
						ProductObjective:   args.req.ProductObjective,
						Goals:              args.req.Goals,
						Frustrations:       args.req.Frustrations,
						Behaviors:          args.req.Behaviors,
						UiA:                args.req.UiA,
						UiB:                args.req.UiB,
					}).
					Return(httpclient.Response[any]{
						Code: http.StatusBadRequest,
					}, nil)
			},
			args: args{
				req: interviewsession.StartInterviewSessionCompareRequest{
					InsightResearchID:  rid,
					InterviewSessionID: sid,
					InterviewGroupID:   gid,
					PersonaID:          pid,
					ProductDescription: "product desc",
					ProductObjective:   "product obj",
					Goals:              []string{"Goal 1"},
					Frustrations:       []string{"Pain point 1"},
					Behaviors:          []string{"Silly"},
					UiA:                []string{"ui-a-1", "ui-a-2"},
					UiB:                []string{"ui-b-1", "ui-b-2"},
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/interview-session/start-compare", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				interviewSessionStorage: interviewsessionmocks.NewInterviewSessionStorageMock(t),
				interviewSessionClient:  interviewsessionmocks.NewInterviewSessionClientMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := interviewsession.NewHandler(interviewsession.HandlerConfig{
				InterviewSessionStorage: m.interviewSessionStorage,
				InterviewSessionClient:  m.interviewSessionClient,
			})

			// Act
			h.StartInterviewSessionCompare(ctx)

			// Assert
			var resp wrapper.ResponseOption[interviewsession.StartInterviewSessionCompareResponse]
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
