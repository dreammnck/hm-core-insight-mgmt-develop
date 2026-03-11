package interviewgroup_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/httpclient"
	"github.com/dreammnck/hivemind-common/wrapper"

	interviewgroup "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group"
	interviewgroupaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group/access"
	interviewgroupmocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-group/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartInterviewGroup(t *testing.T) {

	r := require.New(t)
	rid := uuid.New()
	pid := uuid.New()

	type mockArgs struct {
		interviewGroupStorage *interviewgroupmocks.InterviewGroupStorageMock
		interviewGroupClient  *interviewgroupmocks.InterviewGroupClientMock
	}

	type args struct {
		ctx context.Context
		req interviewgroup.StartInterviewGroupsRequest
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[interviewgroup.StartInterviewGroupsResponse]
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
				m.interviewGroupStorage.
					EXPECT().
					BulkCreateInterviewGroups(args.ctx, []interviewgroupaccess.InterviewGroup{
						{InsightResearchID: args.req.InsightResearchID.String(),
							PersonaID:  pid.String(),
							UserAmount: 2},
					}, []*interviewgroupaccess.StartInterviewGroupRequest{{
						InsightResearchID:  rid.String(),
						PersonaID:          pid.String(),
						PersonaDescription: "persona-description",
						Goals:              []string{"g1", "g2"},
						Frustrations:       []string{"f1", "f2"},
						Behaviors:          []string{"b1", "b2"},
						UserAmount:         2},
					}).
					Return(nil)

				m.interviewGroupClient.
					EXPECT().
					StartInterviewGroup(args.ctx, interviewgroupaccess.StartInterviewGroupRequest{
						InsightResearchID:  rid.String(),
						PersonaID:          pid.String(),
						PersonaDescription: "persona-description",
						Goals:              []string{"g1", "g2"},
						Frustrations:       []string{"f1", "f2"},
						Behaviors:          []string{"b1", "b2"},
						UserAmount:         2,
					}).
					Return(httpclient.Response[any]{
						Code: http.StatusOK,
					}, nil)
			},
			args: args{
				req: interviewgroup.StartInterviewGroupsRequest{
					InsightResearchID: rid,
					InterviewGroupDetail: []interviewgroup.InterviewGroupDetail{
						{
							PersonaID:          pid,
							PersonaDescription: "persona-description",
							Goals:              []string{"g1", "g2"},
							Fructuations:       []string{"f1", "f2"},
							Behaviors:          []string{"b1", "b2"},
							UserAmount:         2,
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
			},
		},
		{
			name: "fail, case bad request",
			args: args{
				req: interviewgroup.StartInterviewGroupsRequest{},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case storage error",
			prepare: func(m mockArgs, args args) {
				m.interviewGroupStorage.
					EXPECT().
					BulkCreateInterviewGroups(args.ctx, []interviewgroupaccess.InterviewGroup{
						{InsightResearchID: args.req.InsightResearchID.String(),
							PersonaID:  pid.String(),
							UserAmount: 2},
					}, []*interviewgroupaccess.StartInterviewGroupRequest{{
						InsightResearchID:  rid.String(),
						PersonaID:          pid.String(),
						PersonaDescription: "persona-description",
						Goals:              []string{"g1", "g2"},
						Frustrations:       []string{"f1", "f2"},
						Behaviors:          []string{"b1", "b2"},
						UserAmount:         2},
					}).
					Return(errors.New("db error"))
			},
			args: args{
				req: interviewgroup.StartInterviewGroupsRequest{
					InsightResearchID: rid,
					InterviewGroupDetail: []interviewgroup.InterviewGroupDetail{
						{
							PersonaID:          pid,
							PersonaDescription: "persona-description",
							Goals:              []string{"g1", "g2"},
							Fructuations:       []string{"f1", "f2"},
							Behaviors:          []string{"b1", "b2"},
							UserAmount:         2,
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case interview group client error",
			prepare: func(m mockArgs, args args) {
				m.interviewGroupStorage.
					EXPECT().
					BulkCreateInterviewGroups(args.ctx, []interviewgroupaccess.InterviewGroup{
						{InsightResearchID: args.req.InsightResearchID.String(),
							PersonaID:  pid.String(),
							UserAmount: 2},
					}, []*interviewgroupaccess.StartInterviewGroupRequest{{
						InsightResearchID:  rid.String(),
						PersonaID:          pid.String(),
						PersonaDescription: "persona-description",
						Goals:              []string{"g1", "g2"},
						Frustrations:       []string{"f1", "f2"},
						Behaviors:          []string{"b1", "b2"},
						UserAmount:         2},
					}).
					Return(nil)

				m.interviewGroupClient.
					EXPECT().
					StartInterviewGroup(args.ctx, interviewgroupaccess.StartInterviewGroupRequest{
						InsightResearchID:  rid.String(),
						PersonaID:          pid.String(),
						PersonaDescription: "persona-description",
						Goals:              []string{"g1", "g2"},
						Frustrations:       []string{"f1", "f2"},
						Behaviors:          []string{"b1", "b2"},
						UserAmount:         2,
					}).
					Return(httpclient.Response[any]{
						Code: http.StatusInternalServerError,
					}, assert.AnError)
			},
			args: args{
				req: interviewgroup.StartInterviewGroupsRequest{
					InsightResearchID: rid,
					InterviewGroupDetail: []interviewgroup.InterviewGroupDetail{
						{
							PersonaID:          pid,
							PersonaDescription: "persona-description",
							Goals:              []string{"g1", "g2"},
							Fructuations:       []string{"f1", "f2"},
							Behaviors:          []string{"b1", "b2"},
							UserAmount:         2,
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case interview group client bad request",
			prepare: func(m mockArgs, args args) {
				m.interviewGroupStorage.
					EXPECT().
					BulkCreateInterviewGroups(args.ctx, []interviewgroupaccess.InterviewGroup{
						{InsightResearchID: args.req.InsightResearchID.String(),
							PersonaID:  pid.String(),
							UserAmount: 2},
					}, []*interviewgroupaccess.StartInterviewGroupRequest{{
						InsightResearchID:  rid.String(),
						PersonaID:          pid.String(),
						PersonaDescription: "persona-description",
						Goals:              []string{"g1", "g2"},
						Frustrations:       []string{"f1", "f2"},
						Behaviors:          []string{"b1", "b2"},
						UserAmount:         2},
					}).
					Return(nil)

				m.interviewGroupClient.
					EXPECT().
					StartInterviewGroup(args.ctx, interviewgroupaccess.StartInterviewGroupRequest{
						InsightResearchID:  rid.String(),
						PersonaID:          pid.String(),
						PersonaDescription: "persona-description",
						Goals:              []string{"g1", "g2"},
						Frustrations:       []string{"f1", "f2"},
						Behaviors:          []string{"b1", "b2"},
						UserAmount:         2,
					}).
					Return(httpclient.Response[any]{
						Code: http.StatusBadRequest,
					}, nil)
			},
			args: args{
				req: interviewgroup.StartInterviewGroupsRequest{
					InsightResearchID: rid,
					InterviewGroupDetail: []interviewgroup.InterviewGroupDetail{
						{
							PersonaID:          pid,
							PersonaDescription: "persona-description",
							Goals:              []string{"g1", "g2"},
							Fructuations:       []string{"f1", "f2"},
							Behaviors:          []string{"b1", "b2"},
							UserAmount:         2,
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/interview-group/create", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				interviewGroupStorage: interviewgroupmocks.NewInterviewGroupStorageMock(t),
				interviewGroupClient:  interviewgroupmocks.NewInterviewGroupClientMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := interviewgroup.NewHandler(interviewgroup.HandlerConfig{
				InterviewGroupStorage: m.interviewGroupStorage,
				InterviewGroupClient:  m.interviewGroupClient,
			})

			// Act
			h.StartInterviewGroups(ctx)

			// Assert
			var resp wrapper.ResponseOption[interviewgroup.StartInterviewGroupsResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				r.NotEqual(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
			} else {
				r.Equal(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
				r.Equal(tt.want.data.Data, resp.Data)
			}
		})
	}
}
