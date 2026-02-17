package notification

import (
	"context"
	"fmt"

	"github.com/arsyakaukabi/ai-cad/internal/models"
)

// Notifier is the interface for sending notifications
type Notifier interface {
	SendIncidentAlert(ctx context.Context, incident *models.Incident) error
}

// Service manages multiple notification channels
type Service struct {
	notifiers []Notifier
}

func NewService(notifiers ...Notifier) *Service {
	return &Service{notifiers: notifiers}
}

// BroadcastIncident sends an incident alert to all configured notifiers
func (s *Service) BroadcastIncident(ctx context.Context, incident *models.Incident) error {
	var lastErr error
	for _, n := range s.notifiers {
		if err := n.SendIncidentAlert(ctx, incident); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// FormatIncidentMessage creates a human-readable incident summary
func FormatIncidentMessage(incident *models.Incident) string {
	emoji := "ℹ️"
	switch incident.Severity {
	case "critical":
		emoji = "🔴"
	case "warning":
		emoji = "⚠️"
	}

	return fmt.Sprintf(
		`%s Arsys Alert: %s Detected

Pod: %s
Namespace: %s
Error Type: %s
Severity: %s

Problem:
%s

Root Cause:
%s

Impact:
%s

Suggested Fix:
%s

Confidence: %.0f%%
Source: %s`,
		emoji, incident.ErrorType,
		incident.PodName, incident.Namespace,
		incident.ErrorType, incident.Severity,
		incident.Summary, incident.RootCause,
		incident.Impact, incident.SuggestedFix,
		incident.Confidence*100, incident.Source,
	)
}
