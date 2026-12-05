package evalcontract

import (
	"math"
	"reflect"
	"testing"
)

func costPtr(value int64) *int64 { return &value }

func TestBuildTrialMetricsPassAtKAndCost(t *testing.T) {
	in := TrialMetricsInput{
		ExperimentID: "exp-1",
		K:            2,
		Trials: []TrialObservation{
			{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass, CostMicros: costPtr(100)},
			{ItemID: "a", Trial: 2, Outcome: TrialOutcomeFail, CostMicros: costPtr(100)},
			{ItemID: "b", Trial: 1, Outcome: TrialOutcomePass, CostMicros: costPtr(100)},
			{ItemID: "b", Trial: 2, Outcome: TrialOutcomePass, CostMicros: costPtr(100)},
		},
	}
	result, err := BuildTrialMetrics(in)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != TrialMetricsStatusAvailable || result.ItemTotal != 2 || result.ObservedTrials != 4 || result.PassedTrials != 3 {
		t.Fatalf("unexpected aggregate: %#v", result)
	}
	if result.MissingTrials != 0 || result.PassAtK == nil || result.PassPowK == nil {
		t.Fatalf("unexpected evidence state: %#v", result)
	}
	assertFloat(t, "pass@2", *result.PassAtK, 1)
	assertFloat(t, "pass^2", *result.PassPowK, 0.5)
	assertFloat(t, "pass rate", *result.PassRate, 0.75)
	if result.PassRateCI == nil || result.PassRateCI.Lower >= *result.PassRate || result.PassRateCI.Upper <= *result.PassRate {
		t.Fatalf("unexpected interval: %#v", result.PassRateCI)
	}
	if result.Cost.Status != TrialMetricsStatusAvailable || result.Cost.TotalMicros == nil || *result.Cost.TotalMicros != 400 {
		t.Fatalf("unexpected cost total: %#v", result.Cost)
	}
	if result.Cost.CostPerSuccessMicros == nil {
		t.Fatal("expected cost per success")
	}
	assertFloat(t, "cost per success", *result.Cost.CostPerSuccessMicros, 400.0/3.0)
	if result.Digest == "" {
		t.Fatal("expected digest")
	}
}

func TestBuildTrialMetricsKOnePerItem(t *testing.T) {
	result, err := BuildTrialMetrics(TrialMetricsInput{ExperimentID: "exp-1", K: 1, Trials: []TrialObservation{
		{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass},
		{ItemID: "a", Trial: 2, Outcome: TrialOutcomeFail},
	}})
	if err != nil {
		t.Fatal(err)
	}
	assertFloat(t, "pass@1", *result.PassAtK, 0.5)
	assertFloat(t, "pass^1", *result.PassPowK, 0.5)
}

