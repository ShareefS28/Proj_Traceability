package service

import (
	"context"
	"testing"

	"github.com/sta-traceability/backend/internal/domain"
)

// --- Mocks ---

type mockFarmRepo struct {
	farms map[uint]*domain.Farm
}

func (m *mockFarmRepo) FindByID(_ context.Context, id uint) (*domain.Farm, error) {
	return m.farms[id], nil
}
func (m *mockFarmRepo) FindByGID(_ context.Context, gid string) (*domain.Farm, error) {
	for _, f := range m.farms {
		if f.GID == gid {
			return f, nil
		}
	}
	return nil, nil
}
func (m *mockFarmRepo) List(_ context.Context) ([]domain.Farm, error) { return nil, nil }
func (m *mockFarmRepo) ListPaginated(_ context.Context, _ domain.PageQuery) ([]domain.Farm, int64, error) {
	return nil, 0, nil
}
func (m *mockFarmRepo) CountByGIDPrefix(_ context.Context, _ string) (int64, error) {
	return 0, nil
}
func (m *mockFarmRepo) Create(_ context.Context, f *domain.Farm) error {
	m.farms[f.ID] = f
	return nil
}
func (m *mockFarmRepo) Update(_ context.Context, f *domain.Farm) error {
	m.farms[f.ID] = f
	return nil
}
func (m *mockFarmRepo) Delete(_ context.Context, id uint) error {
	delete(m.farms, id)
	return nil
}

type mockEventRepo struct {
	events []*domain.FarmEvent
}

func (m *mockEventRepo) Create(_ context.Context, e *domain.FarmEvent) error {
	m.events = append(m.events, e)
	return nil
}
func (m *mockEventRepo) ListByFarmID(_ context.Context, farmID uint) ([]domain.FarmEvent, error) {
	var out []domain.FarmEvent
	for _, e := range m.events {
		if e.FarmID == farmID {
			out = append(out, *e)
		}
	}
	return out, nil
}

func (m *mockEventRepo) ListRecent(_ context.Context, limit int) ([]domain.FarmEvent, error) {
	var out []domain.FarmEvent
	for i, e := range m.events {
		if i >= limit {
			break
		}
		out = append(out, *e)
	}
	return out, nil
}

type mockApprovalRepo struct {
	reqs   map[uint]*domain.ApprovalRequest
	nextID uint
}

func (m *mockApprovalRepo) Create(_ context.Context, r *domain.ApprovalRequest) error {
	m.nextID++
	r.ID = m.nextID
	m.reqs[r.ID] = r
	return nil
}
func (m *mockApprovalRepo) FindByID(_ context.Context, id uint) (*domain.ApprovalRequest, error) {
	return m.reqs[id], nil
}
func (m *mockApprovalRepo) ListByStatus(_ context.Context, status string) ([]domain.ApprovalRequest, error) {
	var out []domain.ApprovalRequest
	for _, r := range m.reqs {
		if status == "" || r.Status == status {
			out = append(out, *r)
		}
	}
	return out, nil
}
func (m *mockApprovalRepo) ListByStatusPaginated(_ context.Context, status string, q domain.PageQuery) ([]domain.ApprovalRequest, int64, error) {
	var filtered []domain.ApprovalRequest
	for _, r := range m.reqs {
		if status == "" || r.Status == status {
			filtered = append(filtered, *r)
		}
	}
	total := int64(len(filtered))
	start := q.Offset()
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + q.Limit()
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[start:end], total, nil
}
func (m *mockApprovalRepo) ListByEntity(_ context.Context, entityType string, entityID uint) ([]domain.ApprovalRequest, error) {
	var out []domain.ApprovalRequest
	for _, r := range m.reqs {
		if r.EntityType == entityType && r.EntityID == entityID {
			out = append(out, *r)
		}
	}
	return out, nil
}
func (m *mockApprovalRepo) Update(_ context.Context, r *domain.ApprovalRequest) error {
	m.reqs[r.ID] = r
	return nil
}

type mockSnapshotRepo struct {
	snaps []*domain.FarmSnapshot
}

func (m *mockSnapshotRepo) Create(_ context.Context, s *domain.FarmSnapshot) error {
	m.snaps = append(m.snaps, s)
	return nil
}
func (m *mockSnapshotRepo) ListByFarmID(_ context.Context, farmID uint) ([]domain.FarmSnapshot, error) {
	var out []domain.FarmSnapshot
	for _, s := range m.snaps {
		if s.FarmID == farmID {
			out = append(out, *s)
		}
	}
	return out, nil
}
func (m *mockSnapshotRepo) LatestVersion(_ context.Context, farmID uint) (int, error) {
	v := 0
	for _, s := range m.snaps {
		if s.FarmID == farmID && s.Version > v {
			v = s.Version
		}
	}
	return v, nil
}

// --- Helpers ---

