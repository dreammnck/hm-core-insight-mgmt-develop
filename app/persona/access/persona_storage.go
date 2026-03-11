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

type PersonaStorage interface {
	GetPersona(ctx context.Context, personaID uuid.UUID) (Persona, error)
	ListPersonas(ctx context.Context, insightResearchID uuid.UUID) ([]Persona, error)
	CreatePersona(ctx context.Context, persona Persona) (Persona, error)
	BulkCreatePersonas(ctx context.Context, personas []Persona) error
	UpdatePersona(ctx context.Context, persona Persona) error
	CountPersonas(ctx context.Context) (int64, error)
	DeletePersona(ctx context.Context, personaID uuid.UUID) error
}

var _ PersonaStorage = (*personaStorage)(nil)

type personaStorage struct {
	fs *gcpfirestore.Client
}

const personaCollection = "persona"

func NewPersonaStorage(fs *gcpfirestore.Client) PersonaStorage {
	return &personaStorage{
		fs: fs,
	}
}

/*
{
	"persona_id": "uuid",
	"insight_research_id": "uuid",
	"generated_persona_output": {
		"persona_description": "string",
		"goals": ["string"],
		"frustrations_pain_points": ["string"],
		"product_usage_behaviors": ["string"],
	},
	"created_at": "2026-01-20T10:00:00+07:00",
	"updated_at": "2026-01-20T10:00:00+07:00"
}
*/

type Persona struct {
	PersonaID string `json:"personaId" firestore:"persona_id"`

	InsightResearchID string `json:"insightResearchId" firestore:"insight_research_id"`

	ImageKey               string   `json:"imageKey" firestore:"image_key"`
	PersonaName            string   `json:"personaName" firestore:"persona_name"`
	AgeRange               string   `json:"ageRange" firestore:"age_range"`
	PersonaDescription     string   `json:"personaDescription" firestore:"persona_description"`
	Goals                  []string `json:"goals" firestore:"goals"`
	FrustrationsPainPoints []string `json:"frustrationsPainPoints" firestore:"frustrations_pain_points"`
	ProductUsageBehaviors  []string `json:"productUsageBehaviors" firestore:"product_usage_behaviors"`

	CreatedAt time.Time `json:"createdAt" firestore:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" firestore:"updated_at"`
}

func (s *personaStorage) BulkCreatePersonas(ctx context.Context, personas []Persona) error {
	if len(personas) == 0 {
		return nil
	}

	now := time.Now().Local()
	bw := s.fs.BulkWriter(ctx)
	defer bw.End()

	for i := range personas {
		persona := &personas[i]

		if persona.PersonaID == "" {
			persona.PersonaID = uuid.New().String()
		}
		if persona.CreatedAt.IsZero() {
			persona.CreatedAt = now
		}
		if persona.UpdatedAt.IsZero() {
			persona.UpdatedAt = now
		}

		docRef := s.fs.
			Collection(personaCollection).
			Doc(persona.PersonaID)

		bw.Set(docRef, persona)
	}

	return nil
}

func (s *personaStorage) CreatePersona(ctx context.Context, persona Persona) (Persona, error) {
	if persona.PersonaID == "" {
		persona.PersonaID = uuid.New().String()
	}

	now := time.Now().Local()
	if persona.CreatedAt.IsZero() {
		persona.CreatedAt = now
	}
	if persona.UpdatedAt.IsZero() {
		persona.UpdatedAt = now
	}

	_, err := s.fs.Collection(personaCollection).Doc(persona.PersonaID).Set(ctx, persona)
	if err != nil {
		return Persona{}, err
	}

	return persona, nil
}

func (s *personaStorage) CountPersonas(ctx context.Context) (int64, error) {
	q := s.fs.Collection(personaCollection)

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

func (s *personaStorage) GetPersona(ctx context.Context, personaID uuid.UUID) (Persona, error) {
	if personaID == uuid.Nil {
		return Persona{}, fmt.Errorf("persona id is required")
	}

	doc, err := s.fs.Collection(personaCollection).Doc(personaID.String()).Get(ctx)
	if err != nil {
		return Persona{}, err
	}

	var persona Persona
	if err := doc.DataTo(&persona); err != nil {
		return Persona{}, err
	}
	if persona.PersonaID == "" {
		persona.PersonaID = personaID.String()
	}

	return persona, nil
}

func (s *personaStorage) ListPersonas(ctx context.Context, insightResearchID uuid.UUID) ([]Persona, error) {
	if insightResearchID == uuid.Nil {
		return nil, fmt.Errorf("insight research id is required")
	}

	iter := s.fs.Collection(personaCollection).
		Where("insight_research_id", "==", insightResearchID.String()).
		Documents(ctx)
	defer iter.Stop()

	personas := make([]Persona, 0)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var persona Persona
		if err := doc.DataTo(&persona); err != nil {
			return nil, err
		}
		if persona.PersonaID == "" {
			if parsedID, err := uuid.Parse(doc.Ref.ID); err == nil {
				persona.PersonaID = parsedID.String()
			}
		}

		personas = append(personas, persona)
	}

	return personas, nil
}

func (s *personaStorage) UpdatePersona(ctx context.Context, persona Persona) error {
	if persona.PersonaID == "" {
		return fmt.Errorf("persona id is required")
	}

	now := time.Now().Local()
	if persona.CreatedAt.IsZero() {
		persona.CreatedAt = now
	}
	persona.UpdatedAt = now

	_, err := s.fs.Collection(personaCollection).Doc(persona.PersonaID).Set(ctx, persona)
	return err
}

func (s *personaStorage) DeletePersona(ctx context.Context, personaID uuid.UUID) error {
	if personaID == uuid.Nil {
		return fmt.Errorf("persona id is required")
	}

	_, err := s.fs.Collection(personaCollection).Doc(personaID.String()).Delete(ctx)
	return err
}
