package interviewsession_test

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

	interviewsession "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session"
	interviewsessionaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access"
	interviewsessionmocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/interview-session/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestBulkCreateInterviewSession(t *testing.T) {
	r := require.New(t)
	rid := uuid.New().String()
	pid := uuid.New().String()
	gid := uuid.New().String()

	type mockArgs struct {
		interviewSessionStorage *interviewsessionmocks.InterviewSessionStorageMock
		interviewSessionClient  *interviewsessionmocks.InterviewSessionClientMock
	}

	type args struct {
		ctx context.Context
		req interviewsession.BulkCreateInterviewSessionsRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[interviewsession.BulkCreateInterviewSessionsResponse]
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
				persona := args.req.Output.Personas[0]
				m.interviewSessionStorage.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, []interviewsessionaccess.InterviewSession{
						{InterviewSessionID: "",
							InterviewGroupID:  gid,
							PersonaID:         pid,
							InsightResearchID: rid,
							SampleProfile: interviewsessionaccess.Persona{
								PersonaName:    persona.PersonaName,
								Age:            persona.Age,
								Gender:         persona.Gender,
								Occupation:     persona.Occupation,
								EducationLevel: persona.EducationLevel,
								SalaryRange:    persona.SalaryRange,
								PersonalityProfile: interviewsessionaccess.PersonalityProfile{
									BigFiveScores: interviewsessionaccess.BigFiveScores{
										Openness:          persona.PersonalityProfile.BigFiveScores.Openness,
										Conscientiousness: persona.PersonalityProfile.BigFiveScores.Conscientiousness,
										Extraversion:      persona.PersonalityProfile.BigFiveScores.Extraversion,
										Agreeableness:     persona.PersonalityProfile.BigFiveScores.Agreeableness,
										Neuroticism:       persona.PersonalityProfile.BigFiveScores.Neuroticism,
									},
									PersonalityExplanation: persona.PersonalityProfile.PersonalityExplanation,
								},
								PersonaSummary:         persona.PersonaSummary,
								Goals:                  persona.Goals,
								FrustrationsPainPoints: persona.FrustrationsPainPoints,
								Behaviors:              persona.Behaviors,
								ImageKey:               persona.ImageKey,
							},
						},
					}).
					Return([]string{"1"}, nil)
			},
			args: args{
				req: interviewsession.BulkCreateInterviewSessionsRequest{
					InterviewGroupID:  gid,
					PersonaID:         pid,
					InsightResearchID: rid,
					Output: interviewsession.Output{
						Personas: []interviewsession.Persona{
							{
								PersonaName: "Persona 1",
								Age:         24,
								PersonalityProfile: interviewsession.PersonalityProfile{
									BigFiveScores: interviewsession.BigFiveScores{
										Openness:          2,
										Conscientiousness: 3,
										Extraversion:      2,
										Agreeableness:     3,
										Neuroticism:       5,
									},
									PersonalityExplanation: "Good Person",
								},
								PersonaSummary:         "Summary 1",
								Goals:                  []string{"Goal 1"},
								FrustrationsPainPoints: []string{"Pain point 1"},
								Behaviors:              []string{"Silly"},
							},
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[interviewsession.BulkCreateInterviewSessionsResponse]{
					Data: &interviewsession.BulkCreateInterviewSessionsResponse{
						SessionIDs: []string{"1"},
					},
				},
			},
		},
		{
			name: "fail, case bad request",
			args: args{
				req: interviewsession.BulkCreateInterviewSessionsRequest{},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case storage error",
			prepare: func(m mockArgs, args args) {
				persona := args.req.Output.Personas[0]
				m.interviewSessionStorage.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, []interviewsessionaccess.InterviewSession{
						{InterviewSessionID: "",
							InterviewGroupID:  gid,
							PersonaID:         pid,
							InsightResearchID: rid,
							SampleProfile: interviewsessionaccess.Persona{
								PersonaName:    persona.PersonaName,
								Age:            persona.Age,
								Gender:         persona.Gender,
								Occupation:     persona.Occupation,
								EducationLevel: persona.EducationLevel,
								SalaryRange:    persona.SalaryRange,
								PersonalityProfile: interviewsessionaccess.PersonalityProfile{
									BigFiveScores: interviewsessionaccess.BigFiveScores{
										Openness:          persona.PersonalityProfile.BigFiveScores.Openness,
										Conscientiousness: persona.PersonalityProfile.BigFiveScores.Conscientiousness,
										Extraversion:      persona.PersonalityProfile.BigFiveScores.Extraversion,
										Agreeableness:     persona.PersonalityProfile.BigFiveScores.Agreeableness,
										Neuroticism:       persona.PersonalityProfile.BigFiveScores.Neuroticism,
									},
									PersonalityExplanation: persona.PersonalityProfile.PersonalityExplanation,
								},
								PersonaSummary:         persona.PersonaSummary,
								Goals:                  persona.Goals,
								FrustrationsPainPoints: persona.FrustrationsPainPoints,
								Behaviors:              persona.Behaviors,
								ImageKey:               persona.ImageKey,
							},
						},
					}).
					Return(nil, errors.New("db error"))
			},
			args: args{
				req: interviewsession.BulkCreateInterviewSessionsRequest{
					InterviewGroupID:  gid,
					PersonaID:         pid,
					InsightResearchID: rid,
					Output: interviewsession.Output{
						Personas: []interviewsession.Persona{
							{
								PersonaName:    "Persona 1",
								PersonaSummary: "Summary 1",
								Goals:          []string{"Goal 1"},
							},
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(w)

			// Arrange
			var payload bytes.Buffer
			json.NewEncoder(&payload).Encode(tt.args.req)

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/interview-session/create", &payload)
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
			h.BulkCreateInterviewSessions(ctx)

			// Assert
			var resp wrapper.ResponseOption[interviewsession.BulkCreateInterviewSessionsResponse]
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
