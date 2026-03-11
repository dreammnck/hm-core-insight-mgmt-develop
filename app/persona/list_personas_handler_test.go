package persona_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona"
	personaaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access"
	personamocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/persona/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestListPersonas(t *testing.T) {

	r := require.New(t)

	pid := uuid.New()
	rid := uuid.New()
	now := time.Date(2026, 1, 20, 10, 0, 0, 0, time.Local)

	type mockArgs struct {
		personaStorage *personamocks.PersonaStorageMock
	}

	type args struct {
		ctx context.Context
		req persona.ListPersonasRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[persona.ListPersonasResponse]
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
					ListPersonas(args.ctx, args.req.InsightResearchID).
					Return([]personaaccess.Persona{
						{
							PersonaID:              pid.String(),
							InsightResearchID:      rid.String(),
							PersonaDescription:     "Persona 1",
							Goals:                  []string{"Goal 1", "Goal 2"},
							FrustrationsPainPoints: []string{"Frustration 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
							CreatedAt:              now,
							UpdatedAt:              now,
						},
					}, nil)
			},
			args: args{
				req: persona.ListPersonasRequest{
					InsightResearchID: rid,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[persona.ListPersonasResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &persona.ListPersonasResponse{
						Personas: []personaaccess.Persona{
							{
								PersonaID:              pid.String(),
								InsightResearchID:      rid.String(),
								PersonaDescription:     "Persona 1",
								Goals:                  []string{"Goal 1", "Goal 2"},
								FrustrationsPainPoints: []string{"Frustration 1"},
								ProductUsageBehaviors:  []string{"Behavior 1"},
								CreatedAt:              now,
								UpdatedAt:              now,
							},
						},
					},
				},
			},
		},
		{
			name: "success, case empty data",
			prepare: func(m mockArgs, args args) {
				m.personaStorage.
					EXPECT().
					ListPersonas(args.ctx, args.req.InsightResearchID).
					Return([]personaaccess.Persona{}, nil)
			},
			args: args{
				req: persona.ListPersonasRequest{
					InsightResearchID: rid,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[persona.ListPersonasResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &persona.ListPersonasResponse{
						Personas: []personaaccess.Persona{},
					},
				},
			},
		},
		{
			name: "fail, case bad request",
			args: args{
				req: persona.ListPersonasRequest{},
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
				m.personaStorage.
					EXPECT().
					ListPersonas(args.ctx, args.req.InsightResearchID).
					Return(nil, errors.New("db error"))
			},
			args: args{
				req: persona.ListPersonasRequest{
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/persona/list", &payload)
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
			h.ListPersonas(ctx)

			// Assert
			var resp wrapper.ResponseOption[persona.ListPersonasResponse]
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
