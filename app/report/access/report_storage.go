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

type reportStorage struct {
	fs *gcpfirestore.Client
}

type ReportStorage interface {
	CreateReport(ctx context.Context, summaryReport InsightReport) error
	GetByInsightResearchId(ctx context.Context, insightResearchId uuid.UUID) (*InsightReport, error)
}

var _ ReportStorage = (*reportStorage)(nil)

func NewReportStorageStorage(fs *gcpfirestore.Client) *reportStorage {
	return &reportStorage{fs: fs}
}

const (
	reportCollection = "report"
)

type InsightReport struct {
	InsightResearchId string       `firestore:"insight_research_id" json:"insightResearchId"`
	InsightReportId   string       `firestore:"insight_report_id" json:"insightReportId"`
	KeyInsights       []KeyInsight `firestore:"key_insights" json:"keyInsights"`
	CreatedAt         time.Time    `firestore:"created_at" json:"createdAt"`
	UpdatedAt         time.Time    `firestore:"updated_at" json:"updatedAt"`
	DeletedAt         time.Time    `firestore:"deleted_at" json:"deletedAt"`
}

type KeyInsight struct {
	PersonaId         string           `firestore:"persona_id" json:"personaId"`
	Summary           string           `firestore:"summary" json:"summary"`
	Statement         string           `firestore:"statement" json:"statement"`
	StrategicTension  StrategicTension `firestore:"strategic_tension" json:"strategicTension"`
	ShortTermPlanning TermPlaning      `firestore:"short_term_planning" json:"shortTermPlanning"`
	MidTermPlanning   TermPlaning      `firestore:"mid_term_planning" json:"midTermPlanning"`
	LongTermPlanning  TermPlaning      `firestore:"long_term_planning" json:"longTermPlanning"`
}

type StrategicTension struct {
	GrowthGoal string `firestore:"growth_goal" json:"growthGoal"`
	CoreValue  string `firestore:"core_value" json:"coreValue"`
	Resolution string `firestore:"resolution" json:"resolution"`
}

type TermPlaning struct {
	TimeFrame           string   `firestore:"time_frame" json:"timeFrame"`
	Focus               string   `firestore:"focus" json:"focus"`
	FromInsightToAction string   `firestore:"from_insight_to_action" json:"fromInsightToAction"`
	Suggestion          []string `firestore:"suggestion" json:"suggestion"`
	Metric              []string `firestore:"metric" json:"metric"`
	Limitation          []string `firestore:"limitation" json:"limitation"`
	Ref                 []string `firestore:"ref" json:"ref"`
}

func (r *reportStorage) CreateReport(ctx context.Context, insightReport InsightReport) error {

	now := time.Now().Local()

	if insightReport.InsightReportId == "" {
		insightReport.InsightReportId = uuid.Must(uuid.NewV7()).String()
	}

	if insightReport.CreatedAt.IsZero() {
		insightReport.CreatedAt = now
	}
	if insightReport.UpdatedAt.IsZero() {
		insightReport.UpdatedAt = now
	}

	slog.Debug(fmt.Sprintf("insight report %v", insightReport))
	_, err := r.fs.Collection(reportCollection).Doc(insightReport.InsightReportId).Set(ctx, &insightReport)
	if err != nil {
		return err
	}
	return nil
}

func (h *reportStorage) GetByInsightResearchId(ctx context.Context, insightResearchId uuid.UUID) (*InsightReport, error) {

	query := h.fs.Collection(reportCollection).Where("insight_research_id", "==", insightResearchId.String()).Limit(1)
	iter := query.Documents(ctx)
	defer iter.Stop()

	docSnap, err := iter.Next()
	if err == iterator.Done {
		return nil, fmt.Errorf("no matching documents found")
	}
	if err != nil {
		return nil, err
	}

	var insightReport InsightReport
	if err := docSnap.DataTo(&insightReport); err != nil {
		return nil, err
	}

	return &insightReport, nil
}
