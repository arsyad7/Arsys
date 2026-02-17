#!/bin/bash

API_URL="http://localhost:8080"

echo "=== Testing Arsys AI-Cad API ==="

# 1. Health Check
echo -e "\n1. Health Check"
curl -s "${API_URL}/api/health" | jq .

# 2. Analyze Pod
echo -e "\n2. Analyze Pod (sample-app)"
curl -s -X POST "${API_URL}/api/analyze" \
  -H "Content-Type: application/json" \
  -d '{
    "pod_name": "arsys-sample-app",
    "namespace": "test",
    "time_range": "10m"
  }' | jq .

# 3. DevOps Query
echo -e "\n3. DevOps Query"
curl -s -X POST "${API_URL}/api/query" \
  -H "Content-Type: application/json" \
  -d '{
    "query": "Kenapa pod sample-app ada error?",
    "namespace": "test",
    "time_range": "10m"
  }' | jq .

# 4. List Incidents
echo -e "\n4. List Incidents"
curl -s "${API_URL}/api/incidents" | jq .

# 5. List Incidents (filtered by namespace)
echo -e "\n5. List Incidents (namespace=test)"
curl -s "${API_URL}/api/incidents?namespace=test" | jq .

# 6. List Incidents (filtered by severity)
echo -e "\n6. List Incidents (severity=critical)"
curl -s "${API_URL}/api/incidents?severity=critical" | jq .

echo -e "\n\n=== Testing Complete ==="
