package v1

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fixtureSet struct {
	Event     Event             `json:"event"`
	Episode   Episode           `json:"episode"`
	Job       Job               `json:"job"`
	Readiness SnapshotReadiness `json:"readiness"`
	Profile   EmbeddingProfile  `json:"profile"`
	Pin       Pin               `json:"pin"`
	Evidence  Evidence          `json:"evidence"`
	Diagnosis Diagnosis         `json:"diagnosis"`
	Delivery  Delivery          `json:"delivery"`
}

func TestValidFixtureContracts(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "contracts", "v1", "valid.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f fixtureSet
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	for name, err := range map[string]error{
		"event": f.Event.Validate(), "episode": f.Episode.Validate(), "job": f.Job.Validate(),
		"readiness": f.Readiness.Validate(), "profile": f.Profile.Validate(), "pin": f.Pin.Validate(),
		"evidence": f.Evidence.Validate(), "diagnosis": f.Diagnosis.Validate(map[string]Evidence{f.Evidence.EvidenceID: f.Evidence}), "delivery": f.Delivery.Validate(),
	} {
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestIngestionInputCannotSetServerOwnedIdentityOrScope(t *testing.T) {
	valid, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "contracts", "v1", "valid-ingestion-input.json"))
	if err != nil {
		t.Fatal(err)
	}
	input, err := DecodeEventInput(bytes.NewReader(valid))
	if err != nil {
		t.Fatalf("valid public input rejected: %v", err)
	}
	acceptedAt := time.Date(2026, 10, 10, 10, 0, 2, 0, time.UTC)
	event, err := input.Materialize("server-event", "bound-source", "bound-project", "bound-service", "production", acceptedAt)
	if err != nil {
		t.Fatal(err)
	}
	if event.EventID != "server-event" || event.SourceID != "bound-source" || event.ProjectID != "bound-project" || event.ServiceID != "bound-service" || !event.ReceivedAt.Equal(acceptedAt) {
		t.Fatalf("server-owned identity/scope not applied: %+v", event)
	}

	malicious, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "contracts", "v1", "invalid", "caller_owned_event_fields.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeEventInput(bytes.NewReader(malicious)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("caller supplied server-owned fields accepted: %v", err)
	}
}

func TestInvalidFixturesAreRejected(t *testing.T) {
	root := filepath.Join("..", "..", "..", "testdata", "contracts", "v1", "invalid")
	t.Run("missing_source_event_key", func(t *testing.T) {
		var e Event
		readFixture(t, root, "missing_event_key.json", &e)
		if err := e.Validate(); !errors.Is(err, ErrInvalid) {
			t.Fatalf("expected missing source-scoped event key to be rejected, got %v", err)
		}
	})
	t.Run("no_resolution_state", func(t *testing.T) {
		var e Episode
		readFixture(t, root, "quiet_resolved.json", &e)
		if err := e.Validate(); !errors.Is(err, ErrInvalid) {
			t.Fatalf("expected rejected human resolution state, got %v", err)
		}
	})
	t.Run("retry_deadline_is_absolute", func(t *testing.T) {
		var retry Job
		readFixture(t, root, "deadline_reset.json", &retry)
		prior := retry
		prior.DeadlineAt = time.Date(2026, 10, 10, 10, 3, 2, 0, time.UTC)
		if err := retry.ValidateRetry(prior); !errors.Is(err, ErrInvalid) {
			t.Fatalf("deadline reset accepted: %v", err)
		}
	})
	t.Run("promotion_is_explicit", func(t *testing.T) {
		var j Job
		readFixture(t, root, "invalid_promotion.json", &j)
		if err := j.Validate(); !errors.Is(err, ErrInvalid) {
			t.Fatalf("unknown promotion intent accepted: %v", err)
		}
	})
	t.Run("citation_must_be_in_bundle", func(t *testing.T) {
		var d Diagnosis
		readFixture(t, root, "bad_evidence_citation.json", &d)
		if err := d.Validate(map[string]Evidence{}); !errors.Is(err, ErrInvalid) {
			t.Fatalf("outside citation accepted: %v", err)
		}
	})
}

