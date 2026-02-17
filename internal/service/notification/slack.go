package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/arsyakaukabi/ai-cad/internal/models"
)

type SlackNotifier struct {
	webhookURL string
	client     *http.Client
}

func NewSlackNotifier(webhookURL string) *SlackNotifier {
	return &SlackNotifier{
		webhookURL: webhookURL,
		client:     &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *SlackNotifier) SendIncidentAlert(ctx context.Context, incident *models.Incident) error {
	color := "good"
	switch incident.Severity {
	case "critical":
		color = "danger"
	case "warning":
		color = "warning"
	}

	payload := map[string]interface{}{
		"text": fmt.Sprintf("🤖 Arsys Alert: %s in %s/%s", incident.ErrorType, incident.Namespace, incident.PodName),
		"attachments": []map[string]interface{}{
			{
				"color": color,
				"fields": []map[string]interface{}{
					{"title": "Problem", "value": incident.Summary, "short": false},
					{"title": "Root Cause", "value": incident.RootCause, "short": false},
					{"title": "Impact", "value": incident.Impact, "short": false},
					{"title": "Suggested Fix", "value": incident.SuggestedFix, "short": false},
					{"title": "Pod", "value": incident.PodName, "short": true},
					{"title": "Namespace", "value": incident.Namespace, "short": true},
					{"title": "Severity", "value": incident.Severity, "short": true},
					{"title": "Confidence", "value": fmt.Sprintf("%.0f%%", incident.Confidence*100), "short": true},
				},
				"footer": "Arsys AI-Cad",
				"ts":     incident.CreatedAt.Unix(),
			},
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal slack payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.webhookURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create slack request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("slack request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack webhook error: status %d", resp.StatusCode)
	}

	return nil
}