func newTestLifecycleService(farmStatus string) (*FarmLifecycleService, *mockFarmRepo, *mockEventRepo, *mockApprovalRepo, *mockSnapshotRepo) {
	farmRepo := &mockFarmRepo{farms: map[uint]*domain.Farm{
		1: {ID: 1, GID: "F-001", Status: farmStatus},
	}}
	eventRepo := &mockEventRepo{}
	approvalRepo := &mockApprovalRepo{reqs: map[uint]*domain.ApprovalRequest{}}
	snapshotRepo := &mockSnapshotRepo{}
	svc := NewFarmLifecycleService(farmRepo, eventRepo, approvalRepo, snapshotRepo)
	return svc, farmRepo, eventRepo, approvalRepo, snapshotRepo
}

var testActor = Actor{ID: 42, Email: "reviewer@sta.com"}

// --- Tests ---

func TestRequestStatusChange_DirectTransition(t *testing.T) {
	// draft -> pending_verification is a direct (non-approval) transition
	svc, farmRepo, eventRepo, _, snapshotRepo := newTestLifecycleService(domain.FarmStatusDraft)

	req, err := svc.RequestStatusChange(context.Background(), 1, domain.FarmStatusPendingVerify, "ready", testActor)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req != nil {
		t.Fatalf("expected no approval request for direct transition, got %+v", req)
	}
	if farmRepo.farms[1].Status != domain.FarmStatusPendingVerify {
		t.Errorf("farm status = %q, want %q", farmRepo.farms[1].Status, domain.FarmStatusPendingVerify)
	}
	if len(eventRepo.events) != 1 {
		t.Errorf("expected 1 event logged, got %d", len(eventRepo.events))
	}
	if len(snapshotRepo.snaps) != 1 {
		t.Errorf("expected 1 snapshot created, got %d", len(snapshotRepo.snaps))
	}
}

func TestRequestStatusChange_NeedsApproval(t *testing.T) {
	// pending_verification -> approved requires approval; farm must NOT change yet
	svc, farmRepo, eventRepo, approvalRepo, snapshotRepo := newTestLifecycleService(domain.FarmStatusPendingVerify)

	req, err := svc.RequestStatusChange(context.Background(), 1, domain.FarmStatusApproved, "looks good", testActor)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req == nil {
		t.Fatal("expected an approval request to be created")
	}
	if req.Status != domain.ApprovalStatusPending {
		t.Errorf("approval status = %q, want pending", req.Status)
	}
	if farmRepo.farms[1].Status != domain.FarmStatusPendingVerify {
		t.Errorf("farm status changed prematurely to %q", farmRepo.farms[1].Status)
	}
	if len(eventRepo.events) != 0 {
		t.Errorf("no event should be logged before approval, got %d", len(eventRepo.events))
	}
	if len(snapshotRepo.snaps) != 0 {
		t.Errorf("no snapshot should be created before approval, got %d", len(snapshotRepo.snaps))
	}
	if len(approvalRepo.reqs) != 1 {
		t.Errorf("expected 1 approval request stored, got %d", len(approvalRepo.reqs))
	}
}

