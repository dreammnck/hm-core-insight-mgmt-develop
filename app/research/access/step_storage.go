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

type StepStorage interface {
	GetStep(ctx context.Context, stepID string) (Step, error)
	ListStepsByFlowID(ctx context.Context, flowID string) ([]Step, error)
	BulkCreateSteps(ctx context.Context, steps []Step) ([]Step, error)
	CompleteStep(ctx context.Context, stepID string) error
	SaveStepAsset(ctx context.Context, step Step) error
	UpdateStepStatus(ctx context.Context, stepID string, status string) error
	GetStepByFlowIDAndOrderNo(ctx context.Context, flowID string, orderNo int) (Step, error)
}

var _ StepStorage = (*stepStorage)(nil)

type stepStorage struct {
	fs *gcpfirestore.Client
}

const stepCollection = "step"

const (
	StepStatusLocked    = "LOCKED"
	StepStatusReady     = "READY"
	StepStatusCompleted = "COMPLETED"
)

var ErrStepNotFound = errors.New("step not found")

func NewStepStorage(fs *gcpfirestore.Client) StepStorage {
	return &stepStorage{
		fs: fs,
	}
}

type Step struct {
	StepID     string     `firestore:"step_id"`
	FlowID     string     `firestore:"flow_id"`
	StepKey    string     `firestore:"step_key"`
	OrderNo    int        `firestore:"order_no"`
	ObjectKey  *string    `firestore:"object_key,omitempty"`
	MimeType   *string    `firestore:"mime_type,omitempty"`
	FileSize   *int       `firestore:"file_size,omitempty"`
	Status     string     `firestore:"status"`
	CreatedAt  time.Time  `firestore:"created_at"`
	UploadedAt *time.Time `firestore:"uploaded_at,omitempty"`
}

func (s *stepStorage) GetStep(ctx context.Context, stepID string) (Step, error) {
	if stepID == "" {
		return Step{}, fmt.Errorf("step id is required")
	}

	doc, err := s.fs.Collection(stepCollection).Doc(stepID).Get(ctx)
	if err != nil {
		return Step{}, err
	}

	var step Step
	if err := doc.DataTo(&step); err != nil {
		return Step{}, err
	}
	if step.StepID == "" {
		step.StepID = stepID
	}

	return step, nil
}

func (s *stepStorage) ListStepsByFlowID(ctx context.Context, flowID string) ([]Step, error) {
	if flowID == "" {
		return nil, fmt.Errorf("flow id is required")
	}

	iter := s.fs.Collection(stepCollection).
		Where("flow_id", "==", flowID).
		OrderBy("order_no", gcpfirestore.Asc).
		Documents(ctx)
	defer iter.Stop()

	steps := make([]Step, 0)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		var step Step
		if err := doc.DataTo(&step); err != nil {
			return nil, err
		}
		if step.StepID == "" {
			step.StepID = doc.Ref.ID
		}

		steps = append(steps, step)
	}

	return steps, nil
}

func (s *stepStorage) BulkCreateSteps(ctx context.Context, steps []Step) ([]Step, error) {
	if len(steps) == 0 {
		return steps, nil
	}

	now := time.Now().Local()
	bw := s.fs.BulkWriter(ctx)
	defer bw.End()

	for i := range steps {
		step := &steps[i]

		if step.StepID == "" {
			step.StepID = uuid.New().String()
		}
		if step.CreatedAt.IsZero() {
			step.CreatedAt = now
		}

		docRef := s.fs.
			Collection(stepCollection).
			Doc(step.StepID)

		bw.Set(docRef, step)
	}

	return steps, nil
}

func (s *stepStorage) CompleteStep(ctx context.Context, stepID string) error {
	if stepID == "" {
		return fmt.Errorf("step id is required")
	}

	now := time.Now()
	_, err := s.fs.Collection(stepCollection).Doc(stepID).Update(
		ctx,
		[]gcpfirestore.Update{
			{Path: "status", Value: StepStatusCompleted},
			{Path: "uploaded_at", Value: now},
		},
	)
	return err
}

func (s *stepStorage) SaveStepAsset(ctx context.Context, step Step) error {
	if step.StepID == "" {
		return fmt.Errorf("step id is required")
	}

	now := time.Now()
	_, err := s.fs.Collection(stepCollection).Doc(step.StepID).Update(
		ctx,
		[]gcpfirestore.Update{
			{Path: "object_key", Value: step.ObjectKey},
			{Path: "mime_type", Value: step.MimeType},
			{Path: "file_size", Value: step.FileSize},
			{Path: "status", Value: StepStatusCompleted},
			{Path: "uploaded_at", Value: now},
		},
	)
	return err
}

func (s *stepStorage) UpdateStepStatus(ctx context.Context, stepID string, status string) error {
	if stepID == "" {
		return fmt.Errorf("step id is required")
	}
	if status == "" {
		return fmt.Errorf("status is required")
	}

	_, err := s.fs.Collection(stepCollection).Doc(stepID).Update(
		ctx,
		[]gcpfirestore.Update{{Path: "status", Value: status}},
	)
	return err
}

func (s *stepStorage) GetStepByFlowIDAndOrderNo(ctx context.Context, flowID string, orderNo int) (Step, error) {
	if flowID == "" {
		return Step{}, fmt.Errorf("flow id is required")
	}
	if orderNo <= 0 {
		return Step{}, fmt.Errorf("order no is required")
	}

	iter := s.fs.Collection(stepCollection).
		Where("flow_id", "==", flowID).
		Where("order_no", "==", orderNo).
		Limit(1).
		Documents(ctx)
	defer iter.Stop()

	doc, err := iter.Next()
	if err == iterator.Done {
		return Step{}, ErrStepNotFound
	}
	if err != nil {
		return Step{}, err
	}

	var step Step
	if err := doc.DataTo(&step); err != nil {
		return Step{}, err
	}
	if step.StepID == "" {
		step.StepID = doc.Ref.ID
	}

	return step, nil
}
