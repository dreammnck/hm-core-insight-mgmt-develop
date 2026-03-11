package access

import (
	"context"
	"net/http"

	"github.com/dreammnck/hivemind-common/httpclient"
)

type InterviewSessionClient interface {
	StartInterviewSessionComment(ctx context.Context, req ClientStartInterviewSessionCommentRequest) (httpclient.Response[any], error)
	StartInterviewSessionCompare(ctx context.Context, req ClientStartInterviewSessionCompareRequest) (httpclient.Response[any], error)
	GenerateInsightReport(ctx context.Context, req GenerateInsightReportRequest) (httpclient.Response[any], error)
}

type interviewsessionClient struct {
	baseURL string
	client  *http.Client
}

var _ InterviewSessionClient = (*interviewsessionClient)(nil)

const (
	pathStartInterviewSessionComment = "/comment"
	pathStartInterviewSessionCompare = "/compare"
	pathGenerateInsightReport        = "/report"
)

func NewInterviewSessionClient(baseURL string, client *http.Client) InterviewSessionClient {
	return &interviewsessionClient{baseURL: baseURL, client: client}
}

type ClientStartInterviewSessionCommentRequest struct {
	InterviewSessionID string   `json:"interviewSessionID"`
	InterviewGroupID   string   `json:"interviewGroupID"`
	InsightResearchID  string   `json:"insightResearchID"`
	PersonaID          string   `json:"personaID"`
	ProductDescription string   `json:"productDescription"`
	ProductObjective   string   `json:"productObjective"`
	Goals              []string `json:"goals"`
	Frustrations       []string `json:"frustrations"`
	Behaviors          []string `json:"behaviors"`
	Flows              []string `json:"flows"`     // asset
	SessionID          string   `json:"sessionId"` // random for agent

}

func (p *interviewsessionClient) StartInterviewSessionComment(ctx context.Context, req ClientStartInterviewSessionCommentRequest) (httpclient.Response[any], error) {
	return httpclient.Post[ClientStartInterviewSessionCommentRequest, any](ctx, p.client, p.baseURL+pathStartInterviewSessionComment, req)
}

type ClientStartInterviewSessionCompareRequest struct {
	InterviewSessionID string   `json:"interviewSessionID"`
	InterviewGroupID   string   `json:"interviewGroupID"`
	InsightResearchID  string   `json:"insightResearchID"`
	PersonaID          string   `json:"personaID"`
	ProductDescription string   `json:"productDescription"`
	ProductObjective   string   `json:"productObjective"`
	Goals              []string `json:"goals"`
	Frustrations       []string `json:"frustrations"`
	Behaviors          []string `json:"behaviors"`
	UiA                []string `json:"uiA"` // asset
	UiB                []string `json:"uiB"` // asset
}

func (p *interviewsessionClient) StartInterviewSessionCompare(ctx context.Context, req ClientStartInterviewSessionCompareRequest) (httpclient.Response[any], error) {
	return httpclient.Post[ClientStartInterviewSessionCompareRequest, any](ctx, p.client, p.baseURL+pathStartInterviewSessionCompare, req)
}

type GenerateInsightReportRequest struct {
	InsightResearchID string               `json:"insightResearchId"`
	OrganizationID    string               `json:"organizationId"`
	Data              []InsightReportInput `json:"data"`
}

type InsightReportInput struct {
	PersonaID          string   `json:"personaId"`
	InterviewSessionID []string `json:"interviewSessionId"`
}

func (p *interviewsessionClient) GenerateInsightReport(ctx context.Context, req GenerateInsightReportRequest) (httpclient.Response[any], error) {
	// Fix this part later
	return httpclient.Post[GenerateInsightReportRequest, any](ctx, p.client, p.baseURL+pathGenerateInsightReport, req)
}
