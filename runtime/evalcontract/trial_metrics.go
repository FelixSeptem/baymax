package evalcontract

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const TrialMetricsVersionV1 = "eval_trial_metrics.v1"

const (
	TrialMetricsStatusAvailable            = "available"
	TrialMetricsStatusInsufficientEvidence = "insufficient-evidence"
)

const (
	TrialOutcomePass    = "pass"
	TrialOutcomeFail    = "fail"
	TrialOutcomeMissing = "missing"
)

const (
	TrialMetricsMaxItems  = 1000
	TrialMetricsMaxTrials = 10000
	TrialMetricsMaxK      = 1000
	TrialMetricsDefaultZ  = 1.96
)

const (
	ReasonTrialMetricsSchemaDrift        = "trial_metrics_schema_drift"
	ReasonTrialMetricsDuplicateTrial     = "trial_metrics_duplicate_trial"
	ReasonTrialMetricsCostInvalid        = "trial_metrics_cost_invalid"
	ReasonTrialMetricsArithmeticOverflow = "trial_metrics_arithmetic_overflow"
	ReasonTrialMetricsEvidenceMissing    = "trial_metrics_evidence_missing"
)

const (
	PairedComparisonBaselineBetter       = "baseline_better"
	PairedComparisonCandidateBetter      = "candidate_better"
	PairedComparisonNoDifference         = "no_difference"
	PairedComparisonInsufficientEvidence = "insufficient-evidence"
)

// TrialObservation records one repeated attempt for a corpus item. CostMicros is
// nullable so that a missing cost stays distinguishable from a real zero cost.
type TrialObservation struct {
	ItemID     string `json:"item_id"`
	Trial      int    `json:"trial"`
	Outcome    string `json:"outcome"`
	CostMicros *int64 `json:"cost_micros,omitempty"`
}

type TrialMetricsInput struct {
	Version      string             `json:"version"`
	ExperimentID string             `json:"experiment_id"`
	K            int                `json:"k"`
	Z            float64            `json:"z,omitempty"`
	Trials       []TrialObservation `json:"trials"`
}

type ConfidenceInterval struct {
	Lower float64 `json:"lower"`
	Upper float64 `json:"upper"`
	Z     float64 `json:"z"`
}

type TrialCostMetrics struct {
	Status               string   `json:"status"`
	TotalMicros          *int64   `json:"total_micros,omitempty"`
	SuccessfulTrials     int      `json:"successful_trials"`
	MissingCosts         int      `json:"missing_costs"`
	CostPerSuccessMicros *float64 `json:"cost_per_success_micros,omitempty"`
}

type TrialItemMetrics struct {
	ItemID   string   `json:"item_id"`
	Observed int      `json:"observed"`
	Passed   int      `json:"passed"`
	PassAtK  *float64 `json:"pass_at_k,omitempty"`
	PassPowK *float64 `json:"pass_pow_k,omitempty"`
	Status   string   `json:"status"`
}

type TrialMetricsResult struct {
	Version        string              `json:"version"`
	ExperimentID   string              `json:"experiment_id"`
	K              int                 `json:"k"`
	ItemTotal      int                 `json:"item_total"`
	ObservedTrials int                 `json:"observed_trials"`
	MissingTrials  int                 `json:"missing_trials"`
	PassedTrials   int                 `json:"passed_trials"`
	PassRate       *float64            `json:"pass_rate,omitempty"`
	PassRateCI     *ConfidenceInterval `json:"pass_rate_ci,omitempty"`
	PassAtK        *float64            `json:"pass_at_k,omitempty"`
	PassPowK       *float64            `json:"pass_pow_k,omitempty"`
	Status         string              `json:"status"`
	Items          []TrialItemMetrics  `json:"items,omitempty"`
	Cost           TrialCostMetrics    `json:"cost"`
	Digest         string              `json:"digest"`
}

