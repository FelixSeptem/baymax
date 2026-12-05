package diagnosticsreplay

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func readRegressionSampleFixture(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/eval_regression_sample.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestRegressionSampleFixtureSuccess(t *testing.T) {
	result, err := EvaluateRegressionSampleFixture(readRegressionSampleFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if result.NewCount != 1 || result.DuplicateCount != 1 || result.RejectedCount != 1 || countCandidates(result) != 1 {
		t.Fatalf("unexpected fixture result: %#v", result)
	}
	if result.Digest == "" {
		t.Fatal("expected digest")
	}
}

func TestRegressionSampleFixtureDriftClassification(t *testing.T) {
	raw := readRegressionSampleFixture(t)
	var fixture RegressionSampleFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	fixture.Expected.NewCount = 2
	drifted, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EvaluateRegressionSampleFixture(drifted); err == nil || !strings.Contains(err.Error(), RegressionSampleFixtureDrift) {
		t.Fatalf("expected fixture drift, got %v", err)
	}

	unknown := strings.Replace(string(raw), `"run_id": "run-a",`, `"raw_body": "secret", "run_id": "run-a",`, 1)
	if _, err := ParseRegressionSampleFixtureJSON([]byte(unknown)); err == nil || !strings.Contains(err.Error(), RegressionSampleFixtureSchemaDrift) {
		t.Fatalf("expected schema drift, got %v", err)
	}

	badVersion := strings.Replace(string(raw), `"version": "eval_regression_sample.v1"`, `"version": "eval_regression_sample.v2"`, 1)
	if _, err := ParseRegressionSampleFixtureJSON([]byte(badVersion)); err == nil || !strings.Contains(err.Error(), RegressionSampleFixtureSchemaDrift) {
		t.Fatalf("expected version drift, got %v", err)
	}
}
