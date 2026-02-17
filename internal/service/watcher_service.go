package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/arsyakaukabi/ai-cad/internal/client/loki"
	"github.com/arsyakaukabi/ai-cad/internal/config"
	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/arsyakaukabi/ai-cad/internal/service/notification"
	"github.com/arsyakaukabi/ai-cad/pkg/logger"
)

type WatcherService struct {
	analyzer     *AnalyzerService
	lokiClient   *loki.Client
	notifier     *notification.Service
	config       *config.Config
	log          logger.Logger
	stopCh       chan struct{}
	wg           sync.WaitGroup
	seenErrors   map[string]time.Time // dedup key -> last seen
	seenMu       sync.Mutex
}

func NewWatcherService(
	analyzer *AnalyzerService,
	lokiClient *loki.Client,
	notifier *notification.Service,
	cfg *config.Config,
	log logger.Logger,
) *WatcherService {
	return &WatcherService{
		analyzer:   analyzer,
		lokiClient: lokiClient,
		notifier:   notifier,
		config:     cfg,
		log:        log,
		stopCh:     make(chan struct{}),
		seenErrors: make(map[string]time.Time),
	}
}

// Start begins the background watcher loop
func (w *WatcherService) Start() {
	w.wg.Add(1)
	go w.run()
	w.log.Info("watcher service started",
		"interval", w.config.WatcherInterval.String(),
		"namespaces", w.config.WatcherNamespaces,
	)
}

// Stop gracefully stops the watcher
func (w *WatcherService) Stop() {
	close(w.stopCh)
	w.wg.Wait()
	w.log.Info("watcher service stopped")
}

func (w *WatcherService) run() {
	defer w.wg.Done()

	ticker := time.NewTicker(w.config.WatcherInterval)
	defer ticker.Stop()

	// Run once immediately on start
	w.scan()

	for {
		select {
		case <-ticker.C:
			w.scan()
		case <-w.stopCh:
			return
		}
	}
}

func (w *WatcherService) scan() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	namespaces := w.config.WatcherNamespaces
	if len(namespaces) == 0 {
		namespaces = []string{"default"}
	}

	for _, ns := range namespaces {
		w.scanNamespace(ctx, ns)
	}

	// Cleanup old dedup entries (older than 30 minutes)
	w.cleanupSeen()
}

func (w *WatcherService) scanNamespace(ctx context.Context, namespace string) {
	end := time.Now()
	start := end.Add(-w.config.WatcherInterval * 2) // Look back 2x interval for overlap

	query := loki.QueryNamespaceErrors(namespace)
	resp, err := w.lokiClient.QueryRange(ctx, query, start, end, 100)
	if err != nil {
		w.log.Error("watcher: failed to query loki", "namespace", namespace, "error", err)
		return
	}

	logs := resp.ParseLogs()
	if len(logs) == 0 {
		return
	}

	// Group logs by pod
	podLogs := groupLogsByPod(logs)

	for podName, podLogEntries := range podLogs {
		// Skip if we've recently analyzed this pod
		dedupKey := fmt.Sprintf("%s/%s", namespace, podName)
		if w.recentlySeen(dedupKey) {
			continue
		}

		w.log.Info("watcher: detected errors",
			"pod", podName,
			"namespace", namespace,
			"error_count", len(podLogEntries),
		)

		// Trigger analysis
		result, err := w.analyzer.AnalyzePod(ctx, &models.AnalyzeRequest{
			PodName:   podName,
			Namespace: namespace,
			TimeRange: formatDuration(w.config.WatcherInterval * 2),
		})
		if err != nil {
			w.log.Error("watcher: analysis failed",
				"pod", podName,
				"namespace", namespace,
				"error", err,
			)
			continue
		}

		w.markSeen(dedupKey)

		// Send notification
		if w.notifier != nil {
			incident := &models.Incident{
				PodName:      podName,
				Namespace:    namespace,
				ErrorType:    detectErrorType(result.Problem),
				Severity:     determineSeverity(result.Confidence, result.Impact),
				Summary:      result.Problem,
				RootCause:    result.RootCause,
				Impact:       result.Impact,
				SuggestedFix: result.SuggestedFix,
				Confidence:   result.Confidence,
				Source:       "auto",
				CreatedAt:    time.Now(),
			}

			if err := w.notifier.BroadcastIncident(ctx, incident); err != nil {
				w.log.Error("watcher: notification failed",
					"pod", podName,
					"error", err,
				)
			} else {
				w.log.Info("watcher: notification sent",
					"pod", podName,
					"severity", incident.Severity,
				)
			}
		}
	}
}

func (w *WatcherService) recentlySeen(key string) bool {
	w.seenMu.Lock()
	defer w.seenMu.Unlock()

	if lastSeen, ok := w.seenErrors[key]; ok {
		// Cooldown: don't re-analyze within the watcher interval
		return time.Since(lastSeen) < w.config.WatcherInterval
	}
	return false
}

func (w *WatcherService) markSeen(key string) {
	w.seenMu.Lock()
	defer w.seenMu.Unlock()
	w.seenErrors[key] = time.Now()
}

func (w *WatcherService) cleanupSeen() {
	w.seenMu.Lock()
	defer w.seenMu.Unlock()

	cutoff := time.Now().Add(-30 * time.Minute)
	for key, ts := range w.seenErrors {
		if ts.Before(cutoff) {
			delete(w.seenErrors, key)
		}
	}
}

func groupLogsByPod(logs []loki.ParsedLog) map[string][]loki.ParsedLog {
	groups := make(map[string][]loki.ParsedLog)
	for _, l := range logs {
		podName := l.Labels["pod_name"]
		if podName == "" {
			podName = l.Labels["container_name"]
		}
		if podName == "" {
			continue
		}
		groups[podName] = append(groups[podName], l)
	}
	return groups
}

func formatDuration(d time.Duration) string {
	if d >= time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	if d >= time.Minute {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%ds", int(d.Seconds()))
}

// LokiQueryLimit exposes Loki query limit from config for handlers
func (s *AnalyzerService) LokiQueryLimit() int {
	return s.config.LokiQueryLimit
}

// Helper to check if string contains any of the substrings (used by watcher)
func containsAny(s string, substrs ...string) bool {
	lower := strings.ToLower(s)
	for _, sub := range substrs {
		if strings.Contains(lower, sub) {
			return true
		}
	}
	return false
}