// BuildTrialMetrics computes repeated-trial statistics over caller-supplied
// offline evidence. It never executes evaluations and never converts missing
// evidence into a numeric zero.
func BuildTrialMetrics(in TrialMetricsInput) (TrialMetricsResult, error) {
	in.Version = strings.ToLower(strings.TrimSpace(in.Version))
	in.ExperimentID = strings.TrimSpace(in.ExperimentID)
	if in.Version == "" {
		in.Version = TrialMetricsVersionV1
	}
	if in.Version != TrialMetricsVersionV1 || in.ExperimentID == "" || len(in.Trials) == 0 || len(in.Trials) > TrialMetricsMaxTrials {
		return TrialMetricsResult{}, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
	}
	if in.K == 0 {
		in.K = 1
	}
	if in.K < 1 || in.K > TrialMetricsMaxK {
		return TrialMetricsResult{}, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
	}
	if in.Z == 0 {
		in.Z = TrialMetricsDefaultZ
	}
	if in.Z < 0 || math.IsNaN(in.Z) || math.IsInf(in.Z, 0) {
		return TrialMetricsResult{}, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
	}
	grouped, err := normalizeTrialObservations(in.Trials)
	if err != nil {
		return TrialMetricsResult{}, err
	}
	if len(grouped) > TrialMetricsMaxItems {
		return TrialMetricsResult{}, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
	}

	itemIDs := make([]string, 0, len(grouped))
	for itemID := range grouped {
		itemIDs = append(itemIDs, itemID)
	}
	sort.Strings(itemIDs)

	result := TrialMetricsResult{
		Version:      TrialMetricsVersionV1,
		ExperimentID: in.ExperimentID,
		K:            in.K,
		ItemTotal:    len(itemIDs),
		Status:       TrialMetricsStatusAvailable,
		Items:        make([]TrialItemMetrics, 0, len(itemIDs)),
	}
	var totalCost int64
	hasCost := false
	costMissing := 0
	allItemsAvailable := true
	var passAtKSum, passPowKSum float64

	for _, itemID := range itemIDs {
		observations := grouped[itemID]
		passed, observed := 0, 0
		for i := range observations {
			observation := observations[i]
			switch observation.Outcome {
			case TrialOutcomePass:
				passed++
				observed++
			case TrialOutcomeFail:
				observed++
			}
			if observation.CostMicros == nil {
				costMissing++
				continue
			}
			if *observation.CostMicros < 0 {
				return TrialMetricsResult{}, fmt.Errorf("%s", ReasonTrialMetricsCostInvalid)
			}
			if *observation.CostMicros > math.MaxInt64-totalCost {
				return TrialMetricsResult{}, fmt.Errorf("%s", ReasonTrialMetricsArithmeticOverflow)
			}
			totalCost += *observation.CostMicros
			hasCost = true
		}

		item := TrialItemMetrics{ItemID: itemID, Observed: observed, Passed: passed, Status: TrialMetricsStatusAvailable}
		passAtK, okAtK := passAtKValue(observed, passed, in.K)
		passPowK, okPowK := passPowKValue(observed, passed, in.K)
		if !okAtK || !okPowK {
			item.Status = TrialMetricsStatusInsufficientEvidence
			allItemsAvailable = false
		} else {
			item.PassAtK = float64Ptr(passAtK)
			item.PassPowK = float64Ptr(passPowK)
			passAtKSum += passAtK
			passPowKSum += passPowK
		}
		result.Items = append(result.Items, item)
		result.PassedTrials += passed
		result.ObservedTrials += observed
	}
	result.MissingTrials = len(in.Trials) - result.ObservedTrials

	if result.ObservedTrials == 0 {
		return TrialMetricsResult{}, fmt.Errorf("%s", ReasonTrialMetricsEvidenceMissing)
	}

	passRate := float64(result.PassedTrials) / float64(result.ObservedTrials)
	result.PassRate = float64Ptr(passRate)
	interval, err := WilsonInterval(result.PassedTrials, result.ObservedTrials, in.Z)
	if err != nil {
		return TrialMetricsResult{}, err
	}
	result.PassRateCI = &interval

	if allItemsAvailable {
		result.PassAtK = float64Ptr(passAtKSum / float64(len(itemIDs)))
		result.PassPowK = float64Ptr(passPowKSum / float64(len(itemIDs)))
	} else {
		result.Status = TrialMetricsStatusInsufficientEvidence
	}

	result.Cost = TrialCostMetrics{
		Status:           TrialMetricsStatusAvailable,
		SuccessfulTrials: result.PassedTrials,
		MissingCosts:     costMissing,
	}
	if hasCost {
		cost := totalCost
		result.Cost.TotalMicros = &cost
	}
	if costMissing > 0 || result.PassedTrials == 0 || !hasCost {
		result.Cost.Status = TrialMetricsStatusInsufficientEvidence
	} else {
		result.Cost.CostPerSuccessMicros = float64Ptr(float64(totalCost) / float64(result.PassedTrials))
	}

	result.Digest, err = digestValue(result)
	return result, err
}

type trialKey struct {
	itemID string
	trial  int
}

