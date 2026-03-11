package persona_test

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

	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona"
	personaaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access"
	personamocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGeneratePersonas(t *testing.T) {

	r := require.New(t)

	rid := uuid.New()

	type mockArgs struct {
		personaClient  *personamocks.PersonaClientMock
		researchReader *personamocks.ResearchReaderMock
	}

	type args struct {
		ctx context.Context
		req persona.GeneratePersonasRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[any]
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
				m.researchReader.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(personaaccess.ResearchSnapshot{
						InsightResearchID:  args.req.InsightResearchID.String(),
						ProductDescription: "A mobile app for online shopping",
						ProductObjective:   "To provide a seamless shopping experience",
					}, nil)

				m.personaClient.
					EXPECT().
					GeneratePersona(args.ctx, mock.MatchedBy(func(req personaaccess.GeneratePersonaRequest) bool {
						return req.InsightResearchId == args.req.InsightResearchID.String() &&
							req.ProductDescription == "A mobile app for online shopping" &&
							req.ProductObjective == "To provide a seamless shopping experience" &&
							req.SessionId != ""
					})).
					Return(httpclient.Response[any]{
						Code: http.StatusOK,
					}, nil)
			},
			args: args{
				req: persona.GeneratePersonasRequest{
					InsightResearchID: rid,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[any]{
					Data: nil,
				},
			},
		},
		{
			name: "fail, case invalid request",
			prepare: func(m mockArgs, args args) {
				// No preparation needed for invalid request
			},
			args: args{
				req: persona.GeneratePersonasRequest{
					// Missing InsightResearchID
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
				m.researchReader.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(personaaccess.ResearchSnapshot{}, assert.AnError)
			},
			args: args{
				req: persona.GeneratePersonasRequest{
					InsightResearchID: rid,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case persona client error",
			prepare: func(m mockArgs, args args) {
				m.researchReader.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(personaaccess.ResearchSnapshot{
						InsightResearchID:  args.req.InsightResearchID.String(),
						ProductDescription: "A mobile app for online shopping",
						ProductObjective:   "To provide a seamless shopping experience",
					}, nil)

				m.personaClient.
					EXPECT().
					GeneratePersona(args.ctx, mock.MatchedBy(func(req personaaccess.GeneratePersonaRequest) bool {
						return req.InsightResearchId == args.req.InsightResearchID.String() &&
							req.ProductDescription == "A mobile app for online shopping" &&
							req.ProductObjective == "To provide a seamless shopping experience" &&
							req.SessionId != ""
					})).
					Return(httpclient.Response[any]{
						Code: http.StatusInternalServerError,
					}, assert.AnError)
			},
			args: args{
				req: persona.GeneratePersonasRequest{
					InsightResearchID: rid,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case persona client bad response",
			prepare: func(m mockArgs, args args) {
				m.researchReader.
					EXPECT().
					GetResearch(args.ctx, args.req.InsightResearchID).
					Return(personaaccess.ResearchSnapshot{
						InsightResearchID:  args.req.InsightResearchID.String(),
						ProductDescription: "A mobile app for online shopping",
						ProductObjective:   "To provide a seamless shopping experience",
					}, nil)

				m.personaClient.
					EXPECT().
					GeneratePersona(args.ctx, mock.MatchedBy(func(req personaaccess.GeneratePersonaRequest) bool {
						return req.InsightResearchId == args.req.InsightResearchID.String() &&
							req.ProductDescription == "A mobile app for online shopping" &&
							req.ProductObjective == "To provide a seamless shopping experience" &&
							req.SessionId != ""
					})).
					Return(httpclient.Response[any]{
						Code: http.StatusBadRequest,
					}, nil)
			},
			args: args{
				req: persona.GeneratePersonasRequest{
					InsightResearchID: rid,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/persona/generate-persona", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				personaClient:  personamocks.NewPersonaClientMock(t),
				researchReader: personamocks.NewResearchReaderMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := persona.NewHandler(persona.HandlerConfig{
				PersonaClient:  m.personaClient,
				ResearchReader: m.researchReader,
			})

			// Act
			h.GeneratePersonas(ctx)

			// Assert
			var resp wrapper.ResponseOption[any]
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
