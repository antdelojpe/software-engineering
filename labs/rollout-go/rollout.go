package rollout

// Snapshot contains replica counts for one rollout.
type Snapshot struct {
	Desired   int
	Updated   int
	Available int
}

type Status string

const (
	Invalid     Status = "invalid"
	ScaledDown  Status = "scaled_down"
	Progressing Status = "progressing"
	Ready       Status = "ready"
)

// Evaluate classifies a rollout using only the counts in the snapshot.
func Evaluate(snapshot Snapshot) Status {
	if snapshot.Desired < 0 || snapshot.Updated < 0 || snapshot.Available < 0 {
		return Invalid
	}
	if snapshot.Desired == 0 {
		if snapshot.Updated == 0 && snapshot.Available == 0 {
			return ScaledDown
		}
		return Progressing
	}
	if snapshot.Updated < snapshot.Desired || snapshot.Available < snapshot.Desired {
		return Progressing
	}
	return Ready
}
