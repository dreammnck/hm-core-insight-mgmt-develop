package access

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	gcpfirestore "cloud.google.com/go/firestore"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"
)

type suggestionStorage struct {
	fs *gcpfirestore.Client
}

type SuggestionStorage interface {
	CreateSuggestion(ctx context.Context, suggestionDocument SuggestionDocument) error
	GetByInsightResearchId(ctx context.Context, insightResearchId uuid.UUID) (*SuggestionDocument, error)
}

var _ SuggestionStorage = (*suggestionStorage)(nil)

func NewSuggestionStorage(fs *gcpfirestore.Client) *suggestionStorage {
	return &suggestionStorage{fs: fs}
}

const (
	suggestionCollection = "suggestion"
)

type SuggestionDocument struct {
	InsightResearchId string       `firestore:"insight_research_id" json:"insightResearchId"`
	SuggestionId      string       `firestore:"suggestion_id" json:"suggestionId"`
	Suggestions       []Suggestion `firestore:"suggestions" json:"suggestions"`
	Trends            []Trend      `firestore:"trends" json:"trends"`
	CreatedAt         time.Time    `firestore:"created_at" json:"createdAt"`
	UpdatedAt         time.Time    `firestore:"updated_at" json:"updatedAt"`
	DeletedAt         time.Time    `firestore:"deleted_at" json:"deletedAt"`
}

type Suggestion struct {
	PersonaId        string   `firestore:"personaId" json:"personaId"`
	DesignSuggestion []string `firestore:"design_suggestion" json:"designSuggestion"`
	Images           []string `firestore:"images" json:"images"`
}

type Trend struct {
	RelatedTrend string `json:"relatedTrend"`
	Reference    string `json:"reference"`
}

func (s *suggestionStorage) CreateSuggestion(ctx context.Context, suggestionDocument SuggestionDocument) error {

	now := time.Now().Local()

	if suggestionDocument.SuggestionId == "" {
		suggestionDocument.SuggestionId = uuid.Must(uuid.NewV7()).String()
	}

	if suggestionDocument.CreatedAt.IsZero() {
		suggestionDocument.CreatedAt = now
	}
	if suggestionDocument.UpdatedAt.IsZero() {
		suggestionDocument.UpdatedAt = now
	}

	slog.Debug(fmt.Sprintf("suggestion %v", suggestionDocument))
	_, err := s.fs.Collection(suggestionCollection).Doc(suggestionDocument.SuggestionId).Set(ctx, &suggestionDocument)
	if err != nil {
		return err
	}
	return nil
}

func (s *suggestionStorage) GetByInsightResearchId(ctx context.Context, insightResearchId uuid.UUID) (*SuggestionDocument, error) {

	query := s.fs.Collection(suggestionCollection).Where("insight_research_id", "==", insightResearchId.String()).Limit(1)
	iter := query.Documents(ctx)
	defer iter.Stop()

	docSnap, err := iter.Next()
	if err == iterator.Done {
		return nil, fmt.Errorf("no matching documents found")
	}
	if err != nil {
		return nil, err
	}

	var suggestionDoc SuggestionDocument
	if err := docSnap.DataTo(&suggestionDoc); err != nil {
		return nil, err
	}

	return &suggestionDoc, nil
}
