package access

import (
	"context"
	"time"

	gcpfirestore "cloud.google.com/go/firestore"
	"github.com/google/uuid"
)

type ResearchReader interface {
	GetResearch(ctx context.Context, researchID uuid.UUID) (ResearchSnapshot, error)
}

var _ ResearchReader = (*researchReaderStorage)(nil)

type researchReaderStorage struct {
	fs *gcpfirestore.Client
}

const researchCollection = "insight_research"

func NewResearchReaderStorage(fs *gcpfirestore.Client) ResearchReader {
	return &researchReaderStorage{
		fs: fs,
	}
}

/*
{
  "insight_research_id": "uuid",
	"organization_id": "uuid",
	"product_description": "A mobile app for online shopping",
	"product_objective": "To provide a seamless shopping experience",
	"status": "ACTIVE",
  "created_at": "2026-01-20T09:00:00Z",
  "updated_at": "2026-01-20T09:00:00Z"
}
*/

type ResearchSnapshot struct {
	InsightResearchID string `firestore:"insight_research_id"`
	OrganizationID    string `firestore:"organization_id"`

	ProductDescription string `firestore:"product_description"`
	ProductObjective   string `firestore:"product_objective"`
	Status             string `firestore:"status"`

	CreatedAt time.Time `firestore:"created_at"`
	UpdatedAt time.Time `firestore:"updated_at"`
}

func (r *researchReaderStorage) GetResearch(ctx context.Context, researchID uuid.UUID) (ResearchSnapshot, error) {
	docRef := r.fs.Collection(researchCollection).Doc(researchID.String())
	docSnap, err := docRef.Get(ctx)
	if err != nil {
		return ResearchSnapshot{}, err
	}

	var research ResearchSnapshot
	if err := docSnap.DataTo(&research); err != nil {
		return ResearchSnapshot{}, err
	}

	return research, nil
}
