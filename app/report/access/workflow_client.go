package access

import (
	"context"
	"net/http"

	"github.com/dreammnck/hivemind-common/httpclient"
)

type workflowClient struct {
	baseURL string
	client  *http.Client
}

type WorkflowClient interface {
	GenerateSuggestion(ctx context.Context, req GenerateSuggestionRequest) (httpclient.Response[any], error)
}

func NewWorkflowClient(baseURL string, client *http.Client) *workflowClient {

	return &workflowClient{
		baseURL: baseURL,
		client:  client,
	}
}

var _ WorkflowClient = (*workflowClient)(nil)

const (
	pathGenerateSuggestion = "/generate-suggestion"
)

type GenerateSuggestionRequest struct {
	InsightResearchId  string                          `json:"insightResearchId"`
	ProductObjective   string                          `json:"productObjective"`
	ProductDescription string                          `json:"productDescription"`
	RefImages          []string                        `json:"refImages"`
	Data               []GenerateSuggestionRequestData `json:"data"`
}

type GenerateSuggestionRequestData struct {
	PersonaId          string   `json:"personaId"`
	InterviewSessionId []string `json:"interviewSessionId"`
}

func (w *workflowClient) GenerateSuggestion(ctx context.Context, req GenerateSuggestionRequest) (httpclient.Response[any], error) {

	return httpclient.Post[GenerateSuggestionRequest, any](ctx, w.client, w.baseURL+pathGenerateSuggestion, req)
}
