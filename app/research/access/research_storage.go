package access

import (
	"context"
	"fmt"
	"time"

	gcpfirestore "cloud.google.com/go/firestore"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"
)

type ResearchStorage interface {
	GetResearch(ctx context.Context, researchID uuid.UUID) (Research, error)
	ListResearchByOrganizationID(ctx context.Context, organizationID uuid.UUID) ([]Research, error)
	CreateResearch(ctx context.Context, research Research) (Research, error)
	UpdateResearch(ctx context.Context, research Research) error
	DeleteResearch(ctx context.Context, researchID uuid.UUID) error
}

var _ ResearchStorage = (*researchStorage)(nil)

type researchStorage struct {
	fs *gcpfirestore.Client
}

const researchCollection = "insight_research"

func NewResearchStorage(fs *gcpfirestore.Client) ResearchStorage {
	return &researchStorage{
		fs: fs,
	}
}

/*
{
  "insight_research_id": "uuid",
	"organization_id": "uuid",
	"research_name": "A mobile app for online shopping",
	"product_description": "A mobile app for online shopping",
	"product_objective": "To provide a seamless shopping experience",
	"status": "ACTIVE",
  "created_at": "2026-01-20T09:00:00Z",
  "updated_at": "2026-01-20T09:00:00Z"
}
*/

type Research struct {
	InsightResearchID string `firestore:"insight_research_id"`
	OrganizationID    string `firestore:"organization_id"`

	ResearchName       string `firestore:"research_name"`
	ProductDescription string `firestore:"product_description"`
	ProductObjective   string `firestore:"product_objective"`
	Industry           string `firestore:"industry"`
	Status             string `firestore:"status"`
	SampleType         string `firestore:"sample_type"`

	CreatedAt time.Time `firestore:"created_at"`
	UpdatedAt time.Time `firestore:"updated_at"`
}

func (r *Research) GetInsightResearchID() uuid.UUID {
	return uuid.MustParse(r.InsightResearchID)
}

func (r *Research) GetOrganizationID() uuid.UUID {
	return uuid.MustParse(r.OrganizationID)
}

func (r *researchStorage) GetResearch(ctx context.Context, researchID uuid.UUID) (Research, error) {
	if researchID == uuid.Nil {
		return Research{}, fmt.Errorf("research id is required")
	}

	docRef := r.fs.Collection(researchCollection).Doc(researchID.String())
	docSnap, err := docRef.Get(ctx)
	if err != nil {
		return Research{}, err
	}

	var research Research
	if err := docSnap.DataTo(&research); err != nil {
		return Research{}, err
	}

	return research, nil
}

func (r *researchStorage) ListResearchByOrganizationID(ctx context.Context, organizationID uuid.UUID) ([]Research, error) {
	if organizationID == uuid.Nil {
		return nil, fmt.Errorf("organization id is required")
	}

	iter := r.fs.Collection(researchCollection).
		Where("organization_id", "==", organizationID.String()).
		OrderBy("created_at", gcpfirestore.Asc).
		Documents(ctx)
	defer iter.Stop()

	researches := make([]Research, 0)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var research Research
		if err := doc.DataTo(&research); err != nil {
			return nil, err
		}
		if research.InsightResearchID == "" {
			research.InsightResearchID = doc.Ref.ID
		}

		researches = append(researches, research)
	}

	return researches, nil
}

func (r *researchStorage) CreateResearch(ctx context.Context, research Research) (Research, error) {
	if research.InsightResearchID == "" {
		research.InsightResearchID = uuid.New().String()
	}

	now := time.Now().Local()
	if research.CreatedAt.IsZero() {
		research.CreatedAt = now
	}
	if research.UpdatedAt.IsZero() {
		research.UpdatedAt = now
	}

	_, err := r.fs.Collection(researchCollection).Doc(research.InsightResearchID).Set(ctx, research)
	if err != nil {
		return Research{}, err
	}

	return research, nil
}

func (r *researchStorage) UpdateResearch(ctx context.Context, research Research) error {
	if research.InsightResearchID == "" {
		return fmt.Errorf("research id is required")
	}

	now := time.Now().Local()
	if research.CreatedAt.IsZero() {
		research.CreatedAt = now
	}
	research.UpdatedAt = now

	_, err := r.fs.Collection(researchCollection).Doc(research.InsightResearchID).Set(ctx, research)
	return err
}

func (r *researchStorage) DeleteResearch(ctx context.Context, researchID uuid.UUID) error {
	if researchID == uuid.Nil {
		return fmt.Errorf("research id is required")
	}

	_, err := r.fs.Collection(researchCollection).Doc(researchID.String()).Delete(ctx)
	return err
}
