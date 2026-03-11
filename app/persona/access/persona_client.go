package access

import (
	"context"
	"net/http"

	"github.com/dreammnck/hivemind-common/httpclient"
)

type PersonaClient interface {
	GeneratePersona(ctx context.Context, req GeneratePersonaRequest) (httpclient.Response[any], error)
}

type personaClient struct {
	baseURL string
	client  *http.Client
}

var _ PersonaClient = (*personaClient)(nil)

const (
	pathGeneratePersona = "/generate-persona-v2"
)

func NewPersonaClient(baseURL string, client *http.Client) PersonaClient {
	return &personaClient{baseURL: baseURL, client: client}
}

type GeneratePersonaRequest struct {
	SessionId          string `json:"sessionId"`
	InsightResearchId  string `json:"insightResearchId"`
	ProductDescription string `json:"productDescription"`
	ProductObjective   string `json:"productObjective"`
}

func (p *personaClient) GeneratePersona(ctx context.Context, req GeneratePersonaRequest) (httpclient.Response[any], error) {
	return httpclient.Post[GeneratePersonaRequest, any](ctx, p.client, p.baseURL+pathGeneratePersona, req)
}