func normalizeTrialObservations(trials []TrialObservation) (map[string][]TrialObservation, error) {
	seen := make(map[trialKey]struct{}, len(trials))
	grouped := make(map[string][]TrialObservation)
	for i := range trials {
		trial := trials[i]
		trial.ItemID = strings.TrimSpace(trial.ItemID)
		trial.Outcome = strings.ToLower(strings.TrimSpace(trial.Outcome))
		if trial.ItemID == "" || trial.Trial < 1 {
			return nil, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
		}
		if trial.Outcome != TrialOutcomePass && trial.Outcome != TrialOutcomeFail && trial.Outcome != TrialOutcomeMissing {
			return nil, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
		}
		key := trialKey{itemID: trial.ItemID, trial: trial.Trial}
		if _, ok := seen[key]; ok {
			return nil, fmt.Errorf("%s", ReasonTrialMetricsDuplicateTrial)
		}
		seen[key] = struct{}{}
		grouped[trial.ItemID] = append(grouped[trial.ItemID], trial)
	}
	for itemID := range grouped {
		observations := grouped[itemID]
		sort.Slice(observations, func(i, j int) bool { return observations[i].Trial < observations[j].Trial })
		grouped[itemID] = observations
	}
	return grouped, nil
}

// WilsonInterval returns the Wilson score interval for an observed binomial
// rate. A zero z selects the default 1.96.
func WilsonInterval(successes, total int, z float64) (ConfidenceInterval, error) {
	if total <= 0 || successes < 0 || successes > total {
		return ConfidenceInterval{}, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
	}
	if z == 0 {
		z = TrialMetricsDefaultZ
	}
	if z < 0 || math.IsNaN(z) || math.IsInf(z, 0) {
		return ConfidenceInterval{}, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
	}
	n := float64(total)
	rate := float64(successes) / n
	denominator := 1 + z*z/n
	center := (rate + z*z/(2*n)) / denominator
	half := z * math.Sqrt(rate*(1-rate)/n+z*z/(4*n*n)) / denominator
	return ConfidenceInterval{Lower: clampUnit(center - half), Upper: clampUnit(center + half), Z: z}, nil
}

func passAtKValue(observed, passed, k int) (float64, bool) {
	if observed < k || k < 1 {
		return 0, false
	}
	if observed-passed < k {
		return 1, true
	}
	return clampUnit(1 - math.Exp(logCombination(observed-passed, k)-logCombination(observed, k))), true
}

func passPowKValue(observed, passed, k int) (float64, bool) {
	if observed < k || k < 1 {
		return 0, false
	}
	if passed < k {
		return 0, true
	}
	return clampUnit(math.Exp(logCombination(passed, k) - logCombination(observed, k))), true
}

func logCombination(n, k int) float64 {
	return logGamma(float64(n)+1) - logGamma(float64(k)+1) - logGamma(float64(n-k)+1)
}

func logGamma(value float64) float64 {
	gamma, _ := math.Lgamma(value)
	return gamma
}

