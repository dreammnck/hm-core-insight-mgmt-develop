package access

import (
	"context"
	"errors"
	"fmt"
	"time"

	gcpfirestore "cloud.google.com/go/firestore"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"
)

type FlowStorage interface {
	GetFlow(ctx context.Context, flowID string) (Flow, error)
	ListFlowsByResearchID(ctx context.Context, researchID string) ([]Flow, error)
	BulkCreateFlows(ctx context.Context, flows []Flow) ([]Flow, error)
	GetFlowByResearchIDAndOrderNo(ctx context.Context, researchID string, orderNo int) (Flow, error)
	GetFlowByResearchID(ctx context.Context, researchID string) ([]Flow, error)
}

var _ FlowStorage = (*flowStorage)(nil)

type flowStorage struct {
	fs *gcpfirestore.Client
}

const flowCollection = "flow"

var ErrFlowNotFound = errors.New("flow not found")

func NewFlowStorage(fs *gcpfirestore.Client) FlowStorage {
	return &flowStorage{
		fs: fs,
	}
}

type Flow struct {
	FlowID     string    `firestore:"flow_id"`
	ResearchID string    `firestore:"research_id"`
	FlowKey    string    `firestore:"flow_key"`
	OrderNo    int       `firestore:"order_no"`
	CreatedAt  time.Time `firestore:"created_at"`
}

func (f *Flow) GetFlowID() uuid.UUID {
	return uuid.MustParse(f.FlowID)
}

func (f *Flow) GetResearchID() uuid.UUID {
	return uuid.MustParse(f.ResearchID)
}

func (s *flowStorage) GetFlow(ctx context.Context, flowID string) (Flow, error) {
	if flowID == "" {
		return Flow{}, fmt.Errorf("flow id is required")
	}

	doc, err := s.fs.Collection(flowCollection).Doc(flowID).Get(ctx)
	if err != nil {
		return Flow{}, err
	}

	var flow Flow
	if err := doc.DataTo(&flow); err != nil {
		return Flow{}, err
	}
	if flow.FlowID == "" {
		flow.FlowID = flowID
	}

	return flow, nil
}

func (s *flowStorage) ListFlowsByResearchID(ctx context.Context, researchID string) ([]Flow, error) {
	if researchID == "" {
		return nil, fmt.Errorf("research id is required")
	}

	iter := s.fs.Collection(flowCollection).
		Where("research_id", "==", researchID).
		OrderBy("order_no", gcpfirestore.Asc).
		Documents(ctx)
	defer iter.Stop()

	flows := make([]Flow, 0)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var flow Flow
		if err := doc.DataTo(&flow); err != nil {
			return nil, err
		}
		if flow.FlowID == "" {
			flow.FlowID = doc.Ref.ID
		}

		flows = append(flows, flow)
	}

	return flows, nil
}

func (s *flowStorage) GetFlowByResearchIDAndOrderNo(ctx context.Context, researchID string, orderNo int) (Flow, error) {
	if researchID == "" {
		return Flow{}, fmt.Errorf("research id is required")
	}
	if orderNo <= 0 {
		return Flow{}, fmt.Errorf("order no is required")
	}

	iter := s.fs.Collection(flowCollection).
		Where("research_id", "==", researchID).
		Where("order_no", "==", orderNo).
		Limit(1).
		Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err == iterator.Done {
		return Flow{}, ErrFlowNotFound
	}
	if err != nil {
		return Flow{}, err
	}

	var flow Flow
	if err := doc.DataTo(&flow); err != nil {
		return Flow{}, err
	}
	if flow.FlowID == "" {
		flow.FlowID = doc.Ref.ID
	}

	return flow, nil
}

func (s *flowStorage) BulkCreateFlows(ctx context.Context, flows []Flow) ([]Flow, error) {
	if len(flows) == 0 {
		return flows, nil
	}

	now := time.Now().Local()
	bw := s.fs.BulkWriter(ctx)
	defer bw.End()

	for i := range flows {
		flow := &flows[i]

		if flow.FlowID == "" {
			flow.FlowID = uuid.New().String()
		}
		if flow.CreatedAt.IsZero() {
			flow.CreatedAt = now
		}

		docRef := s.fs.
			Collection(flowCollection).
			Doc(flow.FlowID)

		bw.Set(docRef, flow)
	}

	return flows, nil
}

func (s *flowStorage) GetFlowByResearchID(ctx context.Context, researchID string) ([]Flow, error) {
	if researchID == "" {
		return nil, fmt.Errorf("research id is required")
	}

	iter := s.fs.Collection(flowCollection).
		Where("research_id", "==", researchID).
		Documents(ctx)
	defer iter.Stop()

	flows := make([]Flow, 0)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var flow Flow
		if err := doc.DataTo(&flow); err != nil {
			return nil, err
		}
		if flow.FlowID == "" {
			flow.FlowID = doc.Ref.ID
		}

		flows = append(flows, flow)
	}

	return flows, nil
}
