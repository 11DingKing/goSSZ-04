package service

import (
	"testing"

	"github.com/qilian/patrol-dispatch/internal/domain"
)

// TestRequisitionStaysActionableAfterFailedIssue covers the requisition slip
// lifecycle when handing out the gear fails: the approval must not leave the
// slip in a state the station can no longer act on. The chief has to be able to
// reject it, or approve it again once the gear is available.
func TestRequisitionStaysActionableAfterFailedIssue(t *testing.T) {
	svc, s, _ := newTestService(t)

	plan := &domain.PatrolPlan{
		TeamID: "team-1", RouteID: "route-1", Date: "2026-08-16",
		EquipmentNeeds: []domain.EquipmentNeed{
			{Type: domain.EquipmentGPS, Quantity: 1, Category: domain.EquipmentCategoryRegular},
		},
	}
	if err := svc.SubmitPlan(plan); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if err := svc.ApprovePlan(plan.ID); err != nil {
		t.Fatalf("approve plan: %v", err)
	}
	result, err := svc.GenerateDispatch(plan.ID)
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	reqID := result.Requisition.ID

	// The dispatcher cancels the plan, which puts the reserved gear back on the
	// warehouse shelf.
	if err := svc.CancelPlan(plan.ID); err != nil {
		t.Fatalf("cancel plan: %v", err)
	}

	// The chief approves the slip anyway. Handing out the gear cannot succeed
	// because it is no longer reserved for this team.
	if err := svc.ApproveRequisition(reqID, "chief-001"); err == nil {
		t.Fatal("approving a requisition whose gear is no longer reserved must fail")
	}

	stored, ok := s.GetRequisition(reqID)
	if !ok {
		t.Fatalf("requisition %s not found", reqID)
	}
	if stored.Status != domain.RequisitionStatusPendingApproval {
		t.Errorf("requisition status after the failed approval = %s, want %s",
			stored.Status, domain.RequisitionStatusPendingApproval)
	}

	// The chief must still be able to reject the slip.
	if err := svc.RejectRequisition(reqID, "chief-001"); err != nil {
		t.Errorf("rejecting the requisition after the failed approval: %v", err)
	}
}
