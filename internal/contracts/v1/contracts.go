// Package v1 defines the frozen target payload contracts. It has no runtime
// adapters: persistence, HTTP handlers, workers, and provider calls belong to
// later phases.
package v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"time"
)

const PayloadVersion = 1

var ErrInvalid = errors.New("invalid contract payload")

// EventInput is the public ingestion body. Source/project/service identity,
// Arsys event ID, and receipt time are server-owned and deliberately absent.
type EventInput struct {
	PayloadVersion int               `json:"payload_version"`
	EventKey       string            `json:"event_key"`
	EventTime      time.Time         `json:"event_time"`
	Message        string            `json:"message"`
	Attributes     map[string]string `json:"attributes,omitempty"`
}

func (e EventInput) Validate() error {
	if e.PayloadVersion != PayloadVersion || e.EventKey == "" || e.EventTime.IsZero() || e.Message == "" {
		return invalid("event input requires v1, source-scoped event_key, event_time and message")
	}
	return nil
}

// DecodeEventInput rejects caller-supplied server-owned or unknown fields.
func DecodeEventInput(r io.Reader) (EventInput, error) {
	var input EventInput
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return EventInput{}, fmt.Errorf("%w: decode event input: %v", ErrInvalid, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return EventInput{}, invalid("event input must contain exactly one JSON value")
	}
	if err := input.Validate(); err != nil {
		return EventInput{}, err
	}
	return input, nil
}

// Materialize attaches identity and scope from the authenticated source binding
// and server clock, never from the request body.
func (e EventInput) Materialize(eventID, sourceID, projectID, serviceID, environment string, receivedAt time.Time) (Event, error) {
	if err := e.Validate(); err != nil {
		return Event{}, err
	}
	out := Event{PayloadVersion: e.PayloadVersion, EventID: eventID, SourceID: sourceID, EventKey: e.EventKey, ProjectID: projectID, ServiceID: serviceID, Environment: environment, EventTime: e.EventTime, ReceivedAt: receivedAt, Message: e.Message, Attributes: e.Attributes}
	if err := out.Validate(); err != nil {
		return Event{}, err
	}
	return out, nil
}

type Event struct {
	PayloadVersion int               `json:"payload_version"`
	EventID        string            `json:"event_id"`
	SourceID       string            `json:"source_id"`
	EventKey       string            `json:"event_key"`
	ProjectID      string            `json:"project_id"`
	ServiceID      string            `json:"service_id,omitempty"`
	Environment    string            `json:"environment,omitempty"`
	EventTime      time.Time         `json:"event_time"`
	ReceivedAt     time.Time         `json:"received_at"`
	Message        string            `json:"message"`
	Attributes     map[string]string `json:"attributes,omitempty"`
}

func (e Event) Validate() error {
	if e.PayloadVersion != PayloadVersion || e.EventID == "" || e.SourceID == "" || e.EventKey == "" || e.ProjectID == "" || e.Message == "" || e.EventTime.IsZero() || e.ReceivedAt.IsZero() {
		return invalid("event: version, source-scoped identity, project, message, event_time and received_at are required")
	}
	return nil
}

// DedupIdentity is source-scoped; identical cursor strings from two sources
// represent distinct observations.
func (e Event) DedupIdentity() string { return e.SourceID + "\x00" + e.EventKey }

type Episode struct {
	PayloadVersion     int       `json:"payload_version"`
	EpisodeID          string    `json:"episode_id"`
	ProjectID          string    `json:"project_id"`
	Fingerprint        string    `json:"fingerprint"`
	State              string    `json:"state"` // active or quiet; quiet never means resolved
	OccurrenceCount    int64     `json:"occurrence_count"`
	FirstSeen          time.Time `json:"first_seen"`
	LastSeen           time.Time `json:"last_seen"`
	WindowEndsAt       time.Time `json:"window_ends_at"`
	AnalysisGeneration int64     `json:"analysis_generation"`
}

