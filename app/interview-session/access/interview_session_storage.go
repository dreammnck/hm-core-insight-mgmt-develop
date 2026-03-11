package access

import (
	"context"
	"fmt"
	"time"

	gcpfirestore "cloud.google.com/go/firestore"
	"cloud.google.com/go/firestore/apiv1/firestorepb"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"
)

type InterviewSessionStorage interface {
	BulkCreateInterviewSessions(ctx context.Context, interviewSessions []InterviewSession) ([]string, error)
	GetInterviewSession(ctx context.Context, interviewSessionID string) (InterviewSession, error)
	ListInterviewSessionsByInsightResearchID(ctx context.Context, insightResearchID string) ([]InterviewSession, error)
	UpdateInterviewSession(ctx context.Context, interviewSession InterviewSession) error
	CountInterviewSessionsNotCompletedByInsightResearchID(ctx context.Context, insightResearchID string) (int64, error)
}

var _ InterviewSessionStorage = (*interviewSessionStorage)(nil)

type interviewSessionStorage struct {
	fs *gcpfirestore.Client
}

const interviewSessionCollection = "interview_session"

func NewInterviewSessionStorage(fs *gcpfirestore.Client) InterviewSessionStorage {
	return &interviewSessionStorage{
		fs: fs,
	}
}

type InterviewSession struct {
	InterviewSessionID string `firestore:"interview_session_id"`
	InterviewGroupID   string `firestore:"interview_group_id"`
	PersonaID          string `firestore:"persona_id"`
	InsightResearchID  string `firestore:"insight_research_id"`
	Status             string `firestore:"status"`

	SampleProfile     Persona `firestore:"sample_profile"`
	RawResultResponse any     `firestore:"raw_result_response"`

	CreatedAt time.Time `firestore:"created_at"`
	UpdatedAt time.Time `firestore:"updated_at"`
}

type Persona struct {
	PersonaName            string             `json:"personaName" firestore:"persona_name"`
	Age                    int                `json:"age" firestore:"age"`
	Gender                 string             `json:"gender" firestore:"gender"`
	Occupation             string             `json:"occupation" firestore:"occupation"`
	EducationLevel         string             `json:"educationLevel" firestore:"education_level"`
	SalaryRange            string             `json:"salaryRange" firestore:"salary_range"`
	PersonalityProfile     PersonalityProfile `json:"personalityProfile" firestore:"personality_profile"`
	PersonaSummary         string             `json:"personaSummary" firestore:"persona_summary"`
	Goals                  []string           `json:"goals" firestore:"goals"`
	FrustrationsPainPoints []string           `json:"frustrationsPainPoints" firestore:"frustrations_pain_points"`
	Behaviors              []string           `json:"behaviors" firestore:"behaviors"`
	ImageKey               string             `json:"imageKey" firestore:"image_key"`
}

type PersonalityProfile struct {
	BigFiveScores          BigFiveScores `json:"bigFiveScores" firestore:"big_five_scores"`
	PersonalityExplanation string        `json:"personalityExplanation" firestore:"personality_explanation"`
}
type BigFiveScores struct {
	Openness          int `json:"openness" firestore:"openness"`
	Conscientiousness int `json:"conscientiousness" firestore:"conscientiousness"`
	Extraversion      int `json:"extraversion" firestore:"extraversion"`
	Agreeableness     int `json:"agreeableness" firestore:"agreeableness"`
	Neuroticism       int `json:"neuroticism" firestore:"neuroticism"`
}

func (s *interviewSessionStorage) BulkCreateInterviewSessions(ctx context.Context, interviewSessions []InterviewSession) ([]string, error) {
	if len(interviewSessions) == 0 {
		return nil, nil
	}

	now := time.Now().Local()
	bw := s.fs.BulkWriter(ctx)
	defer bw.End()

	var sessionIds []string
	for i := range interviewSessions {
		interviewSession := &interviewSessions[i]

		if interviewSession.InterviewSessionID == "" {
			interviewSession.InterviewSessionID = uuid.New().String()
		}
		if interviewSession.CreatedAt.IsZero() {
			interviewSession.CreatedAt = now
		}
		if interviewSession.UpdatedAt.IsZero() {
			interviewSession.UpdatedAt = now
		}

		sessionIds = append(sessionIds, interviewSession.InterviewSessionID)
		docRef := s.fs.
			Collection(interviewSessionCollection).
			Doc(interviewSession.InterviewSessionID)

		bw.Set(docRef, interviewSession)
	}

	return sessionIds, nil
}

func (s *interviewSessionStorage) GetInterviewSession(ctx context.Context, interviewSessionID string) (InterviewSession, error) {
	if interviewSessionID == "" {
		return InterviewSession{}, fmt.Errorf("interview session id is required")
	}

	doc, err := s.fs.Collection(interviewSessionCollection).Doc(interviewSessionID).Get(ctx)
	if err != nil {
		return InterviewSession{}, err
	}

	var interviewSession InterviewSession
	if err := doc.DataTo(&interviewSession); err != nil {
		return InterviewSession{}, err
	}

	return interviewSession, nil
}

func (s *interviewSessionStorage) ListInterviewSessionsByInsightResearchID(ctx context.Context, insightResearchID string) ([]InterviewSession, error) {
	if insightResearchID == "" {
		return nil, fmt.Errorf("insight research id is required")
	}

	iter := s.fs.Collection(interviewSessionCollection).
		Where("insight_research_id", "==", insightResearchID).
		Documents(ctx)
	defer iter.Stop()

	interviewSessions := make([]InterviewSession, 0)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var interviewSession InterviewSession
		if err := doc.DataTo(&interviewSession); err != nil {
			return nil, err
		}
		if interviewSession.InterviewSessionID == "" {
			interviewSession.InterviewSessionID = doc.Ref.ID
		}

		interviewSessions = append(interviewSessions, interviewSession)
	}

	return interviewSessions, nil
}

func (s *interviewSessionStorage) UpdateInterviewSession(ctx context.Context, interviewSession InterviewSession) error {
	if interviewSession.InterviewSessionID == "" {
		return fmt.Errorf("interview session id is required")
	}

	now := time.Now().Local()
	if interviewSession.CreatedAt.IsZero() {
		interviewSession.CreatedAt = now
	}
	interviewSession.UpdatedAt = now

	_, err := s.fs.Collection(interviewSessionCollection).Doc(interviewSession.InterviewSessionID).Set(ctx, interviewSession)
	return err

}

func (s *interviewSessionStorage) CountInterviewSessionsNotCompletedByInsightResearchID(ctx context.Context, insightResearchID string) (int64, error) {
	if insightResearchID == "" {
		return 0, fmt.Errorf("insight research id is required")
	}

	q := s.fs.Collection(interviewSessionCollection).
		Where("insight_research_id", "==", insightResearchID).
		Where("status", "!=", "COMPLETED")

	agg := q.NewAggregationQuery().
		WithCount("total")

	result, err := agg.Get(ctx)
	if err != nil {
		return 0, err
	}

	countResult, ok := result["total"]
	if !ok {
		return 0, fmt.Errorf("aggregation result missing 'total' field")
	}

	// Extract count from firestorepb.Value
	countValue, ok := countResult.(*firestorepb.Value)
	if !ok {
		return 0, fmt.Errorf("unexpected count type: %T", countResult)
	}

	return countValue.GetIntegerValue(), nil
}
