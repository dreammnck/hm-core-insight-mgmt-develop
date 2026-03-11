package persona_test

import (
	"bytes"
	"context"
	"encoding/json"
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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPersona(t *testing.T) {

	r := require.New(t)

	pid := uuid.New()
	rid := uuid.New()
	now := time.Date(2026, 1, 20, 10, 0, 0, 0, time.Local)
	mismatchRid := uuid.New()

	type mockArgs struct {
		personaStorage *personamocks.PersonaStorageMock
	}

	type args struct {
		ctx context.Context
		req persona.GetPersonaRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
		data    wrapper.ResponseOption[persona.GetPersonaResponse]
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
					GetPersona(args.ctx, args.req.PersonaID).
					Return(personaaccess.Persona{
						PersonaID:              pid.String(),
						InsightResearchID:      rid.String(),
						PersonaDescription:     "Test Persona",
						Goals:                  []string{"Goal 1", "Goal 2"},
						FrustrationsPainPoints: []string{"Frustration 1"},
						ProductUsageBehaviors:  []string{"Behavior 1"},
						CreatedAt:              now,
						UpdatedAt:              now,
					}, nil)
			},
			args: args{
				req: persona.GetPersonaRequest{
					PersonaID:         pid,
					InsightResearchID: rid,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
				data: wrapper.ResponseOption[persona.GetPersonaResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &persona.GetPersonaResponse{
						Persona: personaaccess.Persona{
							PersonaID:              pid.String(),
							InsightResearchID:      rid.String(),
							PersonaDescription:     "Test Persona",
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
		{
			name: "fail, case invalid request body",
			prepare: func(m mockArgs, args args) {
				// no db call
			},
			args: args{
				req: persona.GetPersonaRequest{
					// missing PersonaID
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
				data: wrapper.ResponseOption[persona.GetPersonaResponse]{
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
					GetPersona(args.ctx, args.req.PersonaID).
					Return(personaaccess.Persona{}, assert.AnError)
			},
			args: args{
				req: persona.GetPersonaRequest{
					PersonaID:         pid,
					InsightResearchID: rid,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				message: app.MessageInternalError,
				data: wrapper.ResponseOption[persona.GetPersonaResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case insight research id mismatch",
			prepare: func(m mockArgs, args args) {
				m.personaStorage.
					EXPECT().
					GetPersona(args.ctx, args.req.PersonaID).
					Return(personaaccess.Persona{
						PersonaID:         pid.String(),
						InsightResearchID: rid.String(),
					}, nil)
			},
			args: args{
				req: persona.GetPersonaRequest{
					PersonaID:         pid,
					InsightResearchID: mismatchRid,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeNotFound,
				message: app.MessageNotFound,
				data: wrapper.ResponseOption[persona.GetPersonaResponse]{
					HTTPStatus: http.StatusNotFound,
					Code:       app.CodeNotFound,
					Message:    app.MessageNotFound,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/persona/detail", &payload)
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
			h.GetPersona(ctx)

			// Assert
			var resp wrapper.ResponseOption[persona.GetPersonaResponse]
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