func (e Episode) Validate() error {
	if e.PayloadVersion != PayloadVersion || e.EpisodeID == "" || e.ProjectID == "" || e.Fingerprint == "" {
		return invalid("episode identity and version are required")
	}
	if e.State != "active" && e.State != "quiet" {
		return invalid("episode state must be active or quiet; human resolution is not a state")
	}
	if e.OccurrenceCount < 1 || e.AnalysisGeneration < 0 || e.FirstSeen.IsZero() || e.LastSeen.Before(e.FirstSeen) || e.WindowEndsAt.Before(e.LastSeen) {
		return invalid("episode counts/times are inconsistent")
	}
	return nil
}

type Job struct {
	PayloadVersion  int            `json:"payload_version"`
	JobID           string         `json:"job_id"`
	Type            string         `json:"job_type"`
	IdempotencyKey  string         `json:"idempotency_key"`
	ProjectID       string         `json:"project_id,omitempty"`
	Payload         map[string]any `json:"payload"`
	CreatedAt       time.Time      `json:"created_at"`
	DeadlineAt      time.Time      `json:"deadline_at"`
	PromotionIntent string         `json:"promotion_intent,omitempty"`
}

func (j Job) Validate() error {
	if j.PayloadVersion != PayloadVersion || j.JobID == "" || j.Type == "" || j.IdempotencyKey == "" || len(j.Payload) == 0 || j.CreatedAt.IsZero() || j.DeadlineAt.IsZero() {
		return invalid("job identity, payload and timestamps are required")
	}
	if !knownJobType(j.Type) {
		return invalid("unregistered job_type")
	}
	if !j.DeadlineAt.After(j.CreatedAt) {
		return invalid("job deadline must be after creation")
	}
	if j.PromotionIntent != "" && j.PromotionIntent != "none" && j.PromotionIntent != "default_ref" {
		return invalid("promotion_intent must be none or default_ref")
	}
	return nil
}

// ValidateRetry preserves the original idempotency identity, payload, creation
// time and absolute deadline across retries/restarts. A retry is not a new budget.
func (j Job) ValidateRetry(previous Job) error {
	if err := j.Validate(); err != nil {
		return err
	}
	if j.JobID != previous.JobID || j.IdempotencyKey != previous.IdempotencyKey || j.CreatedAt != previous.CreatedAt || j.DeadlineAt != previous.DeadlineAt || j.Type != previous.Type || j.ProjectID != previous.ProjectID || j.PromotionIntent != previous.PromotionIntent || !reflect.DeepEqual(j.Payload, previous.Payload) {
		return invalid("retry must preserve job identity, scope, creation time and deadline")
	}
	return nil
}

func knownJobType(s string) bool {
	for _, registered := range []string{"log.process", "incident.prepare", "repository.sync", "code.scan", "code.publish_text", "code.plan_embeddings", "code.embed_batch", "code.publish_semantic", "code.retrieve", "analysis.generate", "notification.plan", "notification.send", "notification.test", "maintenance.sweep"} {
		if s == registered {
			return true
		}
	}
	return false
}

type Readiness struct {
	State        string `json:"state"` // pending, ready, failed, unavailable
	Integrity    string `json:"integrity,omitempty"`
	Availability string `json:"availability,omitempty"`
	Reason       string `json:"reason,omitempty"`
}

func (r Readiness) Validate() error {
	if r.State != "pending" && r.State != "ready" && r.State != "failed" && r.State != "unavailable" {
		return invalid("unknown readiness state")
	}
	if r.State == "ready" && (r.Integrity != "valid" || r.Availability != "available") {
		return invalid("ready artifact must be valid and available")
	}
	if r.State == "failed" && r.Reason == "" {
		return invalid("failed readiness requires a reason")
	}
	return nil
}

