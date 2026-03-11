package persona_test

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

	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona"
	personaaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access"
	personamocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestBulkCreatePersonas(t *testing.T) {

	r := require.New(t)

	type mockArgs struct {
		personaStorage *personamocks.PersonaStorageMock
	}

	type args struct {
		ctx context.Context
		req persona.BulkCreatePersonasRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[persona.BulkCreatePersonasResponse]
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
				m.personaStorage.
					EXPECT().
					BulkCreatePersonas(args.ctx, []personaaccess.Persona{
						{
							InsightResearchID:      args.req.InsightResearchID.String(),
							PersonaName:            "Persona 1",
							AgeRange:               "18-24",
							PersonaDescription:     "Persona 1 Description",
							ImageKey:               "image-key-1",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Pain 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					}).
					Return(nil)
			},
			args: args{
				req: persona.BulkCreatePersonasRequest{
					InsightResearchID: uuid.New(),
					Personas: []persona.Persona{
						{
							PersonaName:            "Persona 1",
							PersonaDescription:     "Persona 1 Description",
							ImageKey:               "image-key-1",
							AgeRange:               "18-24",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Pain 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[persona.BulkCreatePersonasResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data:       nil,
				},
			},
		},
		{
			name: "fail, case bad request",
			args: args{
				req: persona.BulkCreatePersonasRequest{},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
				data: wrapper.ResponseOption[persona.BulkCreatePersonasResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case storage error",
			prepare: func(m mockArgs, args args) {
				m.personaStorage.
					EXPECT().
					BulkCreatePersonas(args.ctx, []personaaccess.Persona{
						{
							InsightResearchID:      args.req.InsightResearchID.String(),
							PersonaName:            "Persona 2",
							AgeRange:               "25-34",
							PersonaDescription:     "Persona 2 Description",
							ImageKey:               "image-key-2",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Pain 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					}).
					Return(errors.New("db error"))
			},
			args: args{
				req: persona.BulkCreatePersonasRequest{
					InsightResearchID: uuid.New(),
					Personas: []persona.Persona{
						{
							PersonaName:            "Persona 2",
							PersonaDescription:     "Persona 2 Description",
							ImageKey:               "image-key-2",
							AgeRange:               "25-34",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Pain 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
				data: wrapper.ResponseOption[persona.BulkCreatePersonasResponse]{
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/persona/save-persona", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				personaStorage: personamocks.NewPersonaStorageMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := persona.NewHandler(persona.HandlerConfig{
				PersonaStorage: m.personaStorage,
			})

			// Act
			h.BulkCreatePersonas(ctx)

			// Assert
			var resp wrapper.ResponseOption[persona.BulkCreatePersonasResponse]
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
