package rollout_test

import (
	"testing"

	rollout "example.com/rollout-go"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name     string
		snapshot rollout.Snapshot
		want     rollout.Status
	}{
		{"all replicas updated and available", rollout.Snapshot{Desired: 2, Updated: 2, Available: 2}, rollout.Ready},
		{"counts above desired", rollout.Snapshot{Desired: 2, Updated: 3, Available: 3}, rollout.Ready},
		{"update still in progress", rollout.Snapshot{Desired: 2, Updated: 1, Available: 2}, rollout.Progressing},
		{"waiting for availability", rollout.Snapshot{Desired: 2, Updated: 2, Available: 1}, rollout.Progressing},
		{"scaled down", rollout.Snapshot{}, rollout.ScaledDown},
		{"waiting for scale down", rollout.Snapshot{Available: 1}, rollout.Progressing},
		{"updated replicas still present during scale down", rollout.Snapshot{Updated: 1}, rollout.Progressing},
		{"negative desired count", rollout.Snapshot{Desired: -1}, rollout.Invalid},
		{"negative updated count", rollout.Snapshot{Updated: -1}, rollout.Invalid},
		{"negative available count", rollout.Snapshot{Available: -1}, rollout.Invalid},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := rollout.Evaluate(test.snapshot); got != test.want {
				t.Errorf("Evaluate(%+v) = %q, want %q", test.snapshot, got, test.want)
			}
		})
	}
}
