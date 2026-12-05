package evalcontract

import (
	"fmt"
	"sort"
	"strings"
)

const RegressionSampleVersionV1 = "eval_regression_sample.v1"

const (
	RegressionSampleStatusNew       = "new"
	RegressionSampleStatusDuplicate = "duplicate"
	RegressionSampleStatusRejected  = "rejected"
)

const (
	ReasonRegressionSampleSchemaDrift         = "regression_sample_schema_drift"
	ReasonRegressionSampleDuplicateTrajectory = "regression_sample_duplicate_trajectory"
	ReasonRegressionSampleFirstErrorDrift     = "regression_sample_first_error_drift"
	ReasonRegressionSampleNotFailure          = "not_failure"
	ReasonRegressionSampleAlreadyRegistered   = "already_registered"
	ReasonRegressionSampleDuplicateInBatch    = "duplicate_in_batch"
)

const RegressionSampleMaxItems = 1000

var regressionFailureStates = map[string]struct{}{
	"failed":    {},
	"aborted":   {},
	"timed_out": {},
	"cancelled": {},
	"canceled":  {},
	"rejected":  {},
	"denied":    {},
}

// FailedTrajectory carries reference-only facts for one failed attempt. It
// intentionally has no field for raw prompts, tool output or payload bodies.
type FailedTrajectory struct {
	RunID                 string                          `json:"run_id"`
	StepID                string                          `json:"step_id,omitempty"`
	TraceID               string                          `json:"trace_id,omitempty"`
	TerminalState         string                          `json:"terminal_state"`
	FailureClass          string                          `json:"failure_class"`
	CorpusItemID          string                          `json:"corpus_item_id"`
	Reproduction          Reference                       `json:"reproduction"`
	ObservedDigest        string                          `json:"observed_digest"`
	Attempts              int                             `json:"attempts,omitempty"`
	FirstErrorAttribution *FirstErrorAttributionReference `json:"first_error_attribution,omitempty"`
	Evidence              []AttributionReference          `json:"evidence,omitempty"`
}

type RegressionSampleInput struct {
	Version            string             `json:"version"`
	CorpusVersion      string             `json:"corpus_version"`
	ExistingSignatures []string           `json:"existing_signatures,omitempty"`
	Trajectories       []FailedTrajectory `json:"trajectories"`
}

// RegressionBadcaseCandidate is a review-only suggestion. It is not a
// classified badcase and MUST NOT be persisted without human review.
type RegressionBadcaseCandidate struct {
	ID                    string                          `json:"id"`
	Category              string                          `json:"category"`
	CorpusItemID          string                          `json:"corpus_item_id"`
	RunID                 string                          `json:"run_id"`
	StepID                string                          `json:"step_id,omitempty"`
	TraceID               string                          `json:"trace_id,omitempty"`
	Reproduction          Reference                       `json:"reproduction"`
	ObservedDigest        string                          `json:"observed_digest"`
	FirstErrorAttribution *FirstErrorAttributionReference `json:"first_error_attribution,omitempty"`
}

type RegressionSample struct {
	ID                    string                          `json:"id"`
	Signature             string                          `json:"signature"`
	Status                string                          `json:"status"`
	Reason                string                          `json:"reason,omitempty"`
	RunID                 string                          `json:"run_id"`
	StepID                string                          `json:"step_id,omitempty"`
	TraceID               string                          `json:"trace_id,omitempty"`
	TerminalState         string                          `json:"terminal_state"`
	FailureClass          string                          `json:"failure_class"`
	CorpusItemID          string                          `json:"corpus_item_id"`
	ObservedDigest        string                          `json:"observed_digest"`
	Attempts              int                             `json:"attempts,omitempty"`
	Reproduction          Reference                       `json:"reproduction"`
	FirstErrorAttribution *FirstErrorAttributionReference `json:"first_error_attribution,omitempty"`
	Evidence              []AttributionReference          `json:"evidence,omitempty"`
	BadcaseCandidate      *RegressionBadcaseCandidate     `json:"badcase_candidate,omitempty"`
}

