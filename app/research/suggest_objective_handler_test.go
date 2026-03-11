package research_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/dreammnck/hm-core-insight-mgmt-develop/app/research"
	researchaccess "github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access"
	researchmocks "github.com/dreammnck/hm-core-insight-mgmt-develop/app/research/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSuggestObjective(t *testing.T) {
	gin.SetMode(gin.TestMode)

	type mockArgs struct {
		geminiClient *researchmocks.GeminiClientMock
	}

	type args struct {
		ctx context.Context
		req research.SuggestObjectiveRequest
	}

	type want struct {
		err     bool
		code    app.Code
		message app.Message
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, suggest research objective",
			prepare: func(m mockArgs, args args) {
				m.geminiClient.
					EXPECT().
					SuggestObjective(mock.Anything, mock.MatchedBy(func(r researchaccess.SuggestObjectiveRequest) bool {
						return r.ProductPurpose == args.req.ProductPurpose &&
							r.PrimaryUser == args.req.PrimaryUser &&
							r.PersonaHelp == args.req.PersonaHelp
					})).
					Return(researchaccess.SuggestObjectiveResponse{
						SuggestedObjective: "To provide a seamless shopping experience for busy professionals, by offering personalized recommendations, enabling them to save time on daily purchases.",
					}, nil)
			},
			args: args{
				req: research.SuggestObjectiveRequest{
					ProductPurpose: "A mobile app for online shopping",
					PrimaryUser:    "Busy professionals aged 25-45",
					PersonaHelp:    "Understanding shopping habits and preferences",
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				message: app.MessageSuccess,
			},
		},
		{
			name: "fail, invalid request with missing product purpose",
			args: args{
				req: research.SuggestObjectiveRequest{
					ProductPurpose: "",
					PrimaryUser:    "Busy professionals",
					PersonaHelp:    "Understanding shopping habits",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, invalid request with missing primary user",
			args: args{
				req: research.SuggestObjectiveRequest{
					ProductPurpose: "A mobile app for online shopping",
					PrimaryUser:    "",
					PersonaHelp:    "Understanding shopping habits",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, invalid request with missing persona help",
			args: args{
				req: research.SuggestObjectiveRequest{
					ProductPurpose: "A mobile app for online shopping",
					PrimaryUser:    "Busy professionals",
					PersonaHelp:    "",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, gemini client error",
			prepare: func(m mockArgs, args args) {
				m.geminiClient.
					EXPECT().
					SuggestObjective(mock.Anything, mock.Anything).
					Return(researchaccess.SuggestObjectiveResponse{}, assert.AnError)
			},
			args: args{
				req: research.SuggestObjectiveRequest{
					ProductPurpose: "A mobile app for online shopping",
					PrimaryUser:    "Busy professionals",
					PersonaHelp:    "Understanding shopping habits",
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/suggest", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				geminiClient: researchmocks.NewGeminiClientMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := research.NewHandler(research.HandlerConfig{
				GeminiClient: m.geminiClient,
			})

			// Act
			h.SuggestObjective(ctx)

			// Assert
			var resp wrapper.ResponseOption[research.SuggestObjectiveResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				require.NotEqual(t, http.StatusOK, w.Code)
				require.Equal(t, tt.want.code, resp.Code)
				require.Equal(t, tt.want.message, resp.Message)
			} else {
				require.Equal(t, http.StatusOK, w.Code)
				require.Equal(t, tt.want.code, resp.Code)
				require.Equal(t, tt.want.message, resp.Message)
				require.NotNil(t, resp.Data)
				require.NotEmpty(t, resp.Data.SuggestedObjective)
			}
		})
	}
}
