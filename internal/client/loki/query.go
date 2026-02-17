package loki

import (
	"fmt"
	"strings"
)

// QueryBuilder constructs LogQL queries
type QueryBuilder struct {
	labels     map[string]string
	lineFilter string
}

func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{
		labels: make(map[string]string),
	}
}

func (qb *QueryBuilder) Label(key, value string) *QueryBuilder {
	qb.labels[key] = value
	return qb
}

func (qb *QueryBuilder) Pod(podName string) *QueryBuilder {
	return qb.Label("pod_name", podName)
}

func (qb *QueryBuilder) Namespace(namespace string) *QueryBuilder {
	return qb.Label("namespace", namespace)
}

func (qb *QueryBuilder) Container(name string) *QueryBuilder {
	return qb.Label("container_name", name)
}

func (qb *QueryBuilder) ErrorsOnly() *QueryBuilder {
	qb.lineFilter = `|~ "(?i)(error|exception|fatal|panic|crash|oom|backoff|failed)"`
	return qb
}

func (qb *QueryBuilder) Build() string {
	pairs := make([]string, 0, len(qb.labels))
	for k, v := range qb.labels {
		if strings.Contains(v, "|") {
			pairs = append(pairs, fmt.Sprintf(`%s=~"%s"`, k, v))
		} else {
			pairs = append(pairs, fmt.Sprintf(`%s="%s"`, k, v))
		}
	}

	query := fmt.Sprintf("{%s}", strings.Join(pairs, ", "))

	if qb.lineFilter != "" {
		query += " " + qb.lineFilter
	}

	return query
}

// Convenience functions

func QueryPodLogs(podName, namespace string) string {
	return NewQueryBuilder().
		Pod(podName).
		Namespace(namespace).
		Build()
}

func QueryPodErrors(podName, namespace string) string {
	return NewQueryBuilder().
		Pod(podName).
		Namespace(namespace).
		ErrorsOnly().
		Build()
}

func QueryNamespaceErrors(namespace string) string {
	return NewQueryBuilder().
		Namespace(namespace).
		ErrorsOnly().
		Build()
}

func QueryAllErrors() string {
	return NewQueryBuilder().
		Label("namespace", ".+").
		ErrorsOnly().
		Build()
}
