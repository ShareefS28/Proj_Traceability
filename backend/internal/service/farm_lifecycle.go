package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/sta-traceability/backend/internal/domain"
)

// Actor identifies who performs an action.
type Actor struct {
	ID    uint
	Email string
}

type FarmLifecycleService struct {
	farmRepo     domain.FarmRepository
	eventRepo    domain.FarmEventRepository
	approvalRepo domain.ApprovalRequestRepository
	snapshotRepo domain.FarmSnapshotRepository
}

func NewFarmLifecycleService(
	farmRepo domain.FarmRepository,
	eventRepo domain.FarmEventRepository,
	approvalRepo domain.ApprovalRequestRepository,
	snapshotRepo domain.FarmSnapshotRepository,
) *FarmLifecycleService {
	return &FarmLifecycleService{
		farmRepo:     farmRepo,
		eventRepo:    eventRepo,
		approvalRepo: approvalRepo,
		snapshotRepo: snapshotRepo,
	}
}

// RequestStatusChange validates a transition and either applies it directly
// or opens an approval request for sensitive transitions.
// Returns the created ApprovalRequest (nil if applied directly).
func (s *FarmLifecycleService) RequestStatusChange(ctx context.Context, farmID uint, toStatus, reason string, actor Actor) (*domain.ApprovalRequest, error) {
	farm, err := s.farmRepo.FindByID(ctx, farmID)
	if err != nil {
		return nil, err
	}
	if farm == nil {
		return nil, domain.ErrFarmNotFound
	}

	if !domain.CanTransition(farm.Status, toStatus) {
		return nil, domain.ErrInvalidTransition
	}

	// Sensitive transition -> create approval request, don't apply yet.
	if domain.TransitionNeedsApproval(toStatus) {
		req := &domain.ApprovalRequest{
			EntityType:    domain.ApprovalEntityFarm,
			EntityID:      farmID,
			RequestType:   domain.ApprovalRequestStatusChange,
			OldValue:      farm.Status,
			NewValue:      toStatus,
			Reason:        reason,
			Status:        domain.ApprovalStatusPending,
			RequestedByID: actor.ID,
			RequestedBy:   actor.Email,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		if err := s.approvalRepo.Create(ctx, req); err != nil {
			return nil, err
		}
		return req, nil
	}

	// Direct transition.
	if err := s.applyStatusChange(ctx, farm, toStatus, reason, actor); err != nil {
		return nil, err
	}
	return nil, nil
}

// applyStatusChange updates the farm status, logs an event, and creates a snapshot.
func (s *FarmLifecycleService) applyStatusChange(ctx context.Context, farm *domain.Farm, toStatus, reason string, actor Actor) error {
	from := farm.Status
	farm.Status = toStatus
	if err := s.farmRepo.Update(ctx, farm); err != nil {
		return err
	}

	desc := reason
	if desc == "" {
		desc = "Status changed from " + from + " to " + toStatus
	}
	_ = s.eventRepo.Create(ctx, &domain.FarmEvent{
		FarmID:      farm.ID,
		EventType:   domain.EventStatusChanged,
		Description: desc,
		FromStatus:  from,
		ToStatus:    toStatus,
		ActorID:     actor.ID,
		ActorEmail:  actor.Email,
		CreatedAt:   time.Now(),
	})

	s.createSnapshot(ctx, farm, actor)
	return nil
}

// createSnapshot stores a versioned snapshot of the farm.
func (s *FarmLifecycleService) createSnapshot(ctx context.Context, farm *domain.Farm, actor Actor) {
	version, _ := s.snapshotRepo.LatestVersion(ctx, farm.ID)
	blob, _ := json.Marshal(farm)
	_ = s.snapshotRepo.Create(ctx, &domain.FarmSnapshot{
		FarmID:      farm.ID,
		Version:     version + 1,
		GID:         farm.GID,
		AreaRai:     farm.AreaRai,
		Status:      farm.Status,
		RiskLevel:   farm.RiskLevel,
		Snapshot:    string(blob),
		CreatedByID: actor.ID,
		CreatedBy:   actor.Email,
		CreatedAt:   time.Now(),
	})
}

// --- Events ---

func (s *FarmLifecycleService) ListEvents(ctx context.Context, farmID uint) ([]domain.FarmEvent, error) {
	return s.eventRepo.ListByFarmID(ctx, farmID)
}

// AddEvent logs a manual/additional event on a farm.
func (s *FarmLifecycleService) AddEvent(ctx context.Context, farmID uint, req domain.CreateFarmEventRequest, actor Actor) (*domain.FarmEvent, error) {
	farm, err := s.farmRepo.FindByID(ctx, farmID)
	if err != nil {
		return nil, err
	}
	if farm == nil {
		return nil, domain.ErrFarmNotFound
	}
	event := &domain.FarmEvent{
		FarmID:      farmID,
		EventType:   req.EventType,
		Description: req.Description,
		ActorID:     actor.ID,
		ActorEmail:  actor.Email,
		CreatedAt:   time.Now(),
	}
	if err := s.eventRepo.Create(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

// --- Snapshots ---

func (s *FarmLifecycleService) ListSnapshots(ctx context.Context, farmID uint) ([]domain.FarmSnapshot, error) {
	return s.snapshotRepo.ListByFarmID(ctx, farmID)
}

// --- Approvals ---

func (s *FarmLifecycleService) ListApprovals(ctx context.Context, status string) ([]domain.ApprovalRequest, error) {
	return s.approvalRepo.ListByStatus(ctx, status)
}

func (s *FarmLifecycleService) ListApprovalsPaginated(ctx context.Context, status string, q domain.PageQuery) ([]domain.ApprovalRequest, domain.PageMeta, error) {
	q = domain.NormalizePageQuery(q)
	rows, total, err := s.approvalRepo.ListByStatusPaginated(ctx, status, q)
	if err != nil {
		return nil, domain.PageMeta{}, err
	}
	return rows, domain.NewPageMeta(total, q), nil
}

func (s *FarmLifecycleService) ListFarmApprovals(ctx context.Context, farmID uint) ([]domain.ApprovalRequest, error) {
	return s.approvalRepo.ListByEntity(ctx, domain.ApprovalEntityFarm, farmID)
}

// ReviewApproval processes approve/reject/return on a pending request.
func (s *FarmLifecycleService) ReviewApproval(ctx context.Context, id uint, action, note string, actor Actor) (*domain.ApprovalRequest, error) {
	req, err := s.approvalRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, domain.ErrApprovalNotFound
	}
	if req.Status != domain.ApprovalStatusPending {
		return nil, domain.ErrApprovalNotPending
	}

	now := time.Now()
	req.ReviewedByID = &actor.ID
	req.ReviewedBy = actor.Email
	req.ReviewNote = note
	req.ReviewedAt = &now
	req.UpdatedAt = now

	switch action {
	case "approve":
		req.Status = domain.ApprovalStatusApproved
		// Apply the farm status change now.
		if req.EntityType == domain.ApprovalEntityFarm && req.RequestType == domain.ApprovalRequestStatusChange {
			farm, err := s.farmRepo.FindByID(ctx, req.EntityID)
			if err != nil {
				return nil, err
			}
			if farm == nil {
				return nil, domain.ErrFarmNotFound
			}
			if err := s.applyStatusChange(ctx, farm, req.NewValue, req.Reason, actor); err != nil {
				return nil, err
			}
		}
	case "reject":
		req.Status = domain.ApprovalStatusRejected
	case "return":
		req.Status = domain.ApprovalStatusReturned
	default:
		return nil, domain.ErrInvalidAction
	}

	if err := s.approvalRepo.Update(ctx, req); err != nil {
		return nil, err
	}
	return req, nil
}