func clampUnit(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

func float64Ptr(value float64) *float64 { return &value }

// PairedTrialOutcome carries one baseline/candidate pair keyed by item and trial.
type PairedTrialOutcome struct {
	ItemID    string `json:"item_id"`
	Trial     int    `json:"trial"`
	Baseline  string `json:"baseline"`
	Candidate string `json:"candidate"`
}

type PairedTrialInput struct {
	Version               string               `json:"version"`
	BaselineExperimentID  string               `json:"baseline_experiment_id"`
	CandidateExperimentID string               `json:"candidate_experiment_id"`
	Alpha                 float64              `json:"alpha,omitempty"`
	Outcomes              []PairedTrialOutcome `json:"outcomes"`
}

type McNemarResult struct {
	Version               string   `json:"version"`
	BaselineExperimentID  string   `json:"baseline_experiment_id"`
	CandidateExperimentID string   `json:"candidate_experiment_id"`
	Pairs                 int      `json:"pairs"`
	ConcordantPass        int      `json:"concordant_pass"`
	ConcordantFail        int      `json:"concordant_fail"`
	BaselineOnly          int      `json:"baseline_only"`
	CandidateOnly         int      `json:"candidate_only"`
	Missing               int      `json:"missing"`
	ChiSquare             *float64 `json:"chi_square,omitempty"`
	PValue                *float64 `json:"p_value,omitempty"`
	Alpha                 float64  `json:"alpha"`
	Status                string   `json:"status"`
	Digest                string   `json:"digest"`
}

// ComparePairedTrials runs an exact McNemar comparison over paired trials. Any
// missing pair keeps the result at insufficient-evidence instead of being
// counted as agreement.
func ComparePairedTrials(in PairedTrialInput) (McNemarResult, error) {
	in.Version = strings.ToLower(strings.TrimSpace(in.Version))
	in.BaselineExperimentID = strings.TrimSpace(in.BaselineExperimentID)
	in.CandidateExperimentID = strings.TrimSpace(in.CandidateExperimentID)
	if in.Version == "" {
		in.Version = TrialMetricsVersionV1
	}
	if in.Version != TrialMetricsVersionV1 || in.BaselineExperimentID == "" || in.CandidateExperimentID == "" ||
		len(in.Outcomes) == 0 || len(in.Outcomes) > TrialMetricsMaxTrials {
		return McNemarResult{}, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
	}
	if in.Alpha == 0 {
		in.Alpha = 0.05
	}
	if in.Alpha <= 0 || in.Alpha >= 1 || math.IsNaN(in.Alpha) || math.IsInf(in.Alpha, 0) {
		return McNemarResult{}, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
	}

	result := McNemarResult{
		Version:               TrialMetricsVersionV1,
		BaselineExperimentID:  in.BaselineExperimentID,
		CandidateExperimentID: in.CandidateExperimentID,
		Pairs:                 len(in.Outcomes),
		Alpha:                 in.Alpha,
		Status:                PairedComparisonNoDifference,
	}
	seen := make(map[trialKey]struct{}, len(in.Outcomes))
	baselineOnly, candidateOnly := 0, 0
	for i := range in.Outcomes {
		outcome := in.Outcomes[i]
		outcome.ItemID = strings.TrimSpace(outcome.ItemID)
		outcome.Baseline = strings.ToLower(strings.TrimSpace(outcome.Baseline))
		outcome.Candidate = strings.ToLower(strings.TrimSpace(outcome.Candidate))
		if outcome.ItemID == "" || outcome.Trial < 1 || !pairedOutcomeValid(outcome.Baseline) || !pairedOutcomeValid(outcome.Candidate) {
			return McNemarResult{}, fmt.Errorf("%s", ReasonTrialMetricsSchemaDrift)
		}
		key := trialKey{itemID: outcome.ItemID, trial: outcome.Trial}
		if _, ok := seen[key]; ok {
			return McNemarResult{}, fmt.Errorf("%s", ReasonTrialMetricsDuplicateTrial)
		}
		seen[key] = struct{}{}

		if outcome.Baseline == TrialOutcomeMissing || outcome.Candidate == TrialOutcomeMissing {
			result.Missing++
			continue
		}
		baselinePass := outcome.Baseline == TrialOutcomePass
		candidatePass := outcome.Candidate == TrialOutcomePass
		switch {
		case baselinePass && candidatePass:
			result.ConcordantPass++
		case !baselinePass && !candidatePass:
			result.ConcordantFail++
		case baselinePass:
			baselineOnly++
		default:
			candidateOnly++
		}
	}
	result.BaselineOnly = baselineOnly
	result.CandidateOnly = candidateOnly

	if result.Pairs-result.Missing == 0 {
		return McNemarResult{}, fmt.Errorf("%s", ReasonTrialMetricsEvidenceMissing)
	}
	if result.Missing > 0 {
		result.Status = PairedComparisonInsufficientEvidence
		digest, err := digestValue(result)
		if err != nil {
			return McNemarResult{}, err
		}
		result.Digest = digest
		return result, nil
	}

	chiSquare := mcnemarChiSquare(baselineOnly, candidateOnly)
	pValue := mcnemarExactPValue(baselineOnly, candidateOnly)
	result.ChiSquare = float64Ptr(chiSquare)
	result.PValue = float64Ptr(pValue)
	switch {
	case pValue < in.Alpha && candidateOnly > baselineOnly:
		result.Status = PairedComparisonCandidateBetter
	case pValue < in.Alpha && baselineOnly > candidateOnly:
		result.Status = PairedComparisonBaselineBetter
	default:
		result.Status = PairedComparisonNoDifference
	}
	digest, err := digestValue(result)
	if err != nil {
		return McNemarResult{}, err
	}
	result.Digest = digest
	return result, nil
}

func pairedOutcomeValid(outcome string) bool {
	return outcome == TrialOutcomePass || outcome == TrialOutcomeFail || outcome == TrialOutcomeMissing
}

func mcnemarChiSquare(baselineOnly, candidateOnly int) float64 {
	discordant := baselineOnly + candidateOnly
	if discordant == 0 {
		return 0
	}
	difference := baselineOnly - candidateOnly
	if difference < 0 {
		difference = -difference
	}
	if difference <= 1 {
		return 0
	}
	return float64((difference-1)*(difference-1)) / float64(discordant)
}

func mcnemarExactPValue(baselineOnly, candidateOnly int) float64 {
	discordant := baselineOnly + candidateOnly
	if discordant == 0 {
		return 1
	}
	tail := baselineOnly
	if candidateOnly < tail {
		tail = candidateOnly
	}
	logHalf := -float64(discordant) * math.Ln2
	sum := 0.0
	for i := 0; i <= tail; i++ {
		sum += math.Exp(logCombination(discordant, i) + logHalf)
	}
	return clampUnit(2 * sum)
}
