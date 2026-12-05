package evalcontract

import (
	"reflect"
	"testing"
)

func regressionTrajectory(runID, stepID, terminal, corpusItem, reproduction, observed string) FailedTrajectory {
	return FailedTrajectory{
		RunID:          runID,
		StepID:         stepID,
		TerminalState:  terminal,
		FailureClass:   "tool_error",
		CorpusItemID:   corpusItem,
		Reproduction:   Reference{URI: "artifact://" + runID + "/repro", Digest: reproduction},
		ObservedDigest: observed,
	}
}

func TestBuildRegressionSamplesNewDuplicateAndRejected(t *testing.T) {
	trajectories := []FailedTrajectory{
		regressionTrajectory("run-a", "step-1", "failed", "task-1", "repro-a", "observed-a"),
		{
			RunID: "run-b", StepID: "step-1", TerminalState: "failed", FailureClass: "tool_error",
			CorpusItemID: "task-1", Reproduction: Reference{URI: "artifact://run-a/repro", Digest: "repro-a"},
			ObservedDigest: "observed-a",
		},
		regressionTrajectory("run-c", "step-1", "succeeded", "task-2", "repro-c", "observed-c"),
	}
	result, err := BuildRegressionSamples(RegressionSampleInput{
		CorpusVersion: CorpusVersionV1,
		Trajectories:  trajectories,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.NewCount != 1 || result.DuplicateCount != 1 || result.RejectedCount != 1 || len(result.Samples) != 3 {
		t.Fatalf("unexpected counts: %#v", result)
	}
	if result.Digest == "" {
		t.Fatal("expected digest")
	}
	candidates := 0
	for i := range result.Samples {
		sample := result.Samples[i]
		if sample.ID == "" || sample.Signature == "" || sample.ID != "rs-"+sample.Signature[:12] {
			t.Fatalf("unexpected sample identity: %#v", sample)
		}
		if sample.BadcaseCandidate != nil {
			candidates++
			if sample.BadcaseCandidate.ID != sample.ID || sample.BadcaseCandidate.Category != sample.FailureClass {
				t.Fatalf("unexpected candidate: %#v", sample.BadcaseCandidate)
			}
		}
		switch sample.Status {
		case RegressionSampleStatusDuplicate:
			if sample.Reason != ReasonRegressionSampleDuplicateInBatch {
				t.Fatalf("unexpected duplicate reason: %#v", sample)
			}
		case RegressionSampleStatusRejected:
			if sample.Reason != ReasonRegressionSampleNotFailure {
				t.Fatalf("unexpected rejected reason: %#v", sample)
			}
		}
	}
	if candidates != 1 {
		t.Fatalf("expected one candidate, got %d", candidates)
	}
	for i := 1; i < len(result.Samples); i++ {
		if result.Samples[i-1].Signature > result.Samples[i].Signature {
			t.Fatalf("samples are not sorted: %#v", result.Samples)
		}
	}
}

func TestBuildRegressionSamplesExistingSignatureAndDeterminism(t *testing.T) {
	first, err := BuildRegressionSamples(RegressionSampleInput{
		CorpusVersion: CorpusVersionV1,
		Trajectories:  []FailedTrajectory{regressionTrajectory("run-a", "step-1", "failed", "task-1", "repro-a", "observed-a")},
	})
	if err != nil {
		t.Fatal(err)
	}
	signature := first.Samples[0].Signature
	second, err := BuildRegressionSamples(RegressionSampleInput{
		CorpusVersion:      CorpusVersionV1,
		ExistingSignatures: []string{signature},
		Trajectories: []FailedTrajectory{{
			RunID: "run-d", StepID: "step-1", TerminalState: "failed", FailureClass: "tool_error",
			CorpusItemID: "task-1", Reproduction: Reference{URI: "artifact://run-a/repro", Digest: "repro-a"},
			ObservedDigest: "observed-a",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if second.DuplicateCount != 1 || second.Samples[0].Reason != ReasonRegressionSampleAlreadyRegistered || second.Samples[0].BadcaseCandidate != nil {
		t.Fatalf("expected existing registration: %#v", second)
	}

	reversed := []FailedTrajectory{
		regressionTrajectory("run-c", "step-1", "succeeded", "task-2", "repro-c", "observed-c"),
		{
			RunID: "run-b", StepID: "step-1", TerminalState: "failed", FailureClass: "tool_error",
			CorpusItemID: "task-1", Reproduction: Reference{URI: "artifact://run-a/repro", Digest: "repro-a"},
			ObservedDigest: "observed-a",
		},
		regressionTrajectory("run-a", "step-1", "failed", "task-1", "repro-a", "observed-a"),
	}
	a, err := BuildRegressionSamples(RegressionSampleInput{CorpusVersion: CorpusVersionV1, Trajectories: reversed})
	if err != nil {
		t.Fatal(err)
	}
	ordered := []FailedTrajectory{reversed[2], reversed[1], reversed[0]}
	b, err := BuildRegressionSamples(RegressionSampleInput{CorpusVersion: CorpusVersionV1, Trajectories: ordered})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("non-deterministic result: %#v %#v", a, b)
	}
}

func TestBuildRegressionSamplesRejectsMalformedEvidence(t *testing.T) {
	base := func(trajectories ...FailedTrajectory) RegressionSampleInput {
		return RegressionSampleInput{CorpusVersion: CorpusVersionV1, Trajectories: trajectories}
	}
	cases := []struct {
		name string
		in   RegressionSampleInput
		want string
	}{
		{"version", RegressionSampleInput{Version: "eval_regression_sample.v2", CorpusVersion: CorpusVersionV1,
			Trajectories: []FailedTrajectory{regressionTrajectory("run-a", "step-1", "failed", "task-1", "repro-a", "observed-a")}}, ReasonRegressionSampleSchemaDrift},
		{"corpus version", RegressionSampleInput{Version: RegressionSampleVersionV1, CorpusVersion: "evaluation_corpus.v2",
			Trajectories: []FailedTrajectory{regressionTrajectory("run-a", "step-1", "failed", "task-1", "repro-a", "observed-a")}}, ReasonRegressionSampleSchemaDrift},
		{"empty", RegressionSampleInput{CorpusVersion: CorpusVersionV1}, ReasonRegressionSampleSchemaDrift},
		{"missing reproduction", base(FailedTrajectory{RunID: "run-a", StepID: "step-1", TerminalState: "failed",
			FailureClass: "tool_error", CorpusItemID: "task-1", ObservedDigest: "observed-a"}), ReasonRegressionSampleSchemaDrift},
		{"missing observed", base(FailedTrajectory{RunID: "run-a", StepID: "step-1", TerminalState: "failed",
			FailureClass: "tool_error", CorpusItemID: "task-1", Reproduction: Reference{URI: "artifact://run-a"}}), ReasonRegressionSampleSchemaDrift},
		{"duplicate step", base(
			regressionTrajectory("run-a", "step-1", "failed", "task-1", "repro-a", "observed-a"),
			regressionTrajectory("run-a", "step-1", "failed", "task-1", "repro-b", "observed-b"),
		), ReasonRegressionSampleDuplicateTrajectory},
		{"first error drift", base(FailedTrajectory{
			RunID: "run-a", StepID: "step-1", TerminalState: "failed", FailureClass: "tool_error",
			CorpusItemID: "task-1", Reproduction: Reference{URI: "artifact://run-a"}, ObservedDigest: "observed-a",
			FirstErrorAttribution: &FirstErrorAttributionReference{
				Version: FirstErrorAttributionVersionV1, ID: "fe-1", CorpusItemID: "task-1", BadcaseID: "bc-1",
				RunID: "run-other", StepID: "step-1",
			},
		}), ReasonRegressionSampleFirstErrorDrift},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := BuildRegressionSamples(tc.in); err == nil || err.Error() != tc.want {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}

func TestBuildRegressionSamplesFirstErrorAndEvidence(t *testing.T) {
	trajectory := regressionTrajectory("run-a", "step-1", "failed", "task-1", "repro-a", "observed-a")
	trajectory.FirstErrorAttribution = &FirstErrorAttributionReference{
		Version: FirstErrorAttributionVersionV1, ID: "fe-1", CorpusItemID: "task-1", BadcaseID: "bc-1",
		RunID: "run-a", StepID: "step-1",
	}
	trajectory.Evidence = []AttributionReference{{Kind: "artifact", Owner: AttributionOwnerRuntime, ID: "ev-1"}}
	result, err := BuildRegressionSamples(RegressionSampleInput{CorpusVersion: CorpusVersionV1, Trajectories: []FailedTrajectory{trajectory}})
	if err != nil {
		t.Fatal(err)
	}
	sample := result.Samples[0]
	if sample.FirstErrorAttribution == nil || sample.FirstErrorAttribution.ID != "fe-1" || len(sample.Evidence) != 1 {
		t.Fatalf("unexpected references: %#v", sample)
	}
	if sample.BadcaseCandidate == nil || sample.BadcaseCandidate.FirstErrorAttribution == nil {
		t.Fatalf("expected candidate attribution: %#v", sample.BadcaseCandidate)
	}
}