type SnapshotReadiness struct {
	Text     Readiness `json:"text"`
	Semantic Readiness `json:"semantic"`
}

func (r SnapshotReadiness) Validate() error {
	if err := r.Text.Validate(); err != nil {
		return err
	}
	if err := r.Semantic.Validate(); err != nil {
		return err
	}
	return nil
}

type EmbeddingProfile struct {
	ProfileID            string `json:"profile_id"`
	Provider             string `json:"provider"`
	Model                string `json:"model"`
	ModelRevision        string `json:"model_revision"`
	Dimensions           int    `json:"dimensions"`
	PreprocessingVersion string `json:"preprocessing_version"`
}

func (p EmbeddingProfile) Validate() error {
	if p.ProfileID == "" || p.Provider == "" || p.Model == "" || p.ModelRevision == "" || p.Dimensions <= 0 || p.PreprocessingVersion == "" {
		return invalid("embedding profile must pin provider, immutable model revision, dimensions and preprocessing")
	}
	return nil
}

type Pin struct {
	RepositoryID       string `json:"repository_id"`
	Revision           string `json:"revision"`
	SnapshotID         string `json:"snapshot_id"`
	SemanticIndexID    string `json:"semantic_index_id,omitempty"`
	EmbeddingProfileID string `json:"embedding_profile_id,omitempty"`
	VersionStatus      string `json:"version_status"`
}

func (p Pin) Validate() error {
	if p.RepositoryID == "" || p.Revision == "" || p.SnapshotID == "" {
		return invalid("evidence pin requires repository, revision and text snapshot")
	}
	if (p.SemanticIndexID == "") != (p.EmbeddingProfileID == "") {
		return invalid("semantic index and profile must be pinned together")
	}
	switch p.VersionStatus {
	case "verified", "version_unverified", "mapping_missing", "index_pending", "revision_unavailable", "version_conflict":
	default:
		return invalid("unknown version status")
	}
	return nil
}

type Evidence struct {
	EvidenceID   string `json:"evidence_id"`
	Kind         string `json:"kind"` // log or code
	RepositoryID string `json:"repository_id,omitempty"`
	Revision     string `json:"revision,omitempty"`
	SnapshotID   string `json:"snapshot_id,omitempty"`
	Path         string `json:"path,omitempty"`
	StartLine    int    `json:"start_line,omitempty"`
	EndLine      int    `json:"end_line,omitempty"`
	Text         string `json:"text"`
	ContentHash  string `json:"content_hash"`
	Method       string `json:"method"`
}

func (e Evidence) Validate() error {
	if e.EvidenceID == "" || e.Text == "" || e.ContentHash == "" || e.Method == "" {
		return invalid("evidence identity, text, hash and method are required")
	}
	if e.Kind == "code" {
		if e.RepositoryID == "" || e.Revision == "" || e.SnapshotID == "" || e.Path == "" || e.StartLine < 1 || e.EndLine < e.StartLine {
			return invalid("code evidence must cite its pinned revision, path and valid line range")
		}
	}
	if e.Kind != "code" && e.Kind != "log" {
		return invalid("evidence kind must be log or code")
	}
	return nil
}

type Hypothesis struct {
	Cause       string   `json:"cause"`
	EvidenceIDs []string `json:"evidence_ids"`
	Confidence  string   `json:"confidence"`
}
type Action struct {
	Description   string   `json:"description"`
	EvidenceIDs   []string `json:"evidence_ids,omitempty"`
	Risk          string   `json:"risk"`
	Preconditions []string `json:"preconditions"`
	RollbackNote  string   `json:"rollback_note,omitempty"`
}
type Diagnosis struct {
	PayloadVersion      int          `json:"payload_version"`
	AnalysisID          string       `json:"analysis_id"`
	Generation          int64        `json:"generation"`
	EvidenceBundleID    string       `json:"evidence_bundle_id"`
	Summary             string       `json:"summary"`
	Category            string       `json:"category"`
	KnownImpact         string       `json:"known_impact,omitempty"`
	Hypotheses          []Hypothesis `json:"hypotheses"`
	DiagnosticSteps     []string     `json:"diagnostic_steps"`
	TemporaryMitigation []Action     `json:"temporary_mitigation"`
	ProposedFixes       []Action     `json:"proposed_fixes"`
	VerificationSteps   []string     `json:"verification_steps"`
	MissingInformation  []string     `json:"missing_information"`
}

