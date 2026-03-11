package access

import (
	"context"
	"fmt"
	"time"

	gcpfirestore "cloud.google.com/go/firestore"
	"cloud.google.com/go/firestore/apiv1/firestorepb"
	"github.com/google/uuid"
)

type InterviewGroupStorage interface {
	GetInterviewGroup(ctx context.Context, interviewGroupID string) (InterviewGroup, error)
	UpdateInterviewGroup(ctx context.Context, interviewGroup InterviewGroup) error
	BulkCreateInterviewGroups(ctx context.Context, interviewGroups []InterviewGroup, n8nRequests []*StartInterviewGroupRequest) error
	CountInterviewGroupsByInsightResearchID(ctx context.Context, insightResearchID string) (int64, error)
}

var _ InterviewGroupStorage = (*interviewGroupStorage)(nil)

type interviewGroupStorage struct {
	fs *gcpfirestore.Client
}

const interviewGroupCollection = "interview_group"

func NewInterviewGroupStorage(fs *gcpfirestore.Client) InterviewGroupStorage {
	return &interviewGroupStorage{
		fs: fs,
	}
}

type InterviewGroup struct {
	InterviewGroupID  string `firestore:"interview_group_id"`
	PersonaID         string `firestore:"persona_id"`
	InsightResearchID string `firestore:"insight_research_id"`
	Status            string `firestore:"status"`

	UserAmount             int `firestore:"user_amount"`
	GeneratedPersonaOutput any `firestore:"generated_persona_output"`

	CreatedAt time.Time `firestore:"created_at"`
	UpdatedAt time.Time `firestore:"updated_at"`
}

func (s *interviewGroupStorage) GetInterviewGroup(ctx context.Context, interviewGroupID string) (InterviewGroup, error) {
	if interviewGroupID == "" {
		return InterviewGroup{}, fmt.Errorf("interview group id is required")
	}

	doc, err := s.fs.Collection(interviewGroupCollection).Doc(interviewGroupID).Get(ctx)
	if err != nil {
		return InterviewGroup{}, err
	}

	var interviewGroup InterviewGroup
	if err := doc.DataTo(&interviewGroup); err != nil {
		return InterviewGroup{}, err
	}

	return interviewGroup, nil
}

func (s *interviewGroupStorage) UpdateInterviewGroup(ctx context.Context, interviewGroup InterviewGroup) error {
	if interviewGroup.InterviewGroupID == "" {
		return fmt.Errorf("interview group id is required")
	}

	now := time.Now().Local()
	if interviewGroup.CreatedAt.IsZero() {
		interviewGroup.CreatedAt = now
	}
	interviewGroup.UpdatedAt = now

	_, err := s.fs.Collection(interviewGroupCollection).Doc(interviewGroup.InterviewGroupID).Set(ctx, interviewGroup)
	if err != nil {
		return err
	}

	return nil
}

func (s *interviewGroupStorage) BulkCreateInterviewGroups(ctx context.Context, interviewGroups []InterviewGroup, n8nRequests []*StartInterviewGroupRequest) error {
	if len(interviewGroups) == 0 {
		return nil
	}

	now := time.Now().Local()
	bw := s.fs.BulkWriter(ctx)
	defer bw.End()

	for i := range interviewGroups {
		interviewGroup := &interviewGroups[i]

		if interviewGroup.InterviewGroupID == "" {
			interviewGroup.InterviewGroupID = uuid.New().String()
		}
		if interviewGroup.CreatedAt.IsZero() {
			interviewGroup.CreatedAt = now
		}
		if interviewGroup.UpdatedAt.IsZero() {
			interviewGroup.UpdatedAt = now
		}

		n8nRequests[i].InterviewGroupID = interviewGroup.InterviewGroupID

		docRef := s.fs.
			Collection(interviewGroupCollection).
			Doc(interviewGroup.InterviewGroupID)

		bw.Set(docRef, interviewGroup)
	}

	return nil
}

func (s *interviewGroupStorage) CountInterviewGroupsByInsightResearchID(ctx context.Context, insightResearchID string) (int64, error) {
	if insightResearchID == "" {
		return 0, fmt.Errorf("insight research id is required")
	}

	q := s.fs.Collection(interviewGroupCollection).
		Where("insight_research_id", "==", insightResearchID).
		Where("status", "!=", "completed")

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
