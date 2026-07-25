package scheduler

import (
	"context"
	"testing"
)

func TestPriorityConstants_Ordering(t *testing.T) {
	tests := []struct {
		name         string
		higherPri    Priority
		lowerPri     Priority
	}{
		{"Critical < High", PriorityCritical, PriorityHigh},
		{"High < Medium", PriorityHigh, PriorityMedium},
		{"Medium < Low", PriorityMedium, PriorityLow},
		{"Low < Batch", PriorityLow, PriorityBatch},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.higherPri >= tt.lowerPri {
				t.Errorf("expected %d < %d (higher priority should have lower numeric value)", tt.higherPri, tt.lowerPri)
			}
		})
	}
}

func TestJobStatusConstants(t *testing.T) {
	// Verify all statuses are distinct strings
	statuses := map[JobStatus]bool{}
	all := []JobStatus{
		StatusQueued, StatusValidating, StatusApproved, StatusDispatching,
		StatusRunning, StatusCompleted, StatusFailed, StatusCancelled,
		StatusRetrying, StatusRolledBack,
	}
	for _, s := range all {
		if statuses[s] {
			t.Errorf("duplicate status: %s", s)
		}
		statuses[s] = true
	}
	if len(statuses) != 10 {
		t.Errorf("expected 10 status constants, got %d", len(statuses))
	}
}

func TestDefaultExecutor_Execute(t *testing.T) {
	exec := &DefaultExecutor{}
	job := &Job{
		ID:   "test-job-id",
		Type: JobDeploy,
	}

	err := exec.Execute(context.Background(), job)
	if err != nil {
		t.Errorf("DefaultExecutor.Execute should never error, got: %v", err)
	}
}

func TestNew_Scheduler(t *testing.T) {
	t.Skip("requires database")
}

func TestSubmit_Job(t *testing.T) {
	t.Skip("requires database")
}

func TestCancel_Job(t *testing.T) {
	t.Skip("requires database")
}

func TestPauseResume_Scheduler(t *testing.T) {
	t.Skip("requires database")
}
