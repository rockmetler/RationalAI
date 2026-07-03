package engine

import "testing"

func TestArchitectureRefiner_RefineVerbAndPreferences(t *testing.T) {
	req := NewRequest("req1", "task api", "tasks")
	req.Verb = VerbCRUD

	stub := &stubLLMClient{responses: []string{
		`{"verb":"WORKER","preferences":{"efficiency":0.8,"readability":0.4,"complexity":0.2},"reasoning":"background job style is more efficient"}`,
	}}

	refiner := NewArchitectureRefiner()
	refiner.SetLLM(stub)

	delta, err := refiner.Refine("make it more like a background worker, optimize for efficiency", req)
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
	if delta.Verb != VerbWorker {
		t.Errorf("expected Verb=WORKER, got %s", delta.Verb)
	}
	if delta.Preferences == nil || delta.Preferences.Efficiency != 0.8 {
		t.Errorf("expected Preferences.Efficiency=0.8, got %+v", delta.Preferences)
	}
	if delta.Reasoning == "" {
		t.Errorf("expected non-empty Reasoning")
	}
}

func TestArchitectureRefiner_RetriesOnInvalidVerb(t *testing.T) {
	req := NewRequest("req1", "task api", "tasks")

	stub := &stubLLMClient{responses: []string{
		`{"verb":"BACKGROUND_JOBS"}`, // not a real verb -> validateDelta rejects it
		`{"verb":"WORKER","reasoning":"corrected"}`,
	}}

	refiner := NewArchitectureRefiner()
	refiner.SetLLM(stub)
	refiner.maxRetries = 3

	delta, err := refiner.Refine("background jobs please", req)
	if err != nil {
		t.Fatalf("expected success after retry, got: %v", err)
	}
	if stub.calls != 2 {
		t.Errorf("expected 2 calls (1 invalid + 1 corrected), got %d", stub.calls)
	}
	if delta.Verb != VerbWorker {
		t.Errorf("expected Verb=WORKER after correction, got %s", delta.Verb)
	}
}

func TestApplyArchitectureDelta_OverlaysWithoutMutatingOriginal(t *testing.T) {
	req := NewRequest("req1", "task api", "tasks")
	req.Verb = VerbCRUD
	req.Constraints.Hard = []string{"PostgreSQL"}

	delta := &ArchitectureDelta{
		Verb:        VerbWorker,
		Preferences: &Preferences{Efficiency: 0.9, Readability: 0.1, Complexity: 0.1},
		Constraints: &ConstraintsDelta{
			AddHard:    []string{"stateless"},
			RemoveHard: []string{"PostgreSQL"},
			AddSoft:    []string{"sub_second_response"},
		},
	}

	newReq := req.ApplyArchitectureDelta(delta)

	if newReq.Verb != VerbWorker {
		t.Errorf("expected new Verb=WORKER, got %s", newReq.Verb)
	}
	if newReq.Preferences.Efficiency != 0.9 {
		t.Errorf("expected new Preferences.Efficiency=0.9, got %v", newReq.Preferences.Efficiency)
	}
	if len(newReq.Constraints.Hard) != 1 || newReq.Constraints.Hard[0] != "stateless" {
		t.Errorf("expected Hard constraints to be [stateless] after add/remove, got %v", newReq.Constraints.Hard)
	}
	if len(newReq.Constraints.Soft) != 1 || newReq.Constraints.Soft[0] != "sub_second_response" {
		t.Errorf("expected Soft constraints to be [sub_second_response], got %v", newReq.Constraints.Soft)
	}

	// Original request must be untouched
	if req.Verb != VerbCRUD {
		t.Errorf("original request's Verb was mutated: %s", req.Verb)
	}
	if len(req.Constraints.Hard) != 1 || req.Constraints.Hard[0] != "PostgreSQL" {
		t.Errorf("original request's Constraints were mutated: %v", req.Constraints.Hard)
	}
}