func TestEventDedupIdentityIsSourceScoped(t *testing.T) {
	a := Event{PayloadVersion: 1, EventID: "a", SourceID: "source-a", EventKey: "42", ProjectID: "p", EventTime: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), ReceivedAt: time.Date(2026, 1, 1, 0, 0, 1, 0, time.UTC), Message: "same error"}
	b := a
	b.EventID = "b"
	b.SourceID = "source-b"
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if a.DedupIdentity() == b.DedupIdentity() {
		t.Fatal("same source cursor in different sources must not deduplicate")
	}
	c := a
	c.EventID = "c"
	if a.DedupIdentity() != c.DedupIdentity() {
		t.Fatal("event ID is not the source dedup key; source event key is")
	}
}

func TestTextCanBeReadyWhenSemanticUnavailable(t *testing.T) {
	r := SnapshotReadiness{Text: Readiness{State: "ready", Integrity: "valid", Availability: "available"}, Semantic: Readiness{State: "unavailable", Reason: "profile not built"}}
	if err := r.Validate(); err != nil {
		t.Fatalf("semantic unavailability must not revoke valid text readiness: %v", err)
	}
	bad := r
	bad.Text.Integrity = "partial"
	if err := bad.Validate(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("partial text published as ready: %v", err)
	}
}

func TestSemanticPinRequiresMatchingProfile(t *testing.T) {
	p := Pin{RepositoryID: "r", Revision: "abc", SnapshotID: "s", SemanticIndexID: "si", VersionStatus: "verified"}
	if err := p.Validate(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unpaired semantic index accepted: %v", err)
	}
	profile := EmbeddingProfile{ProfileID: "p", Provider: "provider", Model: "model", ModelRevision: "sha256:x", Dimensions: 768, PreprocessingVersion: "v1"}
	if err := profile.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestDiagnosisRequiresPreconditionsForRiskyActions(t *testing.T) {
	bundleEvidence := map[string]Evidence{"log-1": {EvidenceID: "log-1", Kind: "log", Text: "connection refused", ContentHash: "sha256:log", Method: "event"}}
	base := Diagnosis{PayloadVersion: 1, AnalysisID: "a", Generation: 1, EvidenceBundleID: "b", Summary: "Dependency unavailable", Category: "dependency", Hypotheses: []Hypothesis{{Cause: "The dependency may be unavailable", EvidenceIDs: []string{"log-1"}, Confidence: "medium"}}}
	t.Run("state_change_without_preconditions_rejected", func(t *testing.T) {
		d := base
		d.ProposedFixes = []Action{{Description: "Restart service", Risk: "changes_state"}}
		if err := d.Validate(bundleEvidence); !errors.Is(err, ErrInvalid) {
			t.Fatalf("state-changing action without preconditions accepted: %v", err)
		}
	})
	t.Run("destructive_with_preconditions_accepted", func(t *testing.T) {
		d := base
		d.ProposedFixes = []Action{{Description: "Replace dependency config", Risk: "destructive", Preconditions: []string{"Confirm rollback config is available"}}}
		if err := d.Validate(bundleEvidence); err != nil {
			t.Fatalf("action with explicit precondition rejected: %v", err)
		}
	})
	t.Run("read_only_may_have_no_preconditions", func(t *testing.T) {
		d := base
		d.DiagnosticSteps = []string{"Inspect dependency health endpoint"}
		d.TemporaryMitigation = []Action{{Description: "Inspect dependency health", Risk: "read_only"}}
		if err := d.Validate(bundleEvidence); err != nil {
			t.Fatalf("read-only action should allow no preconditions: %v", err)
		}
	})
	t.Run("blank_precondition_rejected", func(t *testing.T) {
		d := base
		d.ProposedFixes = []Action{{Description: "Restart service", Risk: "changes_state", Preconditions: []string{"  "}}}
		if err := d.Validate(bundleEvidence); !errors.Is(err, ErrInvalid) {
			t.Fatalf("blank precondition accepted: %v", err)
		}
	})
}

func readFixture(t *testing.T, root, name string, target any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, target); err != nil {
		t.Fatal(err)
	}
}
