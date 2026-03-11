package access

import (
	"context"
	"net/http"

	"github.com/dreammnck/hivemind-common/httpclient"
)

type InterviewGroupClient interface {
	StartInterviewGroup(ctx context.Context, req StartInterviewGroupRequest) (httpclient.Response[any], error)
}

type interviewGroupClient struct {
	baseURL string
	client  *http.Client
}

var _ InterviewGroupClient = (*interviewGroupClient)(nil)

const (
	pathStartInterviewGroup = "/create-sample"
)

func NewInterviewGroupClient(baseURL string, client *http.Client) InterviewGroupClient {
	return &interviewGroupClient{baseURL: baseURL, client: client}
}

type StartInterviewGroupRequest struct {
	// Fix this part later
	SessionID          string   `json:"sessionId"`
	InsightResearchID  string   `json:"insightResearchID"`
	InterviewGroupID   string   `json:"interviewGroupID"`
	PersonaID          string   `json:"personaID"`
	PersonaDescription string   `json:"personaDescription"`
	AgeRanges          string   `json:"ageRanges"`
	Goals              []string `json:"goals"`
	Frustrations       []string `json:"frustrations"`
	Behaviors          []string `json:"behaviors"`
	UserAmount         int      `json:"userAmount"`
}

func (p *interviewGroupClient) StartInterviewGroup(ctx context.Context, req StartInterviewGroupRequest) (httpclient.Response[any], error) {
	return httpclient.Post[StartInterviewGroupRequest, any](ctx, p.client, p.baseURL+pathStartInterviewGroup, req)
}
