package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

var errorScenarios = []struct {
	errorType string
	messages  []string
}{
	{
		errorType: "CrashLoopBackOff",
		messages: []string{
			"ERROR: Application crashed with exit code 137",
			"FATAL: Unhandled exception in main goroutine: runtime error: index out of range",
			"ERROR: Failed to initialize database connection: connection refused",
			"PANIC: runtime error: invalid memory address or nil pointer dereference",
			"ERROR: Container restarting due to liveness probe failure",
		},
	},
	{
		errorType: "OOMKilled",
		messages: []string{
			"ERROR: Container killed due to OOM - memory limit exceeded (512Mi)",
			"FATAL: Out of memory: Killed process 1 (app) total-vm:1048576kB",
			"ERROR: Memory allocation failed: cannot allocate 256MB",
			"WARNING: Memory usage at 95%% of limit (486Mi/512Mi)",
			"ERROR: OOM killer invoked - process consumed excessive memory",
		},
	},
	{
		errorType: "ImagePullBackOff",
		messages: []string{
			"ERROR: Failed to pull image 'registry.internal/app:v2.3.1': unauthorized",
			"ERROR: ImagePullBackOff: Back-off pulling image 'registry.internal/app:latest'",
			"WARNING: Failed to pull image: rpc error: code = Unknown desc = Error response from daemon",
			"ERROR: ErrImagePull: manifest for registry.internal/app:v2.3.1 not found",
		},
	},
	{
		errorType: "ConnectionError",
		messages: []string{
			"ERROR: Failed to connect to postgres:5432 - connection timed out",
			"ERROR: Redis connection refused at redis-master:6379",
			"WARNING: HTTP request to payment-service failed: dial tcp 10.96.0.1:443: i/o timeout",
			"ERROR: gRPC connection error: transport is closing",
			"ERROR: Failed to establish TLS handshake with upstream service",
		},
	},
	{
		errorType: "HighLatency",
		messages: []string{
			"WARNING: Request to /api/checkout took 15.2s (threshold: 2s)",
			"ERROR: Database query exceeded timeout: SELECT * FROM orders WHERE... (30s timeout)",
			"WARNING: Upstream service response time: 8.5s for /api/inventory",
			"ERROR: Circuit breaker OPEN for payment-service after 5 consecutive timeouts",
		},
	},
}

var normalMessages = []string{
	"INFO: Request processed successfully: GET /api/health (2ms)",
	"INFO: User authenticated: user_id=12345",
	"INFO: Order created: order_id=ORD-98765",
	"DEBUG: Cache hit for key: product_catalog_v2",
	"INFO: Background job completed: cleanup_expired_sessions (45 items)",
	"INFO: Healthcheck passed: all dependencies healthy",
}

func main() {
	appName := getEnv("APP_NAME", "arsys-sample-app")
	namespace := getEnv("NAMESPACE", "test")
	errorRate := 30 // 30% error rate

	fmt.Printf("INFO: %s starting in namespace=%s with error_rate=%d%%\n", appName, namespace, errorRate)

	for {
		if rand.Intn(100) < errorRate {
			scenario := errorScenarios[rand.Intn(len(errorScenarios))]
			msg := scenario.messages[rand.Intn(len(scenario.messages))]
			fmt.Printf("[%s] [%s/%s] %s\n",
				time.Now().Format("2006-01-02 15:04:05"),
				namespace, appName, msg,
			)
		} else {
			msg := normalMessages[rand.Intn(len(normalMessages))]
			fmt.Printf("[%s] [%s/%s] %s\n",
				time.Now().Format("2006-01-02 15:04:05"),
				namespace, appName, msg,
			)
		}

		// Random sleep between 1-5 seconds
		time.Sleep(time.Duration(1+rand.Intn(5)) * time.Second)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