func TestRequestStatusChange_InvalidTransition(t *testing.T) {
	// draft -> active is not allowed
	svc, _, _, _, _ := newTestLifecycleService(domain.FarmStatusDraft)

	_, err := svc.RequestStatusChange(context.Background(), 1, domain.FarmStatusActive, "", testActor)
	if err != domain.ErrInvalidTransition {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}

func TestRequestStatusChange_FarmNotFound(t *testing.T) {
	svc, _, _, _, _ := newTestLifecycleService(domain.FarmStatusDraft)

	_, err := svc.RequestStatusChange(context.Background(), 999, domain.FarmStatusPendingVerify, "", testActor)
	if err != domain.ErrFarmNotFound {
		t.Fatalf("expected ErrFarmNotFound, got %v", err)
	}
}

func TestReviewApproval_Approve_AppliesChange(t *testing.T) {
	svc, farmRepo, eventRepo, _, snapshotRepo := newTestLifecycleService(domain.FarmStatusPendingVerify)

	// Create the pending approval first.
	req, _ := svc.RequestStatusChange(context.Background(), 1, domain.FarmStatusApproved, "verified", testActor)

	reviewed, err := svc.ReviewApproval(context.Background(), req.ID, "approve", "ok", testActor)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reviewed.Status != domain.ApprovalStatusApproved {
		t.Errorf("approval status = %q, want approved", reviewed.Status)
	}
	if farmRepo.farms[1].Status != domain.FarmStatusApproved {
		t.Errorf("farm status = %q, want approved after approval", farmRepo.farms[1].Status)
	}
	if len(eventRepo.events) != 1 {
		t.Errorf("expected 1 event after approval, got %d", len(eventRepo.events))
	}
	if len(snapshotRepo.snaps) != 1 {
		t.Errorf("expected 1 snapshot after approval, got %d", len(snapshotRepo.snaps))
	}
}

func TestReviewApproval_Reject_DoesNotApply(t *testing.T) {
	svc, farmRepo, _, _, _ := newTestLifecycleService(domain.FarmStatusPendingVerify)
	req, _ := svc.RequestStatusChange(context.Background(), 1, domain.FarmStatusApproved, "verified", testActor)

	reviewed, err := svc.ReviewApproval(context.Background(), req.ID, "reject", "not enough evidence", testActor)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reviewed.Status != domain.ApprovalStatusRejected {
		t.Errorf("approval status = %q, want rejected", reviewed.Status)
	}
	if farmRepo.farms[1].Status != domain.FarmStatusPendingVerify {
		t.Errorf("farm status should stay pending_verification, got %q", farmRepo.farms[1].Status)
	}
}

func TestReviewApproval_Return(t *testing.T) {
	svc, _, _, _, _ := newTestLifecycleService(domain.FarmStatusPendingVerify)
	req, _ := svc.RequestStatusChange(context.Background(), 1, domain.FarmStatusApproved, "verified", testActor)

	reviewed, err := svc.ReviewApproval(context.Background(), req.ID, "return", "please attach photos", testActor)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reviewed.Status != domain.ApprovalStatusReturned {
		t.Errorf("approval status = %q, want returned", reviewed.Status)
	}
}

func TestReviewApproval_InvalidAction(t *testing.T) {
	svc, _, _, _, _ := newTestLifecycleService(domain.FarmStatusPendingVerify)
	req, _ := svc.RequestStatusChange(context.Background(), 1, domain.FarmStatusApproved, "verified", testActor)

	_, err := svc.ReviewApproval(context.Background(), req.ID, "explode", "", testActor)
	if err != domain.ErrInvalidAction {
		t.Fatalf("expected ErrInvalidAction, got %v", err)
	}
}

func TestReviewApproval_NotFound(t *testing.T) {
	svc, _, _, _, _ := newTestLifecycleService(domain.FarmStatusPendingVerify)

	_, err := svc.ReviewApproval(context.Background(), 12345, "approve", "", testActor)
	if err != domain.ErrApprovalNotFound {
		t.Fatalf("expected ErrApprovalNotFound, got %v", err)
	}
}

func TestReviewApproval_AlreadyReviewed(t *testing.T) {
	svc, _, _, _, _ := newTestLifecycleService(domain.FarmStatusPendingVerify)
	req, _ := svc.RequestStatusChange(context.Background(), 1, domain.FarmStatusApproved, "verified", testActor)

	// First approval succeeds.
	if _, err := svc.ReviewApproval(context.Background(), req.ID, "approve", "", testActor); err != nil {
		t.Fatalf("first review failed: %v", err)
	}
	// Second review on the same request must fail.
	_, err := svc.ReviewApproval(context.Background(), req.ID, "approve", "", testActor)
	if err != domain.ErrApprovalNotPending {
		t.Fatalf("expected ErrApprovalNotPending, got %v", err)
	}
}

func TestAddEvent(t *testing.T) {
	svc, _, eventRepo, _, _ := newTestLifecycleService(domain.FarmStatusActive)

	event, err := svc.AddEvent(context.Background(), 1, domain.CreateFarmEventRequest{
		EventType:   domain.EventReplanting,
		Description: "replanted north section",
	}, testActor)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if event.EventType != domain.EventReplanting {
		t.Errorf("event type = %q, want replanting", event.EventType)
	}
	if len(eventRepo.events) != 1 {
		t.Errorf("expected 1 event, got %d", len(eventRepo.events))
	}
}

func TestAddEvent_FarmNotFound(t *testing.T) {
	svc, _, _, _, _ := newTestLifecycleService(domain.FarmStatusActive)

	_, err := svc.AddEvent(context.Background(), 999, domain.CreateFarmEventRequest{
		EventType: domain.EventOther, Description: "x",
	}, testActor)
	if err != domain.ErrFarmNotFound {
		t.Fatalf("expected ErrFarmNotFound, got %v", err)
	}
}

func TestCreateSnapshot_IncrementsVersion(t *testing.T) {
	// Two direct transitions should produce snapshots v1 then v2.
	svc, _, _, _, snapshotRepo := newTestLifecycleService(domain.FarmStatusApproved)

	// approved -> active (direct)
	if _, err := svc.RequestStatusChange(context.Background(), 1, domain.FarmStatusActive, "", testActor); err != nil {
		t.Fatalf("transition 1 failed: %v", err)
	}
	// active -> suspended (direct)
	if _, err := svc.RequestStatusChange(context.Background(), 1, domain.FarmStatusSuspended, "", testActor); err != nil {
		t.Fatalf("transition 2 failed: %v", err)
	}
	if len(snapshotRepo.snaps) != 2 {
		t.Fatalf("expected 2 snapshots, got %d", len(snapshotRepo.snaps))
	}
	if snapshotRepo.snaps[0].Version != 1 || snapshotRepo.snaps[1].Version != 2 {
		t.Errorf("snapshot versions = %d,%d; want 1,2", snapshotRepo.snaps[0].Version, snapshotRepo.snaps[1].Version)
	}
}