func TestBuildTrialMetricsInsufficientObservationsAndMissingOutcome(t *testing.T) {
	result, err := BuildTrialMetrics(TrialMetricsInput{ExperimentID: "exp-1", K: 2, Trials: []TrialObservation{
		{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass, CostMicros: costPtr(10)},
		{ItemID: "a", Trial: 2, Outcome: TrialOutcomeMissing},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != TrialMetricsStatusInsufficientEvidence || result.PassAtK != nil || result.PassPowK != nil {
		t.Fatalf("expected aggregate insufficient evidence: %#v", result)
	}
	if result.Items[0].Status != TrialMetricsStatusInsufficientEvidence || result.Items[0].PassAtK != nil {
		t.Fatalf("expected item insufficient evidence: %#v", result.Items[0])
	}
	if result.MissingTrials != 1 || result.ObservedTrials != 1 {
		t.Fatalf("unexpected trial counts: %#v", result)
	}
	if result.Cost.Status != TrialMetricsStatusInsufficientEvidence || result.Cost.CostPerSuccessMicros != nil || result.Cost.MissingCosts != 1 {
		t.Fatalf("expected missing cost evidence: %#v", result.Cost)
	}
	if result.Cost.TotalMicros == nil || *result.Cost.TotalMicros != 10 {
		t.Fatalf("expected partial recorded cost: %#v", result.Cost)
	}
}

func TestBuildTrialMetricsZeroCostIsNotMissing(t *testing.T) {
	result, err := BuildTrialMetrics(TrialMetricsInput{ExperimentID: "exp-1", K: 1, Trials: []TrialObservation{
		{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass, CostMicros: costPtr(0)},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Cost.Status != TrialMetricsStatusAvailable || result.Cost.MissingCosts != 0 {
		t.Fatalf("expected available zero cost: %#v", result.Cost)
	}
	if result.Cost.TotalMicros == nil || *result.Cost.TotalMicros != 0 {
		t.Fatalf("expected recorded zero total: %#v", result.Cost)
	}
	if result.Cost.CostPerSuccessMicros == nil || *result.Cost.CostPerSuccessMicros != 0 {
		t.Fatalf("expected zero cost per success: %#v", result.Cost)
	}
}

func TestBuildTrialMetricsDeterministicAndDuplicateRejected(t *testing.T) {
	trials := []TrialObservation{
		{ItemID: "b", Trial: 1, Outcome: TrialOutcomePass, CostMicros: costPtr(5)},
		{ItemID: "a", Trial: 1, Outcome: TrialOutcomeFail, CostMicros: costPtr(3)},
		{ItemID: "a", Trial: 2, Outcome: TrialOutcomePass, CostMicros: costPtr(2)},
		{ItemID: "b", Trial: 2, Outcome: TrialOutcomePass, CostMicros: costPtr(1)},
	}
	first, err := BuildTrialMetrics(TrialMetricsInput{ExperimentID: "exp-1", K: 2, Trials: trials})
	if err != nil {
		t.Fatal(err)
	}
	reversed := []TrialObservation{trials[3], trials[2], trials[1], trials[0]}
	second, err := BuildTrialMetrics(TrialMetricsInput{ExperimentID: "exp-1", K: 2, Trials: reversed})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("non-deterministic result: %#v %#v", first, second)
	}
	if _, err := BuildTrialMetrics(TrialMetricsInput{ExperimentID: "exp-1", K: 1, Trials: []TrialObservation{
		{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass},
		{ItemID: "a", Trial: 1, Outcome: TrialOutcomeFail},
	}}); err == nil || err.Error() != ReasonTrialMetricsDuplicateTrial {
		t.Fatalf("expected duplicate rejection, got %v", err)
	}
}

func TestBuildTrialMetricsRejectsMalformedEvidence(t *testing.T) {
	base := func(trials []TrialObservation) TrialMetricsInput {
		return TrialMetricsInput{ExperimentID: "exp-1", K: 1, Trials: trials}
	}
	cases := []struct {
		name string
		in   TrialMetricsInput
		want string
	}{
		{"version", TrialMetricsInput{Version: "eval_trial_metrics.v2", ExperimentID: "exp-1", K: 1, Trials: []TrialObservation{{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass}}}, ReasonTrialMetricsSchemaDrift},
		{"experiment", TrialMetricsInput{K: 1, Trials: []TrialObservation{{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass}}}, ReasonTrialMetricsSchemaDrift},
		{"zero trials", TrialMetricsInput{ExperimentID: "exp-1", K: 1}, ReasonTrialMetricsSchemaDrift},
		{"k", TrialMetricsInput{ExperimentID: "exp-1", K: 1001, Trials: []TrialObservation{{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass}}}, ReasonTrialMetricsSchemaDrift},
		{"z", TrialMetricsInput{ExperimentID: "exp-1", K: 1, Z: -1, Trials: []TrialObservation{{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass}}}, ReasonTrialMetricsSchemaDrift},
		{"item", base([]TrialObservation{{ItemID: " ", Trial: 1, Outcome: TrialOutcomePass}}), ReasonTrialMetricsSchemaDrift},
		{"trial index", base([]TrialObservation{{ItemID: "a", Trial: 0, Outcome: TrialOutcomePass}}), ReasonTrialMetricsSchemaDrift},
		{"outcome", base([]TrialObservation{{ItemID: "a", Trial: 1, Outcome: "skip"}}), ReasonTrialMetricsSchemaDrift},
		{"negative cost", base([]TrialObservation{{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass, CostMicros: costPtr(-1)}}), ReasonTrialMetricsCostInvalid},
		{"overflow", base([]TrialObservation{
			{ItemID: "a", Trial: 1, Outcome: TrialOutcomePass, CostMicros: costPtr(math.MaxInt64)},
			{ItemID: "a", Trial: 2, Outcome: TrialOutcomePass, CostMicros: costPtr(1)},
		}), ReasonTrialMetricsArithmeticOverflow},
		{"all missing", base([]TrialObservation{{ItemID: "a", Trial: 1, Outcome: TrialOutcomeMissing}}), ReasonTrialMetricsEvidenceMissing},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := BuildTrialMetrics(tc.in); err == nil || err.Error() != tc.want {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}

func TestWilsonIntervalBounds(t *testing.T) {
	interval, err := WilsonInterval(0, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	assertFloat(t, "zero lower", interval.Lower, 0)
	assertFloat(t, "zero upper", interval.Upper, 0.2775)
	if interval.Z != TrialMetricsDefaultZ {
		t.Fatalf("expected default z, got %v", interval.Z)
	}
	interval, err = WilsonInterval(10, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	assertFloat(t, "full lower", interval.Lower, 0.7225)
	assertFloat(t, "full upper", interval.Upper, 1)
	for _, tc := range []struct {
		successes, total int
		z                float64
	}{
		{-1, 10, 0},
		{11, 10, 0},
		{1, 0, 0},
		{1, 10, -1},
	} {
		if _, err := WilsonInterval(tc.successes, tc.total, tc.z); err == nil {
			t.Fatalf("expected invalid interval for %#v", tc)
		}
	}
}

func pairedOutcomes(pairs [][2]string) []PairedTrialOutcome {
	outcomes := make([]PairedTrialOutcome, 0, len(pairs))
	for i, pair := range pairs {
		outcomes = append(outcomes, PairedTrialOutcome{ItemID: "i", Trial: i + 1, Baseline: pair[0], Candidate: pair[1]})
	}
	return outcomes
}

func TestComparePairedTrialsCandidateBetter(t *testing.T) {
	pairs := make([][2]string, 0, 12)
	for i := 0; i < 10; i++ {
		pairs = append(pairs, [2]string{TrialOutcomeFail, TrialOutcomePass})
	}
	for i := 0; i < 2; i++ {
		pairs = append(pairs, [2]string{TrialOutcomePass, TrialOutcomeFail})
	}
	result, err := ComparePairedTrials(PairedTrialInput{
		BaselineExperimentID:  "base",
		CandidateExperimentID: "candidate",
		Outcomes:              pairedOutcomes(pairs),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != PairedComparisonCandidateBetter || result.CandidateOnly != 10 || result.BaselineOnly != 2 {
		t.Fatalf("unexpected comparison: %#v", result)
	}
	if result.PValue == nil || result.ChiSquare == nil {
		t.Fatalf("expected statistics: %#v", result)
	}
	assertFloat(t, "p value", *result.PValue, 0.03857)
	assertFloat(t, "chi square", *result.ChiSquare, 49.0/12.0)
}

func TestComparePairedTrialsBaselineBetterAndNoDifference(t *testing.T) {
	pairs := make([][2]string, 0, 12)
	for i := 0; i < 10; i++ {
		pairs = append(pairs, [2]string{TrialOutcomePass, TrialOutcomeFail})
	}
	for i := 0; i < 2; i++ {
		pairs = append(pairs, [2]string{TrialOutcomeFail, TrialOutcomePass})
	}
	result, err := ComparePairedTrials(PairedTrialInput{BaselineExperimentID: "base", CandidateExperimentID: "candidate", Outcomes: pairedOutcomes(pairs)})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != PairedComparisonBaselineBetter {
		t.Fatalf("expected baseline better: %#v", result)
	}
	result, err = ComparePairedTrials(PairedTrialInput{BaselineExperimentID: "base", CandidateExperimentID: "candidate",
		Outcomes: pairedOutcomes([][2]string{{TrialOutcomePass, TrialOutcomeFail}, {TrialOutcomeFail, TrialOutcomePass}, {TrialOutcomePass, TrialOutcomePass}})})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != PairedComparisonNoDifference || result.PValue == nil || *result.PValue != 1 {
		t.Fatalf("expected no difference: %#v", result)
	}
}

func TestComparePairedTrialsMissingPairIsInsufficient(t *testing.T) {
	result, err := ComparePairedTrials(PairedTrialInput{BaselineExperimentID: "base", CandidateExperimentID: "candidate",
		Outcomes: pairedOutcomes([][2]string{
			{TrialOutcomePass, TrialOutcomePass},
			{TrialOutcomePass, TrialOutcomeMissing},
			{TrialOutcomeFail, TrialOutcomePass},
		})})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != PairedComparisonInsufficientEvidence || result.Missing != 1 || result.ConcordantPass != 1 || result.CandidateOnly != 1 {
		t.Fatalf("unexpected missing evidence result: %#v", result)
	}
	if result.PValue != nil || result.ChiSquare != nil {
		t.Fatalf("missing evidence must not report statistics: %#v", result)
	}
	if result.Digest == "" {
		t.Fatal("expected digest")
	}
}

func TestComparePairedTrialsDeterministicAndRejectsMalformed(t *testing.T) {
	outcomes := pairedOutcomes([][2]string{
		{TrialOutcomeFail, TrialOutcomePass},
		{TrialOutcomePass, TrialOutcomePass},
		{TrialOutcomeFail, TrialOutcomeFail},
		{TrialOutcomePass, TrialOutcomePass},
	})
	first, err := ComparePairedTrials(PairedTrialInput{BaselineExperimentID: "base", CandidateExperimentID: "candidate", Outcomes: outcomes})
	if err != nil {
		t.Fatal(err)
	}
	reversed := []PairedTrialOutcome{outcomes[3], outcomes[2], outcomes[1], outcomes[0]}
	second, err := ComparePairedTrials(PairedTrialInput{BaselineExperimentID: "base", CandidateExperimentID: "candidate", Outcomes: reversed})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("non-deterministic comparison: %#v %#v", first, second)
	}
	cases := []struct {
		name string
		in   PairedTrialInput
		want string
	}{
		{"empty", PairedTrialInput{BaselineExperimentID: "base", CandidateExperimentID: "candidate"}, ReasonTrialMetricsSchemaDrift},
		{"missing ids", PairedTrialInput{Outcomes: outcomes}, ReasonTrialMetricsSchemaDrift},
		{"alpha", PairedTrialInput{BaselineExperimentID: "base", CandidateExperimentID: "candidate", Alpha: 1, Outcomes: outcomes}, ReasonTrialMetricsSchemaDrift},
		{"outcome", PairedTrialInput{BaselineExperimentID: "base", CandidateExperimentID: "candidate",
			Outcomes: []PairedTrialOutcome{{ItemID: "i", Trial: 1, Baseline: "skip", Candidate: TrialOutcomePass}}}, ReasonTrialMetricsSchemaDrift},
		{"duplicate", PairedTrialInput{BaselineExperimentID: "base", CandidateExperimentID: "candidate",
			Outcomes: []PairedTrialOutcome{
				{ItemID: "i", Trial: 1, Baseline: TrialOutcomePass, Candidate: TrialOutcomePass},
				{ItemID: "i", Trial: 1, Baseline: TrialOutcomeFail, Candidate: TrialOutcomePass},
			}}, ReasonTrialMetricsDuplicateTrial},
		{"all missing", PairedTrialInput{BaselineExperimentID: "base", CandidateExperimentID: "candidate",
			Outcomes: []PairedTrialOutcome{{ItemID: "i", Trial: 1, Baseline: TrialOutcomeMissing, Candidate: TrialOutcomeMissing}}}, ReasonTrialMetricsEvidenceMissing},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ComparePairedTrials(tc.in); err == nil || err.Error() != tc.want {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}

func assertFloat(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-4 {
		t.Fatalf("%s: got %v, want %v", name, got, want)
	}
}
