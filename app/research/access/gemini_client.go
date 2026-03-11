package access

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type GeminiClient interface {
	SuggestObjective(ctx context.Context, req SuggestObjectiveRequest) (SuggestObjectiveResponse, error)
}

type geminiClient struct {
	client *genai.Client
	model  string
}

var _ GeminiClient = (*geminiClient)(nil)

func NewGeminiClient(ctx context.Context, apiKey, model string) (GeminiClient, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}
	return &geminiClient{
		client: client,
		model:  model,
	}, nil
}

func (c *geminiClient) Close() error {
	return c.client.Close()
}

type (
	SuggestObjectiveRequest struct {
		ProductPurpose string `json:"productPurpose"`
		PrimaryUser    string `json:"primaryUser"`
		PersonaHelp    string `json:"personaHelp"`
	}

	SuggestObjectiveResponse struct {
		SuggestedObjective string `json:"suggestedObjective"`
	}
)

func (c *geminiClient) SuggestObjective(ctx context.Context, req SuggestObjectiveRequest) (SuggestObjectiveResponse, error) {
	prompt := fmt.Sprintf(`Based on the following three questions and their answers, create a clear, actionable project objective that integrates all three elements:

**Question 1: What is the purpose of this product?**
Answer: %s

**Question 2: Who is the primary user?**
Answer: %s

**Question 3: What would you like the persona to help with?**
Answer: %s

**Instructions:**
Synthesize these answers into a single, well-structured project objective that:
- Clearly states the product's core purpose
- Identifies the target user group
- Specifies the key problem or need the persona will address
- Is concise (1-3 sentences)
- Uses action-oriented language

**Format the objective as:**
"To [purpose/goal] for [primary user], by [specific way the persona will help], enabling them to [desired outcome]."

Provide only the refined project objective without any preamble or explanation.`,
		req.ProductPurpose,
		req.PrimaryUser,
		req.PersonaHelp,
	)

	model := c.client.GenerativeModel(c.model)
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return SuggestObjectiveResponse{}, fmt.Errorf("failed to call Gemini: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return SuggestObjectiveResponse{}, fmt.Errorf("no response from Gemini")
	}

	// Extract text from the first part
	part := resp.Candidates[0].Content.Parts[0]
	text, ok := part.(genai.Text)
	if !ok {
		return SuggestObjectiveResponse{}, fmt.Errorf("unexpected response type from Gemini")
	}

	return SuggestObjectiveResponse{
		SuggestedObjective: string(text),
	}, nil
}