type RegressionSampleResult struct {
	Version        string             `json:"version"`
	CorpusVersion  string             `json:"corpus_version"`
	Samples        []RegressionSample `json:"samples"`
	NewCount       int                `json:"new_count"`
	DuplicateCount int                `json:"duplicate_count"`
	RejectedCount  int                `json:"rejected_count"`
	Digest         string             `json:"digest"`
}

// BuildRegressionSamples converts failed-trajectory facts into deduplicated,
// review-only regression sample candidates. It performs no I/O and never
// persists corpus or badcase state.
func BuildRegressionSamples(in RegressionSampleInput) (RegressionSampleResult, error) {
	in.Version = strings.ToLower(strings.TrimSpace(in.Version))
	in.CorpusVersion = strings.ToLower(strings.TrimSpace(in.CorpusVersion))
	if in.Version == "" {
		in.Version = RegressionSampleVersionV1
	}
	if in.Version != RegressionSampleVersionV1 || in.CorpusVersion != CorpusVersionV1 ||
		len(in.Trajectories) == 0 || len(in.Trajectories) > RegressionSampleMaxItems ||
		len(in.ExistingSignatures) > RegressionSampleMaxItems {
		return RegressionSampleResult{}, fmt.Errorf("%s", ReasonRegressionSampleSchemaDrift)
	}

	existing := make(map[string]struct{}, len(in.ExistingSignatures))
	for _, signature := range in.ExistingSignatures {
		normalized := strings.ToLower(strings.TrimSpace(signature))
		if normalized != "" {
			existing[normalized] = struct{}{}
		}
	}
	seenTrajectory := make(map[string]struct{}, len(in.Trajectories))
	seenSignature := make(map[string]struct{}, len(in.Trajectories))
	trajectories := make([]FailedTrajectory, len(in.Trajectories))
	for i := range in.Trajectories {
		trajectory := in.Trajectories[i]
		trajectory.RunID = strings.TrimSpace(trajectory.RunID)
		trajectory.StepID = strings.TrimSpace(trajectory.StepID)
		trajectory.TraceID = strings.TrimSpace(trajectory.TraceID)
		trajectory.TerminalState = strings.ToLower(strings.TrimSpace(trajectory.TerminalState))
		trajectory.FailureClass = strings.TrimSpace(trajectory.FailureClass)
		trajectory.CorpusItemID = strings.TrimSpace(trajectory.CorpusItemID)
		trajectory.ObservedDigest = strings.TrimSpace(trajectory.ObservedDigest)
		trajectories[i] = trajectory
	}
	// Sorting by stable identity before deduplication ensures that a repeated
	// signature always attributes "new" to the same trajectory.
	sort.SliceStable(trajectories, func(i, j int) bool {
		if trajectories[i].RunID != trajectories[j].RunID {
			return trajectories[i].RunID < trajectories[j].RunID
		}
		if trajectories[i].StepID != trajectories[j].StepID {
			return trajectories[i].StepID < trajectories[j].StepID
		}
		return trajectories[i].TraceID < trajectories[j].TraceID
	})
	result := RegressionSampleResult{
		Version:       RegressionSampleVersionV1,
		CorpusVersion: CorpusVersionV1,
		Samples:       make([]RegressionSample, 0, len(trajectories)),
	}
	for i := range trajectories {
		trajectory := trajectories[i]
		if trajectory.Attempts < 0 {
			return RegressionSampleResult{}, fmt.Errorf("%s", ReasonRegressionSampleSchemaDrift)
		}
		normalizeReference(&trajectory.Reproduction)
		if trajectory.RunID == "" || trajectory.TerminalState == "" || trajectory.FailureClass == "" ||
			trajectory.CorpusItemID == "" || trajectory.ObservedDigest == "" ||
			(trajectory.Reproduction.URI == "" && trajectory.Reproduction.Digest == "") {
			return RegressionSampleResult{}, fmt.Errorf("%s", ReasonRegressionSampleSchemaDrift)
		}
		if trajectory.StepID != "" {
			key := trajectory.RunID + "\x00" + trajectory.StepID
			if _, duplicate := seenTrajectory[key]; duplicate {
				return RegressionSampleResult{}, fmt.Errorf("%s", ReasonRegressionSampleDuplicateTrajectory)
			}
			seenTrajectory[key] = struct{}{}
		}
		var attribution *FirstErrorAttributionReference
		if trajectory.FirstErrorAttribution != nil {
			reference, err := normalizeFirstErrorAttributionReference(*trajectory.FirstErrorAttribution)
			if err != nil {
				return RegressionSampleResult{}, err
			}
			if reference.RunID != trajectory.RunID || reference.CorpusItemID != trajectory.CorpusItemID ||
				(trajectory.StepID != "" && reference.StepID != trajectory.StepID) {
				return RegressionSampleResult{}, fmt.Errorf("%s", ReasonRegressionSampleFirstErrorDrift)
			}
			attribution = &reference
		}
		evidence, err := normalizeAttributionReferences(trajectory.Evidence)
		if err != nil {
			return RegressionSampleResult{}, err
		}

		signature, err := regressionSampleSignature(trajectory, attribution)
		if err != nil {
			return RegressionSampleResult{}, err
		}
		sample := RegressionSample{
			ID:                    "rs-" + signature[:12],
			Signature:             signature,
			Status:                RegressionSampleStatusNew,
			RunID:                 trajectory.RunID,
			StepID:                trajectory.StepID,
			TraceID:               trajectory.TraceID,
			TerminalState:         trajectory.TerminalState,
			FailureClass:          trajectory.FailureClass,
			CorpusItemID:          trajectory.CorpusItemID,
			ObservedDigest:        trajectory.ObservedDigest,
			Attempts:              trajectory.Attempts,
			Reproduction:          trajectory.Reproduction,
			FirstErrorAttribution: attribution,
			Evidence:              evidence,
		}
		if _, eligible := regressionFailureStates[trajectory.TerminalState]; !eligible {
			sample.Status = RegressionSampleStatusRejected
			sample.Reason = ReasonRegressionSampleNotFailure
			result.RejectedCount++
			result.Samples = append(result.Samples, sample)
			continue
		}
		if _, exists := existing[signature]; exists {
			sample.Status = RegressionSampleStatusDuplicate
			sample.Reason = ReasonRegressionSampleAlreadyRegistered
			result.DuplicateCount++
			result.Samples = append(result.Samples, sample)
			continue
		}
		if _, duplicate := seenSignature[signature]; duplicate {
			sample.Status = RegressionSampleStatusDuplicate
			sample.Reason = ReasonRegressionSampleDuplicateInBatch
			result.DuplicateCount++
			result.Samples = append(result.Samples, sample)
			continue
		}
		seenSignature[signature] = struct{}{}
		sample.BadcaseCandidate = &RegressionBadcaseCandidate{
			ID:                    sample.ID,
			Category:              sample.FailureClass,
			CorpusItemID:          sample.CorpusItemID,
			RunID:                 sample.RunID,
			StepID:                sample.StepID,
			TraceID:               sample.TraceID,
			Reproduction:          sample.Reproduction,
			ObservedDigest:        sample.ObservedDigest,
			FirstErrorAttribution: sample.FirstErrorAttribution,
		}
		result.NewCount++
		result.Samples = append(result.Samples, sample)
	}
	sort.SliceStable(result.Samples, func(i, j int) bool {
		left, right := result.Samples[i], result.Samples[j]
		if left.Signature != right.Signature {
			return left.Signature < right.Signature
		}
		if left.RunID != right.RunID {
			return left.RunID < right.RunID
		}
		if left.StepID != right.StepID {
			return left.StepID < right.StepID
		}
		return left.TraceID < right.TraceID
	})
	digest, err := digestValue(result)
	if err != nil {
		return RegressionSampleResult{}, err
	}
	result.Digest = digest
	return result, nil
}

func regressionSampleSignature(trajectory FailedTrajectory, attribution *FirstErrorAttributionReference) (string, error) {
	canonical := struct {
		CorpusItemID          string
		FailureClass          string
		TerminalState         string
		ObservedDigest        string
		Reproduction          Reference
		FirstErrorAttribution *FirstErrorAttributionReference
	}{
		CorpusItemID:          trajectory.CorpusItemID,
		FailureClass:          trajectory.FailureClass,
		TerminalState:         trajectory.TerminalState,
		ObservedDigest:        trajectory.ObservedDigest,
		Reproduction:          trajectory.Reproduction,
		FirstErrorAttribution: attribution,
	}
	return digestValue(canonical)
}
