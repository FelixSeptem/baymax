package diagnosticsreplay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/FelixSeptem/baymax/runtime/evalcontract"
)

const (
	RegressionSampleFixtureSchemaDrift = "regression_sample_fixture_schema_drift"
	RegressionSampleFixtureDrift       = "regression_sample_fixture_drift"
)

type RegressionSampleExpectation struct {
	NewCount         int      `json:"new_count"`
	DuplicateCount   int      `json:"duplicate_count"`
	RejectedCount    int      `json:"rejected_count"`
	NewCandidates    int      `json:"new_candidates"`
	DuplicateReasons []string `json:"duplicate_reasons,omitempty"`
	RejectedReasons  []string `json:"rejected_reasons,omitempty"`
}

type RegressionSampleFixture struct {
	Version            string                          `json:"version"`
	CorpusVersion      string                          `json:"corpus_version"`
	ExistingSignatures []string                        `json:"existing_signatures,omitempty"`
	Trajectories       []evalcontract.FailedTrajectory `json:"trajectories"`
	Expected           RegressionSampleExpectation     `json:"expected"`
}

// ParseRegressionSampleFixtureJSON rejects unknown fields so that raw prompts,
// tool output or payload bodies cannot be smuggled into replay evidence.
func ParseRegressionSampleFixtureJSON(raw []byte) (RegressionSampleFixture, error) {
	var fixture RegressionSampleFixture
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fixture); err != nil {
		return RegressionSampleFixture{}, fmt.Errorf("%s: %v", RegressionSampleFixtureSchemaDrift, err)
	}
	if strings.TrimSpace(fixture.Version) != evalcontract.RegressionSampleVersionV1 {
		return RegressionSampleFixture{}, fmt.Errorf("%s: version", RegressionSampleFixtureSchemaDrift)
	}
	return fixture, nil
}

// EvaluateRegressionSampleFixture replays a versioned regression-sample fixture
// and compares the observable result with its declared expectations.
func EvaluateRegressionSampleFixture(raw []byte) (evalcontract.RegressionSampleResult, error) {
	fixture, err := ParseRegressionSampleFixtureJSON(raw)
	if err != nil {
		return evalcontract.RegressionSampleResult{}, err
	}
	result, err := evalcontract.BuildRegressionSamples(evalcontract.RegressionSampleInput{
		Version:            fixture.Version,
		CorpusVersion:      fixture.CorpusVersion,
		ExistingSignatures: fixture.ExistingSignatures,
		Trajectories:       fixture.Trajectories,
	})
	if err != nil {
		return evalcontract.RegressionSampleResult{}, fmt.Errorf("%s: %v", RegressionSampleFixtureDrift, err)
	}
	if result.NewCount != fixture.Expected.NewCount ||
		result.DuplicateCount != fixture.Expected.DuplicateCount ||
		result.RejectedCount != fixture.Expected.RejectedCount {
		return result, fmt.Errorf("%s: counts", RegressionSampleFixtureDrift)
	}
	if countCandidates(result) != fixture.Expected.NewCandidates {
		return result, fmt.Errorf("%s: candidates", RegressionSampleFixtureDrift)
	}
	if !sameReasons(result, evalcontract.RegressionSampleStatusDuplicate, fixture.Expected.DuplicateReasons) {
		return result, fmt.Errorf("%s: duplicate reasons", RegressionSampleFixtureDrift)
	}
	if !sameReasons(result, evalcontract.RegressionSampleStatusRejected, fixture.Expected.RejectedReasons) {
		return result, fmt.Errorf("%s: rejected reasons", RegressionSampleFixtureDrift)
	}
	return result, nil
}

func countCandidates(result evalcontract.RegressionSampleResult) int {
	count := 0
	for i := range result.Samples {
		if result.Samples[i].BadcaseCandidate != nil {
			count++
		}
	}
	return count
}

func sameReasons(result evalcontract.RegressionSampleResult, status string, expected []string) bool {
	got := make([]string, 0, len(result.Samples))
	for i := range result.Samples {
		if result.Samples[i].Status == status {
			got = append(got, result.Samples[i].Reason)
		}
	}
	want := append([]string(nil), expected...)
	sort.Strings(got)
	sort.Strings(want)
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