func (d Diagnosis) Validate(evidence map[string]Evidence) error {
	if d.PayloadVersion != PayloadVersion || d.AnalysisID == "" || d.Generation < 1 || d.EvidenceBundleID == "" || d.Summary == "" || d.Category == "" {
		return invalid("diagnosis identity, generation, bundle and summary are required")
	}
	check := func(ids []string) error {
		for _, id := range ids {
			e, ok := evidence[id]
			if !ok {
				return fmt.Errorf("%w: citation %q is outside supplied evidence", ErrInvalid, id)
			}
			if err := e.Validate(); err != nil {
				return err
			}
		}
		return nil
	}
	for _, h := range d.Hypotheses {
		if h.Cause == "" || len(h.EvidenceIDs) == 0 {
			return invalid("hypothesis must distinguish a cause and cite evidence")
		}
		if h.Confidence != "low" && h.Confidence != "medium" && h.Confidence != "high" {
			return invalid("invalid hypothesis confidence")
		}
		if err := check(h.EvidenceIDs); err != nil {
			return err
		}
	}
	for _, group := range [][]Action{d.TemporaryMitigation, d.ProposedFixes} {
		for _, a := range group {
			if a.Description == "" {
				return invalid("action requires a description")
			}
			switch a.Risk {
			case "read_only":
			case "changes_state", "destructive":
				if len(a.Preconditions) == 0 {
					return invalid("state-changing and destructive actions require explicit preconditions")
				}
			default:
				return invalid("action risk must be read_only, changes_state, or destructive")
			}
			for _, precondition := range a.Preconditions {
				if strings.TrimSpace(precondition) == "" {
					return invalid("action preconditions cannot be blank")
				}
			}
			if err := check(a.EvidenceIDs); err != nil {
				return err
			}
		}
	}
	if len(d.Hypotheses) == 0 && len(d.MissingInformation) == 0 && len(d.DiagnosticSteps) == 0 {
		return invalid("insufficient-evidence diagnosis must state missing information or investigation")
	}
	return nil
}

type Delivery struct {
	PayloadVersion       int    `json:"payload_version"`
	EpisodeID            string `json:"episode_id"`
	NotificationRevision int64  `json:"notification_revision"`
	DestinationID        string `json:"destination_id"`
	Kind                 string `json:"kind"`
	AnalysisGeneration   int64  `json:"analysis_generation,omitempty"`
	IdempotencyKey       string `json:"idempotency_key"`
	Payload              string `json:"payload"`
	Status               string `json:"status"`
}

func (d Delivery) Validate() error {
	if d.PayloadVersion != PayloadVersion || d.EpisodeID == "" || d.NotificationRevision < 1 || d.DestinationID == "" || d.IdempotencyKey == "" || d.Payload == "" {
		return invalid("delivery identity, revision and immutable payload are required")
	}
	switch d.Kind {
	case "error_detected", "analysis_available", "escalated", "digest":
	default:
		return invalid("invalid delivery kind")
	}
	switch d.Status {
	case "pending", "sending", "sent", "retry_wait", "failed", "ambiguous", "superseded":
	default:
		return invalid("invalid delivery status")
	}
	if d.Kind == "analysis_available" && d.AnalysisGeneration < 1 {
		return invalid("analysis delivery requires generation")
	}
	return nil
}

func invalid(message string) error { return fmt.Errorf("%w: %s", ErrInvalid, message) }
