package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/FelixSeptem/baymax/core/types"
	modelcatalog "github.com/FelixSeptem/baymax/model/catalog"
	"github.com/spf13/viper"
)

const (
	DefaultEnvPrefix = "BAYMAX"
)

const (
	ProfileDev            = "dev"
	ProfileDefault        = "default"
	ProfileHighThroughput = "high-throughput"
	ProfileHighReliab     = "high-reliability"
)

const (
	SecurityScanModeStrict      = "strict"
	SecurityScanModeWarn        = "warn"
	SecurityRedactionKeyword    = "keyword"
	SecurityGovulncheckToolName = "govulncheck"
)

const (
	ContextStage2ProviderFile          = "file"
	ContextStage2ProviderHTTP          = "http"
	ContextStage2ProviderRAG           = "rag"
	ContextStage2ProviderDB            = "db"
	ContextStage2ProviderElasticsearch = "elasticsearch"
	ContextStage2ProviderMemory        = "memory"
)

const (
	ContextCA2AgenticFailurePolicyBestEffortRules = "best_effort_rules"
)

const (
	ContextStage2ExternalProfileHTTPGeneric       = "http_generic"
	ContextStage2ExternalProfileRAGFlowLike       = "ragflow_like"
	ContextStage2ExternalProfileGraphRAGLike      = "graphrag_like"
	ContextStage2ExternalProfileElasticsearchLike = "elasticsearch_like"
	ContextStage2ExternalProfileExplicitOnly      = "explicit_only"
)

const (
	ActionGatePolicyAllow          = "allow"
	ActionGatePolicyRequireConfirm = "require_confirm"
	ActionGatePolicyDeny           = "deny"
)

const (
	ClarificationTimeoutPolicyCancelByUser = "cancel_by_user"
)

const (
	DropPriorityLow    = "low"
	DropPriorityNormal = "normal"
	DropPriorityHigh   = "high"
)

const (
	SkillTriggerScoringStrategyLexicalWeightedKeywords = "lexical_weighted_keywords"
	SkillTriggerScoringStrategyLexicalPlusEmbedding    = "lexical_plus_embedding"
	SkillTriggerScoringTieBreakHighestPriority         = "highest_priority"
	SkillTriggerScoringTieBreakFirstRegistered         = "first_registered"
	SkillTriggerScoringSimilarityCosine                = "cosine"
	SkillTriggerScoringTokenizerMixedCJKEN             = "mixed_cjk_en"
	SkillTriggerScoringBudgetModeFixed                 = "fixed"
	SkillTriggerScoringBudgetModeAdaptive              = "adaptive"
)

const (
	TeamsStrategySerial              = "serial"
	TeamsStrategyParallel            = "parallel"
	TeamsStrategyVote                = "vote"
	TeamsVoteTieBreakHighestPriority = "highest_priority"
	TeamsVoteTieBreakFirstTaskID     = "first_task_id"
)

const (
	WorkflowValidationModeStrict = "strict"
	WorkflowValidationModeWarn   = "warn"
	WorkflowCheckpointMemory     = "memory"
	WorkflowCheckpointFile       = "file"
)

const (
	A2ADeliveryModeCallback         = "callback"
	A2ADeliveryModeSSE              = "sse"
	A2ACardVersionPolicyStrictMajor = "strict_major"
	A2AAsyncReportingSinkCallback   = "callback"
	A2AAsyncReportingSinkChannel    = "channel"
)

const (
	SchedulerBackendMemory             = "memory"
	SchedulerBackendFile               = "file"
	SchedulerQoSModeFIFO               = "fifo"
	SchedulerQoSModePrio               = "priority"
	AsyncLateReportPolicyDropAndRecord = "drop_and_record"
	AsyncTimeoutTerminalFailed         = "failed"
	AsyncTimeoutTerminalDeadLetter     = "dead_letter"
	AsyncReconcileNotFoundKeepTimeout  = "keep_until_timeout"
	MailboxBackendMemory               = "memory"
	MailboxBackendFile                 = "file"
	MailboxBackendRedis                = "redis"
	MailboxWorkerHandlerErrorRequeue   = "requeue"
	MailboxWorkerHandlerErrorNack      = "nack"
	MailboxWorkerPanicPolicyFollow     = "follow_handler_error_policy"
)

const (
	RecoveryBackendMemory                         = "memory"
	RecoveryBackendFile                           = "file"
	RecoveryConflictPolicyFailFast                = "fail_fast"
	RecoveryResumeBoundaryNextAttemptOnly         = "next_attempt_only"
	RecoveryInflightPolicyNoRewind                = "no_rewind"
	RecoveryTimeoutReentryPolicySingleReentryFail = "single_reentry_then_fail"
)

const (
	OperationProfileLegacy      = "legacy"
	OperationProfileInteractive = "interactive"
	OperationProfileBackground  = "background"
	OperationProfileBatch       = "batch"
)

const (
	ReadinessAdmissionModeFailFast                 = "fail_fast"
	ReadinessAdmissionBlockOnBlockedOnly           = "blocked_only"
	ReadinessAdmissionDegradedPolicyAllowAndRecord = "allow_and_record"
	ReadinessAdmissionDegradedPolicyFailFast       = "fail_fast"
)

const (
	RuntimeAdmissionDegradeConflictPolicyFirstAction = "first_action"
	RuntimeAdmissionDegradeConflictPolicyFailFast    = "fail_fast"
	RuntimeAdmissionDegradeActionReduceToolCallLimit = "reduce_tool_call_limit"
	RuntimeAdmissionDegradeActionTrimMemoryContext   = "trim_memory_context"
	RuntimeAdmissionDegradeActionSandboxThrottle     = "sandbox_throttle"
)

const (
	RuntimeArbitrationVersionUnsupportedPolicyFailFast = "fail_fast"
	RuntimeArbitrationVersionMismatchPolicyFailFast    = "fail_fast"
)

const (
	ComposerCollabAggregationAllSettled   = "all_settled"
	ComposerCollabAggregationFirstSuccess = "first_success"
	ComposerCollabFailurePolicyFailFast   = "fail_fast"
	ComposerCollabFailurePolicyBestEffort = "best_effort"
	ComposerCollabRetryOnTransportOnly    = "transport_only"
)

const (
	CA3RerankerGovernanceModeEnforce = "enforce"
	CA3RerankerGovernanceModeDryRun  = "dry_run"
)

const (
	SecurityGovernanceModeEnforce        = "enforce"
	SecurityToolPolicyAllow              = "allow"
	SecurityToolPolicyDeny               = "deny"
	SecurityToolRateLimitScopeProcess    = "process"
	SecurityModelIOFilterStageInput      = "input"
	SecurityModelIOFilterStageOutput     = "output"
	SecurityModelIOFilterBlockActionDeny = "deny"
	SecurityEventAlertPolicyDenyOnly     = "deny_only"
	SecurityEventAlertSinkCallback       = "callback"
	SecurityEventDeliveryModeSync        = "sync"
	SecurityEventDeliveryModeAsync       = "async"
	SecurityEventDeliveryOverflowDropOld = "drop_old"
	SecurityEventCircuitStateClosed      = "closed"
	SecurityEventCircuitStateOpen        = "open"
	SecurityEventCircuitStateHalfOpen    = "half_open"
	SecurityEventSeverityLow             = "low"
	SecurityEventSeverityMedium          = "medium"
	SecurityEventSeverityHigh            = "high"
)

const (
	SecuritySandboxModeObserve = "observe"
	SecuritySandboxModeEnforce = "enforce"

	SecuritySandboxActionHost    = "host"
	SecuritySandboxActionSandbox = "sandbox"
	SecuritySandboxActionDeny    = "deny"

	SecuritySandboxFallbackAllowAndRecord = "allow_and_record"
	SecuritySandboxFallbackDeny           = "deny"

	SecuritySandboxSessionModePerCall    = "per_call"
	SecuritySandboxSessionModePerSession = "per_session"

	SecuritySandboxBackendLinuxNSJail = "linux_nsjail"
	SecuritySandboxBackendLinuxBwrap  = "linux_bwrap"
	SecuritySandboxBackendOCIRuntime  = "oci_runtime"
	SecuritySandboxBackendWindowsJob  = "windows_job"

	// External sandbox runtimes are opt-in adapters that map onto one of the
	// four canonical backends above. An empty selector means "disabled": the
	// canonical backend is used as-is, which keeps the default posture
	// (observe mode + DefaultAction=host) unchanged.
	SecuritySandboxExternalBackendDisabled                = ""
	SecuritySandboxExternalBackendE2B                     = "e2b"
	SecuritySandboxExternalBackendOpenSandbox             = "open-sandbox"
	SecuritySandboxExternalBackendAnthropicSandboxRuntime = "anthropic-sandbox-runtime"
	SecuritySandboxExternalBackendLocal                   = "local"

	SecuritySandboxCapabilityNetworkOff          = "network_off"
	SecuritySandboxCapabilityNetworkEgressAllow  = "network_egress_allowlist"
	SecuritySandboxCapabilityReadonlyRoot        = "readonly_root"
	SecuritySandboxCapabilityMountRWAllow        = "mount_rw_allowlist"
	SecuritySandboxCapabilityCPULimit            = "cpu_limit"
	SecuritySandboxCapabilityMemoryLimit         = "memory_limit"
	SecuritySandboxCapabilityPIDLimit            = "pid_limit"
	SecuritySandboxCapabilitySessionPerCall      = "session_per_call"
	SecuritySandboxCapabilitySessionPerSession   = "session_per_session"
	SecuritySandboxCapabilityStdoutStderrCapture = "stdout_stderr_capture"
	SecuritySandboxCapabilityOOMSignal           = "oom_signal"
	SecuritySandboxSelectorLocalShell            = "local+shell"
	SecuritySandboxSelectorLocalProcessExec      = "local+process_exec"
	SecuritySandboxSelectorLocalFSWrite          = "local+fs_write"
	SecuritySandboxSelectorMCPStdioCommand       = "mcp+stdio_command"
	SecuritySandboxDefaultProfile                = "default"

	SecuritySandboxRolloutPhaseObserve  = "observe"
	SecuritySandboxRolloutPhaseCanary   = "canary"
	SecuritySandboxRolloutPhaseBaseline = "baseline"
	SecuritySandboxRolloutPhaseFull     = "full"
	SecuritySandboxRolloutPhaseFrozen   = "frozen"

	SecuritySandboxCapacityDegradedPolicyAllowAndRecord = "allow_and_record"
	SecuritySandboxCapacityDegradedPolicyFailFast       = "fail_fast"
)

const (
	SecuritySandboxEgressActionDeny           = "deny"
	SecuritySandboxEgressActionAllow          = "allow"
	SecuritySandboxEgressActionAllowAndRecord = "allow_and_record"

	SecuritySandboxEgressOnViolationDeny           = "deny"
	SecuritySandboxEgressOnViolationAllowAndRecord = "allow_and_record"
)

const (
	AdapterAllowlistEnforcementModeObserve = "observe"
	AdapterAllowlistEnforcementModeEnforce = "enforce"

	AdapterAllowlistUnknownSignatureDeny           = "deny"
	AdapterAllowlistUnknownSignatureAllowAndRecord = "allow_and_record"

	AdapterAllowlistSignatureStatusValid   = "valid"
	AdapterAllowlistSignatureStatusInvalid = "invalid"
	AdapterAllowlistSignatureStatusUnknown = "unknown"
)

const (
	DiagnosticsCardinalityOverflowTruncateAndRecord = "truncate_and_record"
	DiagnosticsCardinalityOverflowFailFast          = "fail_fast"
)

type Config struct {
	MCP              MCPConfig              `json:"mcp"`
	Concurrency      ConcurrencyConfig      `json:"concurrency"`
	Diagnostics      DiagnosticsConfig      `json:"diagnostics"`
	Runtime          RuntimeDomainConfig    `json:"runtime"`
	Adapter          AdapterConfig          `json:"adapter"`
	Reload           ReloadConfig           `json:"reload"`
	ProviderFallback ProviderFallbackConfig `json:"provider_fallback"`
	Composer         ComposerConfig         `json:"composer"`
	Teams            TeamsConfig            `json:"teams"`
	Workflow         WorkflowConfig         `json:"workflow"`
	A2A              A2AConfig              `json:"a2a"`
	Mailbox          MailboxConfig          `json:"mailbox"`
	Scheduler        SchedulerConfig        `json:"scheduler"`
	Recovery         RecoveryConfig         `json:"recovery"`
	Subagent         SubagentConfig         `json:"subagent"`
	Skill            SkillConfig            `json:"skill"`
	ActionGate       ActionGateConfig       `json:"action_gate"`
	Clarification    ClarificationConfig    `json:"clarification"`
	ContextAssembler ContextAssemblerConfig `json:"context_assembler"`
	Security         SecurityConfig         `json:"security"`
}

type RuntimeDomainConfig struct {
	React             RuntimeReactConfig             `json:"react"`
	Realtime          RuntimeRealtimeConfig          `json:"realtime"`
	Context           RuntimeContextConfig           `json:"context"`
	Readiness         RuntimeReadinessConfig         `json:"readiness"`
	ProviderCatalog   RuntimeProviderCatalogConfig   `json:"provider_catalog"`
	Admission         RuntimeAdmissionConfig         `json:"admission"`
	State             RuntimeStateConfig             `json:"state"`
	Session           RuntimeSessionConfig           `json:"session"`
	Hooks             RuntimeHooksConfig             `json:"hooks"`
	ToolMiddleware    RuntimeToolMiddlewareConfig    `json:"tool_middleware"`
	Skill             RuntimeSkillConfig             `json:"skill"`
	Arbitration       RuntimeArbitrationConfig       `json:"arbitration"`
	Policy            RuntimePolicyConfig            `json:"policy"`
	OperationProfiles RuntimeOperationProfilesConfig `json:"operation_profiles"`
	Observability     RuntimeObservabilityConfig     `json:"observability"`
	Eval              RuntimeEvalConfig              `json:"eval"`
	Diagnostics       RuntimeDiagnosticsConfig       `json:"diagnostics"`
	Memory            RuntimeMemoryConfig            `json:"memory"`
	Coordination      RuntimeCoordinationConfig      `json:"coordination"`
}

// RuntimeProviderCatalogConfig controls the optional host-injected model catalog.
type RuntimeProviderCatalogConfig struct {
	Enabled     bool                      `json:"enabled"`
	Version     string                    `json:"version"`
	Descriptors []modelcatalog.Descriptor `json:"descriptors,omitempty"`
	Strict      bool                      `json:"strict"`
}

type AdapterConfig struct {
	Health    AdapterHealthConfig    `json:"health"`
	Allowlist AdapterAllowlistConfig `json:"allowlist"`
}

type AdapterHealthConfig struct {
	Enabled      bool                       `json:"enabled"`
	Strict       bool                       `json:"strict"`
	ProbeTimeout time.Duration              `json:"probe_timeout"`
	CacheTTL     time.Duration              `json:"cache_ttl"`
	Backoff      AdapterHealthBackoffConfig `json:"backoff"`
	Circuit      AdapterHealthCircuitConfig `json:"circuit"`
}

type AdapterHealthBackoffConfig struct {
	Enabled     bool          `json:"enabled"`
	Initial     time.Duration `json:"initial"`
	Max         time.Duration `json:"max"`
	Multiplier  float64       `json:"multiplier"`
	JitterRatio float64       `json:"jitter_ratio"`
}

type AdapterHealthCircuitConfig struct {
	Enabled                  bool          `json:"enabled"`
	FailureThreshold         int           `json:"failure_threshold"`
	OpenDuration             time.Duration `json:"open_duration"`
	HalfOpenMaxProbe         int           `json:"half_open_max_probe"`
	HalfOpenSuccessThreshold int           `json:"half_open_success_threshold"`
}

type AdapterAllowlistConfig struct {
	Enabled            bool                    `json:"enabled"`
	EnforcementMode    string                  `json:"enforcement_mode"`
	Entries            []AdapterAllowlistEntry `json:"entries"`
	OnUnknownSignature string                  `json:"on_unknown_signature"`
}

type AdapterAllowlistEntry struct {
	AdapterID       string `json:"adapter_id"`
	Publisher       string `json:"publisher"`
	Version         string `json:"version"`
	SignatureStatus string `json:"signature_status"`
}

type RuntimeReadinessConfig struct {
	Enabled            bool                            `json:"enabled"`
	Strict             bool                            `json:"strict"`
	RemoteProbeEnabled bool                            `json:"remote_probe_enabled"`
	Admission          RuntimeReadinessAdmissionConfig `json:"admission"`
}

type RuntimeReadinessAdmissionConfig struct {
	Enabled        bool   `json:"enabled"`
	Mode           string `json:"mode"`
	BlockOn        string `json:"block_on"`
	DegradedPolicy string `json:"degraded_policy"`
}

type RuntimeAdmissionConfig struct {
	Budget        RuntimeAdmissionBudgetConfig        `json:"budget"`
	DegradePolicy RuntimeAdmissionDegradePolicyConfig `json:"degrade_policy"`
}

type RuntimeAdmissionBudgetConfig struct {
	Cost    RuntimeAdmissionBudgetCostConfig    `json:"cost"`
	Latency RuntimeAdmissionBudgetLatencyConfig `json:"latency"`
}

type RuntimeAdmissionBudgetCostConfig struct {
	DegradeThreshold float64 `json:"degrade_threshold"`
	HardThreshold    float64 `json:"hard_threshold"`
}

type RuntimeAdmissionBudgetLatencyConfig struct {
	DegradeThreshold time.Duration `json:"degrade_threshold"`
	HardThreshold    time.Duration `json:"hard_threshold"`
}

type RuntimeAdmissionDegradePolicyConfig struct {
	Enabled        bool     `json:"enabled"`
	ActionOrder    []string `json:"action_order"`
	ConflictPolicy string   `json:"conflict_policy"`
}

type RuntimeOperationProfilesConfig struct {
	DefaultProfile string                       `json:"default_profile"`
	Legacy         RuntimeOperationProfileEntry `json:"legacy"`
	Interactive    RuntimeOperationProfileEntry `json:"interactive"`
	Background     RuntimeOperationProfileEntry `json:"background"`
	Batch          RuntimeOperationProfileEntry `json:"batch"`
}

type RuntimeOperationProfileEntry struct {
	Timeout time.Duration `json:"timeout"`
}

type ComposerConfig struct {
	Collab ComposerCollabConfig `json:"collab"`
}

type ComposerCollabConfig struct {
	Enabled            bool                      `json:"enabled"`
	DefaultAggregation string                    `json:"default_aggregation"`
	FailurePolicy      string                    `json:"failure_policy"`
	Retry              ComposerCollabRetryConfig `json:"retry"`
}

type ComposerCollabRetryConfig struct {
	Enabled        bool          `json:"enabled"`
	MaxAttempts    int           `json:"max_attempts"`
	BackoffInitial time.Duration `json:"backoff_initial"`
	BackoffMax     time.Duration `json:"backoff_max"`
	Multiplier     float64       `json:"multiplier"`
	JitterRatio    float64       `json:"jitter_ratio"`
	RetryOn        string        `json:"retry_on"`
}

type MCPConfig struct {
	ActiveProfile string                            `json:"active_profile"`
	Profiles      map[string]types.MCPRuntimePolicy `json:"profiles"`
}

type ConcurrencyConfig struct {
	LocalMaxWorkers          int                    `json:"local_max_workers"`
	LocalQueueSize           int                    `json:"local_queue_size"`
	Backpressure             types.BackpressureMode `json:"backpressure"`
	CancelPropagationTimeout time.Duration          `json:"cancel_propagation_timeout"`
	DropLowPriority          DropLowPriorityConfig  `json:"drop_low_priority"`
}

type DropLowPriorityConfig struct {
	PriorityByTool      map[string]string `json:"priority_by_tool"`
	PriorityByKeyword   map[string]string `json:"priority_by_keyword"`
	DroppablePriorities []string          `json:"droppable_priorities"`
}

type DiagnosticsConfig struct {
	MaxCallRecords             int                                         `json:"max_call_records"`
	MaxRunRecords              int                                         `json:"max_run_records"`
	MaxReloadErrors            int                                         `json:"max_reload_errors"`
	MaxSkillRecords            int                                         `json:"max_skill_records"`
	Cardinality                DiagnosticsCardinalityConfig                `json:"cardinality"`
	TimelineTrend              DiagnosticsTimelineTrendConfig              `json:"timeline_trend"`
	ContextStage2ExternalTrend DiagnosticsContextStage2ExternalTrendConfig `json:"context_stage2_external_trend"`
}

type DiagnosticsCardinalityConfig struct {
	Enabled        bool   `json:"enabled"`
	MaxMapEntries  int    `json:"max_map_entries"`
	MaxListEntries int    `json:"max_list_entries"`
	MaxStringBytes int    `json:"max_string_bytes"`
	OverflowPolicy string `json:"overflow_policy"`
}

type DiagnosticsTimelineTrendConfig struct {
	Enabled    bool          `json:"enabled"`
	LastNRuns  int           `json:"last_n_runs"`
	TimeWindow time.Duration `json:"time_window"`
}

type DiagnosticsContextStage2ExternalTrendConfig struct {
	Enabled    bool                                            `json:"enabled"`
	Window     time.Duration                                   `json:"window"`
	Thresholds DiagnosticsContextStage2ExternalTrendThresholds `json:"thresholds"`
}

type DiagnosticsContextStage2ExternalTrendThresholds struct {
	P95LatencyMs int64   `json:"p95_latency_ms"`
	ErrorRate    float64 `json:"error_rate"`
	HitRate      float64 `json:"hit_rate"`
}

type ReloadConfig struct {
	Enabled  bool          `json:"enabled"`
	Debounce time.Duration `json:"debounce"`
}

type ProviderFallbackConfig struct {
	Enabled           bool          `json:"enabled"`
	Providers         []string      `json:"providers"`
	DiscoveryTimeout  time.Duration `json:"discovery_timeout"`
	DiscoveryCacheTTL time.Duration `json:"discovery_cache_ttl"`
}

type TeamsConfig struct {
	Enabled         bool                `json:"enabled"`
	DefaultStrategy string              `json:"default_strategy"`
	TaskTimeout     time.Duration       `json:"task_timeout"`
	Parallel        TeamsParallelConfig `json:"parallel"`
	Vote            TeamsVoteConfig     `json:"vote"`
	Remote          TeamsRemoteConfig   `json:"remote"`
}

type TeamsParallelConfig struct {
	MaxWorkers int `json:"max_workers"`
}

type TeamsVoteConfig struct {
	TieBreak string `json:"tie_break"`
}

type TeamsRemoteConfig struct {
	Enabled       bool `json:"enabled"`
	RequirePeerID bool `json:"require_peer_id"`
}

type WorkflowConfig struct {
	Enabled               bool                             `json:"enabled"`
	PlannerValidationMode string                           `json:"planner_validation_mode"`
	DefaultStepTimeout    time.Duration                    `json:"default_step_timeout"`
	CheckpointBackend     string                           `json:"checkpoint_backend"`
	CheckpointPath        string                           `json:"checkpoint_path"`
	GraphComposability    WorkflowGraphComposabilityConfig `json:"graph_composability"`
	Remote                WorkflowRemoteConfig             `json:"remote"`
}

type WorkflowGraphComposabilityConfig struct {
	Enabled bool `json:"enabled"`
}

type WorkflowRemoteConfig struct {
	Enabled                 bool `json:"enabled"`
	RequirePeerID           bool `json:"require_peer_id"`
	DefaultRetryMaxAttempts int  `json:"default_retry_max_attempts"`
}

type A2AConfig struct {
	Enabled             bool                         `json:"enabled"`
	ClientTimeout       time.Duration                `json:"client_timeout"`
	Delivery            A2ADeliveryConfig            `json:"delivery"`
	Card                A2ACardConfig                `json:"card"`
	CapabilityDiscovery A2ACapabilityDiscoveryConfig `json:"capability_discovery"`
	AsyncReporting      A2AAsyncReportingConfig      `json:"async_reporting"`
}

type A2ADeliveryConfig struct {
	Mode          string                     `json:"mode"`
	FallbackMode  string                     `json:"fallback_mode"`
	CallbackRetry A2ADeliveryRetryConfig     `json:"callback_retry"`
	SSEReconnect  A2ADeliveryReconnectConfig `json:"sse_reconnect"`
}

type A2ADeliveryRetryConfig struct {
	MaxAttempts int           `json:"max_attempts"`
	Backoff     time.Duration `json:"backoff"`
}

type A2ADeliveryReconnectConfig struct {
	MaxAttempts int           `json:"max_attempts"`
	Backoff     time.Duration `json:"backoff"`
}

type A2ACardConfig struct {
	VersionPolicy A2ACardVersionPolicyConfig `json:"version_policy"`
}

type A2ACardVersionPolicyConfig struct {
	Mode              string `json:"mode"`
	MinSupportedMinor int    `json:"min_supported_minor"`
}

type A2ACapabilityDiscoveryConfig struct {
	Enabled       bool `json:"enabled"`
	RequireAll    bool `json:"require_all"`
	MaxCandidates int  `json:"max_candidates"`
}

type A2AAsyncReportingConfig struct {
	Enabled bool                         `json:"enabled"`
	Sink    string                       `json:"sink"`
	Retry   A2AAsyncReportingRetryConfig `json:"retry"`
}

type A2AAsyncReportingRetryConfig struct {
	MaxAttempts    int           `json:"max_attempts"`
	BackoffInitial time.Duration `json:"backoff_initial"`
	BackoffMax     time.Duration `json:"backoff_max"`
}

type MailboxConfig struct {
	Enabled     bool                `json:"enabled"`
	Backend     string              `json:"backend"`
	Path        string              `json:"path"`
	Persistence PersistenceConfig   `json:"persistence"`
	Retry       MailboxRetryConfig  `json:"retry"`
	TTL         time.Duration       `json:"ttl"`
	DLQ         MailboxDLQConfig    `json:"dlq"`
	Query       MailboxQueryConfig  `json:"query"`
	Worker      MailboxWorkerConfig `json:"worker"`
}

type PersistenceConfig struct {
	Debounce  time.Duration `json:"debounce"`
	BatchSize int           `json:"batch_size"`
}

type MailboxRetryConfig struct {
	MaxAttempts    int           `json:"max_attempts"`
	BackoffInitial time.Duration `json:"backoff_initial"`
	BackoffMax     time.Duration `json:"backoff_max"`
	JitterRatio    float64       `json:"jitter_ratio"`
}

type MailboxDLQConfig struct {
	Enabled bool `json:"enabled"`
}

type MailboxQueryConfig struct {
	PageSizeDefault int `json:"page_size_default"`
	PageSizeMax     int `json:"page_size_max"`
}

type MailboxWorkerConfig struct {
	Enabled            bool          `json:"enabled"`
	PollInterval       time.Duration `json:"poll_interval"`
	HandlerErrorPolicy string        `json:"handler_error_policy"`
	InflightTimeout    time.Duration `json:"inflight_timeout"`
	HeartbeatInterval  time.Duration `json:"heartbeat_interval"`
	ReclaimOnConsume   bool          `json:"reclaim_on_consume"`
	PanicPolicy        string        `json:"panic_policy"`
}

type SchedulerConfig struct {
	Enabled           bool                      `json:"enabled"`
	Backend           string                    `json:"backend"`
	Path              string                    `json:"path"`
	Persistence       PersistenceConfig         `json:"persistence"`
	LeaseTimeout      time.Duration             `json:"lease_timeout"`
	HeartbeatInterval time.Duration             `json:"heartbeat_interval"`
	QueueLimit        int                       `json:"queue_limit"`
	RetryMaxAttempts  int                       `json:"retry_max_attempts"`
	QoS               SchedulerQoSConfig        `json:"qos"`
	TaskBoard         SchedulerTaskBoardConfig  `json:"task_board"`
	AsyncAwait        SchedulerAsyncAwaitConfig `json:"async_await"`
	DLQ               SchedulerDLQConfig        `json:"dlq"`
	Retry             SchedulerRetryConfig      `json:"retry"`
}

type SchedulerTaskBoardConfig struct {
	Control SchedulerTaskBoardControlConfig `json:"control"`
}

type SchedulerTaskBoardControlConfig struct {
	Enabled               bool `json:"enabled"`
	MaxManualRetryPerTask int  `json:"max_manual_retry_per_task"`
}

type SchedulerQoSConfig struct {
	Mode     string                  `json:"mode"`
	Fairness SchedulerFairnessConfig `json:"fairness"`
}

type SchedulerFairnessConfig struct {
	MaxConsecutiveClaimsPerPriority int `json:"max_consecutive_claims_per_priority"`
}

type SchedulerDLQConfig struct {
	Enabled bool `json:"enabled"`
}

type SchedulerAsyncAwaitConfig struct {
	ReportTimeout    time.Duration                      `json:"report_timeout"`
	LateReportPolicy string                             `json:"late_report_policy"`
	TimeoutTerminal  string                             `json:"timeout_terminal"`
	Reconcile        SchedulerAsyncAwaitReconcileConfig `json:"reconcile"`
}

type SchedulerAsyncAwaitReconcileConfig struct {
	Enabled        bool          `json:"enabled"`
	Interval       time.Duration `json:"interval"`
	BatchSize      int           `json:"batch_size"`
	JitterRatio    float64       `json:"jitter_ratio"`
	NotFoundPolicy string        `json:"not_found_policy"`
}

type SchedulerRetryConfig struct {
	Backoff SchedulerRetryBackoffConfig `json:"backoff"`
}

type SchedulerRetryBackoffConfig struct {
	Enabled     bool          `json:"enabled"`
	Initial     time.Duration `json:"initial"`
	Max         time.Duration `json:"max"`
	Multiplier  float64       `json:"multiplier"`
	JitterRatio float64       `json:"jitter_ratio"`
}

type RecoveryConfig struct {
	Enabled                  bool              `json:"enabled"`
	Backend                  string            `json:"backend"`
	Path                     string            `json:"path"`
	Persistence              PersistenceConfig `json:"persistence"`
	ConflictPolicy           string            `json:"conflict_policy"`
	ResumeBoundary           string            `json:"resume_boundary"`
	InflightPolicy           string            `json:"inflight_policy"`
	TimeoutReentryPolicy     string            `json:"timeout_reentry_policy"`
	TimeoutReentryMaxPerTask int               `json:"timeout_reentry_max_per_task"`
}

type SubagentConfig struct {
	MaxDepth           int           `json:"max_depth"`
	MaxActiveChildren  int           `json:"max_active_children"`
	ChildTimeoutBudget time.Duration `json:"child_timeout_budget"`
}

type SkillConfig struct {
	TriggerScoring SkillTriggerScoringConfig `json:"trigger_scoring"`
}

type SkillTriggerScoringConfig struct {
	Strategy              string                             `json:"strategy"`
	ConfidenceThreshold   float64                            `json:"confidence_threshold"`
	TieBreak              string                             `json:"tie_break"`
	SuppressLowConfidence bool                               `json:"suppress_low_confidence"`
	KeywordWeights        map[string]float64                 `json:"keyword_weights"`
	Lexical               SkillTriggerScoringLexicalConfig   `json:"lexical"`
	MaxSemanticCandidates int                                `json:"max_semantic_candidates"`
	Budget                SkillTriggerScoringBudgetConfig    `json:"budget"`
	Embedding             SkillTriggerScoringEmbeddingConfig `json:"embedding"`
}

type SkillTriggerScoringLexicalConfig struct {
	TokenizerMode string `json:"tokenizer_mode"`
}

type SkillTriggerScoringBudgetConfig struct {
	Mode     string                                  `json:"mode"`
	Adaptive SkillTriggerScoringAdaptiveBudgetConfig `json:"adaptive"`
}

type SkillTriggerScoringAdaptiveBudgetConfig struct {
	MinK           int     `json:"min_k"`
	MaxK           int     `json:"max_k"`
	MinScoreMargin float64 `json:"min_score_margin"`
}

type SkillTriggerScoringEmbeddingConfig struct {
	Enabled          bool          `json:"enabled"`
	Provider         string        `json:"provider"`
	Model            string        `json:"model"`
	Timeout          time.Duration `json:"timeout"`
	SimilarityMetric string        `json:"similarity_metric"`
	LexicalWeight    float64       `json:"lexical_weight"`
	EmbeddingWeight  float64       `json:"embedding_weight"`
}

type ActionGateConfig struct {
	Enabled        bool                            `json:"enabled"`
	Policy         string                          `json:"policy"`
	Timeout        time.Duration                   `json:"timeout"`
	ToolNames      []string                        `json:"tool_names"`
	Keywords       []string                        `json:"keywords"`
	DecisionByTool map[string]string               `json:"decision_by_tool"`
	DecisionByWord map[string]string               `json:"decision_by_keyword"`
	ParameterRules []types.ActionGateParameterRule `json:"parameter_rules"`
}

type ClarificationConfig struct {
	Enabled       bool          `json:"enabled"`
	Timeout       time.Duration `json:"timeout"`
	TimeoutPolicy string        `json:"timeout_policy"`
}

type ContextAssemblerConfig struct {
	Enabled       bool                                `json:"enabled"`
	JournalPath   string                              `json:"journal_path"`
	PrefixVersion string                              `json:"prefix_version"`
	Storage       ContextAssemblerStorageConfig       `json:"storage"`
	Cache         ContextAssemblerCacheConfig         `json:"cache"`
	Guard         ContextAssemblerGuardConfig         `json:"guard"`
	PreCompaction ContextAssemblerPreCompactionConfig `json:"pre_compaction"`
	CA2           ContextAssemblerCA2Config           `json:"ca2"`
	CA3           ContextAssemblerCA3Config           `json:"ca3"`
}

type ContextAssemblerStorageConfig struct {
	Backend string                       `json:"backend"`
	File    ContextAssemblerFileIOConfig `json:"file"`
}

type ContextAssemblerGuardConfig struct {
	FailFast bool `json:"fail_fast"`
}

type ContextAssemblerCacheConfig struct {
	RunFinishedCleanup bool          `json:"run_finished_cleanup"`
	PrefixCacheTTL     time.Duration `json:"prefix_cache_ttl"`
	PrefixCacheMaxSize int           `json:"prefix_cache_max_size"`
	CA3StateTTL        time.Duration `json:"ca3_state_ttl"`
	CA3StateMaxSize    int           `json:"ca3_state_max_size"`
}

type ContextAssemblerFileIOConfig struct {
	ReuseHandle    bool `json:"reuse_handle"`
	BatchFlushSize int  `json:"batch_flush_size"`
}

type ContextAssemblerCA2Config struct {
	Enabled     bool                               `json:"enabled"`
	RoutingMode string                             `json:"routing_mode"`
	Agentic     ContextAssemblerCA2AgenticConfig   `json:"agentic"`
	StagePolicy ContextAssemblerCA2StagePolicy     `json:"stage_policy"`
	Timeout     ContextAssemblerCA2TimeoutConfig   `json:"timeout"`
	Stage2      ContextAssemblerCA2Stage2Config    `json:"stage2"`
	Routing     ContextAssemblerCA2RoutingConfig   `json:"routing"`
	TailRecap   ContextAssemblerCA2TailRecapConfig `json:"tail_recap"`
}

type ContextAssemblerCA2AgenticConfig struct {
	DecisionTimeout time.Duration `json:"decision_timeout"`
	FailurePolicy   string        `json:"failure_policy"`
}

type ContextAssemblerCA2StagePolicy struct {
	Stage1 string `json:"stage1"`
	Stage2 string `json:"stage2"`
}

type ContextAssemblerCA2TimeoutConfig struct {
	Stage1 time.Duration `json:"stage1"`
	Stage2 time.Duration `json:"stage2"`
}

type ContextAssemblerCA2Stage2Config struct {
	Provider string                            `json:"provider"`
	FilePath string                            `json:"file_path"`
	External ContextAssemblerCA2ExternalConfig `json:"external"`
}

type ContextAssemblerCA2ExternalConfig struct {
	Profile                  string                                   `json:"profile"`
	TemplateResolutionSource string                                   `json:"template_resolution_source,omitempty"`
	Endpoint                 string                                   `json:"endpoint"`
	Method                   string                                   `json:"method"`
	Auth                     ContextAssemblerCA2ExternalAuthConfig    `json:"auth"`
	Headers                  map[string]string                        `json:"headers"`
	Mapping                  ContextAssemblerCA2ExternalMappingConfig `json:"mapping"`
	Hints                    ContextAssemblerCA2ExternalHintConfig    `json:"hints"`
}

type ContextAssemblerCA2ExternalAuthConfig struct {
	BearerToken string `json:"bearer_token"`
	HeaderName  string `json:"header_name"`
}

type ContextAssemblerCA2ExternalMappingConfig struct {
	Request  ContextAssemblerCA2RequestMappingConfig  `json:"request"`
	Response ContextAssemblerCA2ResponseMappingConfig `json:"response"`
}

type ContextAssemblerCA2RequestMappingConfig struct {
	Mode           string `json:"mode"`
	MethodName     string `json:"method_name"`
	JSONRPCVersion string `json:"jsonrpc_version"`
	QueryField     string `json:"query_field"`
	SessionIDField string `json:"session_id_field"`
	RunIDField     string `json:"run_id_field"`
	MaxItemsField  string `json:"max_items_field"`
}

type ContextAssemblerCA2ResponseMappingConfig struct {
	ChunksField       string `json:"chunks_field"`
	SourceField       string `json:"source_field"`
	ReasonField       string `json:"reason_field"`
	ErrorField        string `json:"error_field"`
	ErrorMessageField string `json:"error_message_field"`
}

type ContextAssemblerCA2ExternalHintConfig struct {
	Enabled      bool     `json:"enabled"`
	Capabilities []string `json:"capabilities,omitempty"`
}

type ContextAssemblerCA2RoutingConfig struct {
	MinInputChars      int      `json:"min_input_chars"`
	TriggerKeywords    []string `json:"trigger_keywords"`
	RequireSystemGuard bool     `json:"require_system_guard"`
}

type ContextAssemblerCA2TailRecapConfig struct {
	Enabled       bool `json:"enabled"`
	MaxItems      int  `json:"max_items"`
	MaxFieldChars int  `json:"max_field_chars"`
}

type ContextAssemblerCA3Config struct {
	Enabled              bool                                       `json:"enabled"`
	MaxContextTokens     int                                        `json:"max_context_tokens"`
	GoldilocksMinPercent int                                        `json:"goldilocks_min_percent"`
	GoldilocksMaxPercent int                                        `json:"goldilocks_max_percent"`
	PercentThresholds    ContextAssemblerCA3Thresholds              `json:"percent_thresholds"`
	AbsoluteThresholds   ContextAssemblerCA3Thresholds              `json:"absolute_thresholds"`
	Stage1               ContextAssemblerCA3StageThresholdOverrides `json:"stage1"`
	Stage2               ContextAssemblerCA3StageThresholdOverrides `json:"stage2"`
	Stage2Pass           ContextAssemblerCA3Stage2PassConfig        `json:"stage2_pass"`
	Protection           ContextAssemblerCA3ProtectionConfig        `json:"protection"`
	Squash               ContextAssemblerCA3SquashConfig            `json:"squash"`
	Prune                ContextAssemblerCA3PruneConfig             `json:"prune"`
	Emergency            ContextAssemblerCA3EmergencyConfig         `json:"emergency"`
	Spill                ContextAssemblerCA3SpillConfig             `json:"spill"`
	Tokenizer            ContextAssemblerCA3TokenizerConfig         `json:"tokenizer"`
	Compaction           ContextAssemblerCA3CompactionConfig        `json:"compaction"`
}

type ContextAssemblerCA3Thresholds struct {
	Safe      int `json:"safe"`
	Comfort   int `json:"comfort"`
	Warning   int `json:"warning"`
	Danger    int `json:"danger"`
	Emergency int `json:"emergency"`
}

type ContextAssemblerCA3StageThresholdOverrides struct {
	PercentThresholds  ContextAssemblerCA3Thresholds `json:"percent_thresholds"`
	AbsoluteThresholds ContextAssemblerCA3Thresholds `json:"absolute_thresholds"`
}

type ContextAssemblerCA3Stage2PassConfig struct {
	SkipNoDelta bool `json:"skip_no_delta"`
}

type ContextAssemblerCA3ProtectionConfig struct {
	CriticalKeywords  []string `json:"critical_keywords"`
	ImmutableKeywords []string `json:"immutable_keywords"`
}

type ContextAssemblerCA3SquashConfig struct {
	Enabled         bool `json:"enabled"`
	MaxContentRunes int  `json:"max_content_runes"`
}

type ContextAssemblerPreCompactionConfig struct {
	Enabled               bool `json:"enabled"`
	ToolResultMaxRunes    int  `json:"tool_result_max_runes"`
	ToolResultHeadRunes   int  `json:"tool_result_head_runes"`
	KeepRecentToolResults int  `json:"keep_recent_tool_results"`
}

type ContextAssemblerCA3PruneConfig struct {
	Enabled         bool     `json:"enabled"`
	TargetPercent   int      `json:"target_percent"`
	KeywordPriority []string `json:"keyword_priority"`
}

type ContextAssemblerCA3EmergencyConfig struct {
	RejectLowPriority  bool     `json:"reject_low_priority"`
	HighPriorityTokens []string `json:"high_priority_tokens"`
}

type ContextAssemblerCA3SpillConfig struct {
	Enabled       bool                         `json:"enabled"`
	Backend       string                       `json:"backend"`
	Path          string                       `json:"path"`
	SwapBackLimit int                          `json:"swap_back_limit"`
	File          ContextAssemblerFileIOConfig `json:"file"`
}

type ContextAssemblerCA3TokenizerConfig struct {
	Mode               string        `json:"mode"`
	Provider           string        `json:"provider"`
	Model              string        `json:"model"`
	SmallDeltaTokens   int           `json:"small_delta_tokens"`
	SDKRefreshInterval time.Duration `json:"sdk_refresh_interval"`
}

type ContextAssemblerCA3CompactionConfig struct {
	Mode             string                                       `json:"mode"`
	SemanticTimeout  time.Duration                                `json:"semantic_timeout"`
	Quality          ContextAssemblerCA3CompactionQualityConfig   `json:"quality"`
	SemanticTemplate ContextAssemblerCA3SemanticTemplateConfig    `json:"semantic_template"`
	Embedding        ContextAssemblerCA3CompactionEmbeddingConfig `json:"embedding"`
	Reranker         ContextAssemblerCA3CompactionRerankerConfig  `json:"reranker"`
	Evidence         ContextAssemblerCA3CompactionEvidenceConfig  `json:"evidence"`
}

type ContextAssemblerCA3CompactionQualityConfig struct {
	Threshold float64                                     `json:"threshold"`
	Weights   ContextAssemblerCA3CompactionQualityWeights `json:"weights"`
}

type ContextAssemblerCA3CompactionQualityWeights struct {
	Coverage    float64 `json:"coverage"`
	Compression float64 `json:"compression"`
	Validity    float64 `json:"validity"`
}

type ContextAssemblerCA3SemanticTemplateConfig struct {
	Prompt              string   `json:"prompt"`
	AllowedPlaceholders []string `json:"allowed_placeholders"`
}

type ContextAssemblerCA3CompactionEmbeddingConfig struct {
	Enabled          bool                                            `json:"enabled"`
	Selector         string                                          `json:"selector"`
	Provider         string                                          `json:"provider"`
	Model            string                                          `json:"model"`
	Timeout          time.Duration                                   `json:"timeout"`
	SimilarityMetric string                                          `json:"similarity_metric"`
	RuleWeight       float64                                         `json:"rule_weight"`
	EmbeddingWeight  float64                                         `json:"embedding_weight"`
	Auth             ContextAssemblerCA3EmbeddingAuthConfig          `json:"auth"`
	ProviderAuth     ContextAssemblerCA3EmbeddingProviderAuthsConfig `json:"provider_auth"`
}

type ContextAssemblerCA3EmbeddingAuthConfig struct {
	APIKey  string `json:"api_key"`
	BaseURL string `json:"base_url"`
}

type ContextAssemblerCA3EmbeddingProviderAuthsConfig struct {
	OpenAI    ContextAssemblerCA3EmbeddingAuthConfig `json:"openai"`
	Gemini    ContextAssemblerCA3EmbeddingAuthConfig `json:"gemini"`
	Anthropic ContextAssemblerCA3EmbeddingAuthConfig `json:"anthropic"`
}

type ContextAssemblerCA3CompactionEvidenceConfig struct {
	Keywords     []string `json:"keywords"`
	RecentWindow int      `json:"recent_window"`
}

type ContextAssemblerCA3CompactionRerankerConfig struct {
	Enabled           bool                                                  `json:"enabled"`
	Timeout           time.Duration                                         `json:"timeout"`
	MaxRetries        int                                                   `json:"max_retries"`
	ThresholdProfiles map[string]float64                                    `json:"threshold_profiles"`
	Governance        ContextAssemblerCA3CompactionRerankerGovernanceConfig `json:"governance"`
}

type ContextAssemblerCA3CompactionRerankerGovernanceConfig struct {
	Mode                  string   `json:"mode"`
	ProfileVersion        string   `json:"profile_version"`
	RolloutProviderModels []string `json:"rollout_provider_models"`
}

type SecurityConfig struct {
	Scan             SecurityScanConfig             `json:"scan"`
	Redaction        SecurityRedactionConfig        `json:"redaction"`
	ToolGovernance   SecurityToolGovernanceConfig   `json:"tool_governance"`
	ModelIOFiltering SecurityModelIOFilteringConfig `json:"model_io_filtering"`
	Sandbox          SecuritySandboxConfig          `json:"sandbox"`
	SecurityEvent    SecurityEventConfig            `json:"security_event"`
}

type SecurityScanConfig struct {
	Mode              string `json:"mode"`
	GovulncheckEnable bool   `json:"govulncheck_enabled"`
}

type SecurityRedactionConfig struct {
	Enabled  bool     `json:"enabled"`
	Strategy string   `json:"strategy"`
	Keywords []string `json:"keywords"`
}

type SecurityToolGovernanceConfig struct {
	Enabled           bool                                    `json:"enabled"`
	Mode              string                                  `json:"mode"`
	Permission        SecurityPermissionConfig                `json:"permission"`
	RateLimit         SecurityRateLimitConfig                 `json:"rate_limit"`
	RecoverableDenial SecurityToolGovernanceRecoverableConfig `json:"recoverable_denial"`
}

type SecurityToolGovernanceRecoverableConfig struct {
	Enabled bool `json:"enabled"`
}

type SecurityPermissionConfig struct {
	Default    string            `json:"default"`
	DenyAction string            `json:"deny_action"`
	ByTool     map[string]string `json:"by_tool"`
}

type SecurityRateLimitConfig struct {
	Enabled      bool           `json:"enabled"`
	Scope        string         `json:"scope"`
	Window       time.Duration  `json:"window"`
	Limit        int            `json:"limit"`
	ByToolLimit  map[string]int `json:"by_tool_limit"`
	ExceedAction string         `json:"exceed_action"`
}

type SecurityModelIOFilteringConfig struct {
	Enabled                 bool                             `json:"enabled"`
	RequireRegisteredFilter bool                             `json:"require_registered_filter"`
	Input                   SecurityModelIOFilterStageConfig `json:"input"`
	Output                  SecurityModelIOFilterStageConfig `json:"output"`
}

type SecurityModelIOFilterStageConfig struct {
	Enabled     bool   `json:"enabled"`
	BlockAction string `json:"block_action"`
}

type SecurityEventConfig struct {
	Enabled  bool                        `json:"enabled"`
	Alert    SecurityEventAlertConfig    `json:"alert"`
	Delivery SecurityEventDeliveryConfig `json:"delivery"`
	Severity SecuritySeverityConfig      `json:"severity"`
}

type SecuritySandboxConfig struct {
	Enabled  bool                                    `json:"enabled"`
	Mode     string                                  `json:"mode"`
	Required bool                                    `json:"required"`
	Policy   SecuritySandboxPolicyConfig             `json:"policy"`
	Executor SecuritySandboxExecutorConfig           `json:"executor"`
	Profiles map[string]SecuritySandboxProfileConfig `json:"profiles"`
	Rollout  SecuritySandboxRolloutConfig            `json:"rollout"`
	Capacity SecuritySandboxCapacityConfig           `json:"capacity"`
	Egress   SecuritySandboxEgressConfig             `json:"egress"`
}

type SecuritySandboxPolicyConfig struct {
	DefaultAction        string            `json:"default_action"`
	ByTool               map[string]string `json:"by_tool"`
	Profile              string            `json:"profile"`
	ProfileByTool        map[string]string `json:"profile_by_tool"`
	FallbackAction       string            `json:"fallback_action"`
	FallbackActionByTool map[string]string `json:"fallback_action_by_tool"`
}

type SecuritySandboxExecutorConfig struct {
	Backend              string   `json:"backend"`
	SessionMode          string   `json:"session_mode"`
	RequiredCapabilities []string `json:"required_capabilities"`
	// ExternalBackend selects an opt-in external runtime adapter that is
	// mapped onto Backend (the canonical profile). Empty means disabled.
	ExternalBackend string `json:"external_backend"`
	// ExternalBaseURL points at the runtime endpoint (for example a locally
	// started docker service during onboarding). Empty keeps the adapter in
	// backend_unavailable state instead of failing startup.
	ExternalBaseURL string `json:"external_base_url"`
}

type SecuritySandboxProfileConfig struct {
	Network        SecuritySandboxNetworkPolicyConfig    `json:"network"`
	Filesystem     SecuritySandboxFilesystemPolicyConfig `json:"filesystem"`
	Mounts         []SecuritySandboxMountConfig          `json:"mounts"`
	ResourceLimits SecuritySandboxResourceLimitsConfig   `json:"resource_limits"`
	Timeouts       SecuritySandboxTimeoutsConfig         `json:"timeouts"`
}

type SecuritySandboxNetworkPolicyConfig struct {
	Mode            string   `json:"mode"`
	EgressAllowlist []string `json:"egress_allowlist"`
}

type SecuritySandboxFilesystemPolicyConfig struct {
	ReadonlyRoot bool `json:"readonly_root"`
}

type SecuritySandboxMountConfig struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	ReadOnly bool   `json:"read_only"`
}

type SecuritySandboxResourceLimitsConfig struct {
	CPUMilli    int64 `json:"cpu_milli"`
	MemoryBytes int64 `json:"memory_bytes"`
	PIDLimit    int   `json:"pid_limit"`
}

type SecuritySandboxTimeoutsConfig struct {
	LaunchTimeout time.Duration `json:"launch_timeout"`
	ExecTimeout   time.Duration `json:"exec_timeout"`
}

type SecuritySandboxRolloutConfig struct {
	Phase               string        `json:"phase"`
	TrafficRatio        float64       `json:"traffic_ratio"`
	HealthWindow        time.Duration `json:"health_window"`
	ErrorBudget         float64       `json:"error_budget"`
	FreezeOnBreach      bool          `json:"freeze_on_breach"`
	Cooldown            time.Duration `json:"cooldown"`
	ManualUnfreezeToken string        `json:"manual_unfreeze_token"`
}

type SecuritySandboxCapacityConfig struct {
	MaxInflight       int    `json:"max_inflight"`
	MaxQueue          int    `json:"max_queue"`
	ThrottleThreshold int    `json:"throttle_threshold"`
	DenyThreshold     int    `json:"deny_threshold"`
	DegradedPolicy    string `json:"degraded_policy"`
}

type SecuritySandboxEgressConfig struct {
	Enabled       bool              `json:"enabled"`
	DefaultAction string            `json:"default_action"`
	ByTool        map[string]string `json:"by_tool"`
	Allowlist     []string          `json:"allowlist"`
	OnViolation   string            `json:"on_violation"`
}

type SecurityEventAlertConfig struct {
	TriggerPolicy string                           `json:"trigger_policy"`
	Sink          string                           `json:"sink"`
	Callback      SecurityEventAlertCallbackConfig `json:"callback"`
}

type SecurityEventAlertCallbackConfig struct {
	RequireRegistered bool `json:"require_registered"`
}

type SecurityEventDeliveryConfig struct {
	Mode           string                             `json:"mode"`
	Queue          SecurityEventDeliveryQueueConfig   `json:"queue"`
	Timeout        time.Duration                      `json:"timeout"`
	Retry          SecurityEventDeliveryRetryConfig   `json:"retry"`
	CircuitBreaker SecurityEventDeliveryCircuitConfig `json:"circuit_breaker"`
}

type SecurityEventDeliveryQueueConfig struct {
	Size           int    `json:"size"`
	OverflowPolicy string `json:"overflow_policy"`
}

type SecurityEventDeliveryRetryConfig struct {
	MaxAttempts    int           `json:"max_attempts"`
	BackoffInitial time.Duration `json:"backoff_initial"`
	BackoffMax     time.Duration `json:"backoff_max"`
}

type SecurityEventDeliveryCircuitConfig struct {
	FailureThreshold int           `json:"failure_threshold"`
	OpenWindow       time.Duration `json:"open_window"`
	HalfOpenProbes   int           `json:"half_open_probes"`
}

type SecuritySeverityConfig struct {
	Default      string            `json:"default"`
	ByPolicyKind map[string]string `json:"by_policy_kind"`
	ByReasonCode map[string]string `json:"by_reason_code"`
}

type LoadOptions struct {
	FilePath  string
	EnvPrefix string
}

func DefaultConfig() Config {
	return Config{
		MCP: MCPConfig{
			ActiveProfile: ProfileDefault,
			Profiles: map[string]types.MCPRuntimePolicy{
				ProfileDev:            defaultPolicyFor(ProfileDev),
				ProfileDefault:        defaultPolicyFor(ProfileDefault),
				ProfileHighThroughput: defaultPolicyFor(ProfileHighThroughput),
				ProfileHighReliab:     defaultPolicyFor(ProfileHighReliab),
			},
		},
		Concurrency: ConcurrencyConfig{
			LocalMaxWorkers:          8,
			LocalQueueSize:           32,
			Backpressure:             types.BackpressureBlock,
			CancelPropagationTimeout: 1500 * time.Millisecond,
			DropLowPriority: DropLowPriorityConfig{
				PriorityByTool:      map[string]string{},
				PriorityByKeyword:   map[string]string{},
				DroppablePriorities: []string{DropPriorityLow},
			},
		},
		Diagnostics: DiagnosticsConfig{
			MaxCallRecords:  200,
			MaxRunRecords:   200,
			MaxReloadErrors: 100,
			MaxSkillRecords: 200,
			Cardinality: DiagnosticsCardinalityConfig{
				Enabled:        true,
				MaxMapEntries:  64,
				MaxListEntries: 64,
				MaxStringBytes: 2048,
				OverflowPolicy: DiagnosticsCardinalityOverflowTruncateAndRecord,
			},
			TimelineTrend: DiagnosticsTimelineTrendConfig{
				Enabled:    true,
				LastNRuns:  100,
				TimeWindow: 15 * time.Minute,
			},
			ContextStage2ExternalTrend: DiagnosticsContextStage2ExternalTrendConfig{
				Enabled: true,
				Window:  15 * time.Minute,
				Thresholds: DiagnosticsContextStage2ExternalTrendThresholds{
					P95LatencyMs: 1500,
					ErrorRate:    0.10,
					HitRate:      0.20,
				},
			},
		},
		Runtime: RuntimeDomainConfig{
			Coordination: DefaultRuntimeCoordinationConfig(),
			React: RuntimeReactConfig{
				Enabled:                   true,
				MaxIterations:             12,
				ToolCallLimit:             64,
				StreamToolDispatchEnabled: true,
				OnBudgetExhausted:         RuntimeReactOnBudgetExhaustedFailFast,
				PlanNotebook: RuntimeReactPlanNotebookConfig{
					Enabled:           false,
					MaxHistory:        32,
					OnRecoverConflict: RuntimeReactPlanNotebookRecoverConflictReject,
				},
				PlanChangeHook: RuntimeReactPlanChangeHookConfig{
					Enabled:   false,
					FailMode:  RuntimeReactPlanChangeHookFailModeFailFast,
					TimeoutMs: 2000,
				},
			},
			Realtime: RuntimeRealtimeConfig{
				Protocol: RuntimeRealtimeProtocolConfig{
					Enabled:           false,
					Version:           RuntimeRealtimeProtocolVersionV1,
					MaxBufferedEvents: 512,
				},
				InterruptResume: RuntimeRealtimeInterruptResumeConfig{
					Enabled:             false,
					ResumeCursorTTLMS:   300000,
					IdempotencyWindowMS: 120000,
				},
			},
			Context: RuntimeContextConfig{
				JIT: RuntimeContextJITConfig{
					ReferenceFirst: RuntimeContextJITReferenceFirstConfig{
						Enabled:          false,
						MaxRefs:          8,
						MaxResolveTokens: 4096,
					},
					IsolateHandoff: RuntimeContextJITIsolateHandoffConfig{
						Enabled:       false,
						DefaultTTLMS:  300000,
						MinConfidence: 0.60,
					},
					EditGate: RuntimeContextJITEditGateConfig{
						Enabled:            false,
						ClearAtLeastTokens: 1024,
						MinGainRatio:       0.20,
					},
					Compaction: RuntimeContextJITCompactionConfig{
						QualityThreshold: 0.60,
						FallbackPolicy:   RuntimeContextJITCompactionFallbackPolicyBestEffort,
						Handoff:          RuntimeContextJITHandoffConfig{Enabled: false, MaxSerializedBytes: 64 * 1024, MaxLatencyMS: 100, QualityThreshold: 0.60, FailurePolicy: RuntimeContextJITCompactionFallbackPolicyBestEffort},
						RuleEligibility: RuntimeContextJITCompactionRuleEligibility{
							AllowOldestToolResult: true,
							MinRetainedEvidence:   1,
						},
					},
					SwapBack: RuntimeContextJITSwapBackConfig{
						Enabled:           false,
						MinRelevanceScore: 0.60,
						RankingStrategy:   RuntimeContextJITSwapBackRankingStrategyRelevanceThenRecency,
						CandidateWindow:   8,
					},
					LifecycleTiering: RuntimeContextJITLifecycleTieringConfig{
						Enabled:   false,
						HotTTLMS:  300000,
						WarmTTLMS: 1800000,
						ColdTTLMS: 7200000,
					},
					ColdStore: RuntimeContextJITColdStoreConfig{
						Retention: RuntimeContextJITColdStoreRetentionConfig{
							MaxAgeMS:   604800000,
							MaxRecords: 10000,
						},
						Quota: RuntimeContextJITColdStoreQuotaConfig{
							MaxBytes: 64 * 1024 * 1024,
						},
						Cleanup: RuntimeContextJITColdStoreCleanupConfig{
							Enabled:   true,
							BatchSize: 128,
						},
						Compact: RuntimeContextJITColdStoreCompactConfig{
							Enabled:               true,
							MinFragmentationRatio: 0.30,
						},
					},
				},
			},
			Readiness: RuntimeReadinessConfig{
				Enabled:            true,
				Strict:             false,
				RemoteProbeEnabled: false,
				Admission: RuntimeReadinessAdmissionConfig{
					Enabled:        false,
					Mode:           ReadinessAdmissionModeFailFast,
					BlockOn:        ReadinessAdmissionBlockOnBlockedOnly,
					DegradedPolicy: ReadinessAdmissionDegradedPolicyAllowAndRecord,
				},
			},
			ProviderCatalog: RuntimeProviderCatalogConfig{
				Enabled:     false,
				Version:     "",
				Descriptors: nil,
				Strict:      false,
			},
			Admission: RuntimeAdmissionConfig{
				Budget: RuntimeAdmissionBudgetConfig{
					Cost: RuntimeAdmissionBudgetCostConfig{
						DegradeThreshold: 0.75,
						HardThreshold:    1.0,
					},
					Latency: RuntimeAdmissionBudgetLatencyConfig{
						DegradeThreshold: 1200 * time.Millisecond,
						HardThreshold:    2 * time.Second,
					},
				},
				DegradePolicy: RuntimeAdmissionDegradePolicyConfig{
					Enabled: true,
					ActionOrder: []string{
						RuntimeAdmissionDegradeActionReduceToolCallLimit,
						RuntimeAdmissionDegradeActionTrimMemoryContext,
						RuntimeAdmissionDegradeActionSandboxThrottle,
					},
					ConflictPolicy: RuntimeAdmissionDegradeConflictPolicyFirstAction,
				},
			},
			State: RuntimeStateConfig{
				Snapshot: RuntimeStateSnapshotConfig{
					Enabled:       false,
					RestoreMode:   RuntimeStateSnapshotRestoreModeStrict,
					CompatWindow:  1,
					SchemaVersion: RuntimeStateSnapshotSchemaVersionV1,
					Entropy: RuntimeStateSnapshotEntropyConfig{
						Retention: RuntimeStateSnapshotEntropyRetentionConfig{
							MaxSnapshots: 0,
						},
						Quota: RuntimeStateSnapshotEntropyQuotaConfig{
							MaxBytes: 0,
						},
						Cleanup: RuntimeStateSnapshotEntropyCleanupConfig{
							Enabled:   false,
							BatchSize: 0,
						},
					},
				},
			},
			Session: RuntimeSessionConfig{
				State: RuntimeSessionStateConfig{
					Enabled:              false,
					PartialRestorePolicy: RuntimeSessionStatePartialRestorePolicyReject,
				},
			},
			Hooks: RuntimeHooksConfig{
				Enabled: false,
				Phases: []string{
					RuntimeHookPhaseBeforeReasoning,
					RuntimeHookPhaseAfterReasoning,
					RuntimeHookPhaseBeforeActing,
					RuntimeHookPhaseAfterActing,
					RuntimeHookPhaseBeforeReply,
					RuntimeHookPhaseAfterReply,
				},
				FailMode: RuntimeHooksFailModeFailFast,
				Timeout:  2 * time.Second,
			},
			ToolMiddleware: RuntimeToolMiddlewareConfig{
				Enabled:  false,
				Timeout:  2 * time.Second,
				FailMode: RuntimeToolMiddlewareFailModeFailFast,
			},
			Skill: RuntimeSkillConfig{
				Discovery: RuntimeSkillDiscoveryConfig{
					Mode:           RuntimeSkillDiscoveryModeAgentsMD,
					Roots:          []string{},
					AncestorLayers: false,
					MaxLayerDepth:  DefaultRuntimeSkillDiscoveryMaxLayerDepth,
					GlobalRoot:     "",
				},
				Preprocess: RuntimeSkillPreprocessConfig{
					Enabled:  false,
					Phase:    RuntimeSkillPreprocessPhaseBeforeRunStream,
					FailMode: RuntimeSkillPreprocessFailModeFailFast,
				},
				BundleMapping: RuntimeSkillBundleMappingConfig{
					PromptMode:     RuntimeSkillBundleMappingPromptModeDisabled,
					WhitelistMode:  RuntimeSkillBundleMappingWhitelistModeDisabled,
					ConflictPolicy: RuntimeSkillBundleMappingConflictPolicyFailFast,
				},
			},
			Arbitration: RuntimeArbitrationConfig{
				Version: RuntimeArbitrationVersionConfig{
					Enabled:       true,
					Default:       RuntimeArbitrationRuleVersionExplainabilityV1,
					CompatWindow:  1,
					OnUnsupported: RuntimeArbitrationVersionUnsupportedPolicyFailFast,
					OnMismatch:    RuntimeArbitrationVersionMismatchPolicyFailFast,
				},
			},
			Policy: RuntimePolicyConfig{
				Precedence: RuntimePolicyPrecedenceConfig{
					Version: RuntimePolicyPrecedenceVersionPolicyStackV1,
					Matrix:  DefaultRuntimePolicyPrecedenceMatrix(),
				},
				TieBreaker: RuntimePolicyTieBreakerConfig{
					Mode:        RuntimePolicyTieBreakerModeLexicalCodeThenSourceOrder,
					SourceOrder: RuntimePolicyCanonicalStages(),
				},
				Explainability: RuntimePolicyExplainabilityConfig{
					Enabled: true,
				},
			},
			OperationProfiles: RuntimeOperationProfilesConfig{
				DefaultProfile: OperationProfileLegacy,
				Legacy: RuntimeOperationProfileEntry{
					Timeout: 3 * time.Second,
				},
				Interactive: RuntimeOperationProfileEntry{
					Timeout: 10 * time.Second,
				},
				Background: RuntimeOperationProfileEntry{
					Timeout: 30 * time.Second,
				},
				Batch: RuntimeOperationProfileEntry{
					Timeout: 2 * time.Minute,
				},
			},
			Observability: RuntimeObservabilityConfig{
				Export: RuntimeObservabilityExportConfig{
					Enabled:         false,
					Profile:         RuntimeObservabilityExportProfileNone,
					Endpoint:        "",
					QueueCapacity:   1024,
					MaxBatchSize:    1,
					MaxFlushLatency: 50 * time.Millisecond,
					OnError:         RuntimeObservabilityExportOnErrorDegradeAndRecord,
				},
				Tracing: RuntimeObservabilityTracingConfig{
					OTel: RuntimeObservabilityTracingOTelConfig{
						Enabled:       false,
						Protocol:      RuntimeObservabilityTracingOTelProtocolGRPC,
						Endpoint:      "",
						SampleRatio:   1.0,
						ExportTimeout: 5 * time.Second,
						ResourceAttributes: map[string]string{
							"service.name":      "baymax-runtime",
							"service.namespace": "baymax",
						},
						SchemaVersion: RuntimeObservabilityTraceSchemaVersionOTelSemconvV1,
						OnError:       RuntimeObservabilityExportOnErrorDegradeAndRecord,
					},
				},
			},
			Eval: RuntimeEvalConfig{
				Agent: RuntimeEvalAgentConfig{
					Enabled:                        false,
					SuiteID:                        "agent_eval.v1",
					TaskSuccessThreshold:           0.90,
					ToolCorrectnessThreshold:       0.90,
					DenyInterceptAccuracyThreshold: 0.95,
					CostBudgetThreshold:            1.0,
					LatencyBudgetThreshold:         2 * time.Second,
				},
				Execution: RuntimeEvalExecutionConfig{
					Mode: RuntimeEvalExecutionModeLocal,
					Shard: RuntimeEvalExecutionShardConfig{
						Total: 1,
					},
					Retry: RuntimeEvalExecutionRetryConfig{
						MaxAttempts: 2,
					},
					Resume: RuntimeEvalExecutionResumeConfig{
						Enabled:  true,
						MaxCount: 3,
					},
					Aggregation: RuntimeEvalExecutionAggregationWeightedMean,
				},
				Extension: RuntimeEvalExtensionConfig{CorpusVersion: "evaluation_corpus.v1", RequireApproval: true},
			},
			Diagnostics: RuntimeDiagnosticsConfig{
				Bundle: RuntimeDiagnosticsBundleConfig{
					Enabled:   false,
					OutputDir: filepath.Join(os.TempDir(), "baymax", "diagnostics-bundles"),
					MaxSizeMB: 64,
					IncludeSections: []string{
						RuntimeDiagnosticsBundleSectionTimeline,
						RuntimeDiagnosticsBundleSectionDiagnostics,
						RuntimeDiagnosticsBundleSectionEffectiveConfig,
						RuntimeDiagnosticsBundleSectionReplayHints,
						RuntimeDiagnosticsBundleSectionGateFingerprint,
					},
				},
			},
			Memory: RuntimeMemoryConfig{
				Mode: RuntimeMemoryModeBuiltinFilesystem,
				External: RuntimeMemoryExternalConfig{
					Provider:        "",
					Profile:         "",
					ContractVersion: RuntimeMemoryContractVersionV1,
				},
				Builtin: RuntimeMemoryBuiltinConfig{
					RootDir: filepath.Join(os.TempDir(), "baymax", "memory-store"),
					Compaction: RuntimeMemoryBuiltinCompactionConfig{
						Enabled:        true,
						MinOps:         32,
						MaxWALBytes:    4 << 20,
						FsyncBatchSize: 1,
					},
				},
				Fallback: RuntimeMemoryFallbackConfig{
					Policy: RuntimeMemoryFallbackPolicyFailFast,
				},
				Scope: RuntimeMemoryScopeConfig{
					Default:         RuntimeMemoryScopeSession,
					Allowed:         []string{RuntimeMemoryScopeSession, RuntimeMemoryScopeProject, RuntimeMemoryScopeGlobal},
					AllowOverride:   true,
					GlobalNamespace: "global",
				},
				WriteMode: RuntimeMemoryWriteModeConfig{
					Mode:              RuntimeMemoryWriteModeAutomatic,
					AutomaticWindow:   30 * time.Minute,
					AgenticWindow:     2 * time.Hour,
					IdempotencyWindow: 24 * time.Hour,
				},
				InjectionBudget: RuntimeMemoryInjectionBudgetConfig{
					MaxRecords:     8,
					MaxBytes:       16 * 1024,
					TruncatePolicy: RuntimeMemoryInjectionTruncatePolicyScoreThenRecency,
				},
				Lifecycle: RuntimeMemoryLifecycleConfig{
					RetentionDays:    30,
					TTLEnabled:       false,
					TTL:              7 * 24 * time.Hour,
					ForgetScopeAllow: []string{RuntimeMemoryScopeSession, RuntimeMemoryScopeProject, RuntimeMemoryScopeGlobal},
				},
				Search: RuntimeMemorySearchConfig{
					Hybrid: RuntimeMemorySearchHybridConfig{
						Enabled:       true,
						KeywordWeight: 0.6,
						VectorWeight:  0.4,
					},
					Rerank: RuntimeMemorySearchRerankConfig{
						Enabled:       false,
						MaxCandidates: 32,
					},
					TemporalDecay: RuntimeMemorySearchTemporalDecayConfig{
						Enabled:      false,
						HalfLife:     7 * 24 * time.Hour,
						MaxBoostRate: 0.2,
					},
					IndexUpdatePolicy:   RuntimeMemorySearchIndexUpdatePolicyIncremental,
					DriftRecoveryPolicy: RuntimeMemorySearchDriftRecoveryPolicyIncrementalThenFull,
				},
			},
		},
		Adapter: AdapterConfig{
			Health: AdapterHealthConfig{
				Enabled:      false,
				Strict:       false,
				ProbeTimeout: 500 * time.Millisecond,
				CacheTTL:     30 * time.Second,
				Backoff: AdapterHealthBackoffConfig{
					Enabled:     true,
					Initial:     200 * time.Millisecond,
					Max:         5 * time.Second,
					Multiplier:  2.0,
					JitterRatio: 0.2,
				},
				Circuit: AdapterHealthCircuitConfig{
					Enabled:                  true,
					FailureThreshold:         3,
					OpenDuration:             30 * time.Second,
					HalfOpenMaxProbe:         1,
					HalfOpenSuccessThreshold: 2,
				},
			},
			Allowlist: AdapterAllowlistConfig{
				Enabled:            false,
				EnforcementMode:    AdapterAllowlistEnforcementModeEnforce,
				Entries:            []AdapterAllowlistEntry{},
				OnUnknownSignature: AdapterAllowlistUnknownSignatureDeny,
			},
		},
		Reload: ReloadConfig{
			Enabled:  false,
			Debounce: 200 * time.Millisecond,
		},
		ProviderFallback: ProviderFallbackConfig{
			Enabled:           false,
			Providers:         nil,
			DiscoveryTimeout:  1500 * time.Millisecond,
			DiscoveryCacheTTL: 5 * time.Minute,
		},
		Composer: ComposerConfig{
			Collab: ComposerCollabConfig{
				Enabled:            false,
				DefaultAggregation: ComposerCollabAggregationAllSettled,
				FailurePolicy:      ComposerCollabFailurePolicyFailFast,
				Retry: ComposerCollabRetryConfig{
					Enabled:        false,
					MaxAttempts:    3,
					BackoffInitial: 100 * time.Millisecond,
					BackoffMax:     2 * time.Second,
					Multiplier:     2.0,
					JitterRatio:    0.2,
					RetryOn:        ComposerCollabRetryOnTransportOnly,
				},
			},
		},
		Teams: TeamsConfig{
			Enabled:         false,
			DefaultStrategy: TeamsStrategySerial,
			TaskTimeout:     3 * time.Second,
			Parallel: TeamsParallelConfig{
				MaxWorkers: 4,
			},
			Vote: TeamsVoteConfig{
				TieBreak: TeamsVoteTieBreakHighestPriority,
			},
			Remote: TeamsRemoteConfig{
				Enabled:       false,
				RequirePeerID: true,
			},
		},
		Workflow: WorkflowConfig{
			Enabled:               false,
			PlannerValidationMode: WorkflowValidationModeStrict,
			DefaultStepTimeout:    3 * time.Second,
			CheckpointBackend:     WorkflowCheckpointMemory,
			CheckpointPath:        filepath.Join(os.TempDir(), "baymax", "workflow-checkpoints"),
			GraphComposability: WorkflowGraphComposabilityConfig{
				Enabled: false,
			},
			Remote: WorkflowRemoteConfig{
				Enabled:                 false,
				RequirePeerID:           true,
				DefaultRetryMaxAttempts: 2,
			},
		},
		A2A: A2AConfig{
			Enabled:       false,
			ClientTimeout: 1500 * time.Millisecond,
			Delivery: A2ADeliveryConfig{
				Mode:         A2ADeliveryModeCallback,
				FallbackMode: A2ADeliveryModeCallback,
				CallbackRetry: A2ADeliveryRetryConfig{
					MaxAttempts: 3,
					Backoff:     100 * time.Millisecond,
				},
				SSEReconnect: A2ADeliveryReconnectConfig{
					MaxAttempts: 3,
					Backoff:     100 * time.Millisecond,
				},
			},
			Card: A2ACardConfig{
				VersionPolicy: A2ACardVersionPolicyConfig{
					Mode:              A2ACardVersionPolicyStrictMajor,
					MinSupportedMinor: 0,
				},
			},
			CapabilityDiscovery: A2ACapabilityDiscoveryConfig{
				Enabled:       true,
				RequireAll:    true,
				MaxCandidates: 16,
			},
			AsyncReporting: A2AAsyncReportingConfig{
				Enabled: false,
				Sink:    A2AAsyncReportingSinkCallback,
				Retry: A2AAsyncReportingRetryConfig{
					MaxAttempts:    3,
					BackoffInitial: 50 * time.Millisecond,
					BackoffMax:     500 * time.Millisecond,
				},
			},
		},
		Mailbox: MailboxConfig{
			Enabled: false,
			Backend: MailboxBackendMemory,
			Path:    filepath.Join(os.TempDir(), "baymax", "mailbox-state.json"),
			Persistence: PersistenceConfig{
				Debounce:  0,
				BatchSize: 1,
			},
			Retry: MailboxRetryConfig{
				MaxAttempts:    3,
				BackoffInitial: 50 * time.Millisecond,
				BackoffMax:     500 * time.Millisecond,
				JitterRatio:    0.2,
			},
			TTL: 15 * time.Minute,
			DLQ: MailboxDLQConfig{
				Enabled: false,
			},
			Query: MailboxQueryConfig{
				PageSizeDefault: 50,
				PageSizeMax:     200,
			},
			Worker: MailboxWorkerConfig{
				Enabled:            false,
				PollInterval:       100 * time.Millisecond,
				HandlerErrorPolicy: MailboxWorkerHandlerErrorRequeue,
				InflightTimeout:    30 * time.Second,
				HeartbeatInterval:  5 * time.Second,
				ReclaimOnConsume:   true,
				PanicPolicy:        MailboxWorkerPanicPolicyFollow,
			},
		},
		Scheduler: SchedulerConfig{
			Enabled:           false,
			Backend:           SchedulerBackendMemory,
			Path:              filepath.Join(os.TempDir(), "baymax", "scheduler-state.json"),
			Persistence:       PersistenceConfig{Debounce: 0, BatchSize: 1},
			LeaseTimeout:      2 * time.Second,
			HeartbeatInterval: 500 * time.Millisecond,
			QueueLimit:        1024,
			RetryMaxAttempts:  3,
			QoS: SchedulerQoSConfig{
				Mode: SchedulerQoSModeFIFO,
				Fairness: SchedulerFairnessConfig{
					MaxConsecutiveClaimsPerPriority: 3,
				},
			},
			TaskBoard: SchedulerTaskBoardConfig{
				Control: SchedulerTaskBoardControlConfig{
					Enabled:               false,
					MaxManualRetryPerTask: 3,
				},
			},
			AsyncAwait: SchedulerAsyncAwaitConfig{
				ReportTimeout:    15 * time.Minute,
				LateReportPolicy: AsyncLateReportPolicyDropAndRecord,
				TimeoutTerminal:  AsyncTimeoutTerminalFailed,
				Reconcile: SchedulerAsyncAwaitReconcileConfig{
					Enabled:        false,
					Interval:       5 * time.Second,
					BatchSize:      64,
					JitterRatio:    0.2,
					NotFoundPolicy: AsyncReconcileNotFoundKeepTimeout,
				},
			},
			DLQ: SchedulerDLQConfig{
				Enabled: false,
			},
			Retry: SchedulerRetryConfig{
				Backoff: SchedulerRetryBackoffConfig{
					Enabled:     false,
					Initial:     50 * time.Millisecond,
					Max:         2 * time.Second,
					Multiplier:  2.0,
					JitterRatio: 0.2,
				},
			},
		},
		Recovery: RecoveryConfig{
			Enabled:                  false,
			Backend:                  RecoveryBackendMemory,
			Path:                     filepath.Join(os.TempDir(), "baymax", "recovery"),
			Persistence:              PersistenceConfig{Debounce: 0, BatchSize: 1},
			ConflictPolicy:           RecoveryConflictPolicyFailFast,
			ResumeBoundary:           RecoveryResumeBoundaryNextAttemptOnly,
			InflightPolicy:           RecoveryInflightPolicyNoRewind,
			TimeoutReentryPolicy:     RecoveryTimeoutReentryPolicySingleReentryFail,
			TimeoutReentryMaxPerTask: 1,
		},
		Subagent: SubagentConfig{
			MaxDepth:           4,
			MaxActiveChildren:  8,
			ChildTimeoutBudget: 5 * time.Second,
		},
		Skill: SkillConfig{
			TriggerScoring: SkillTriggerScoringConfig{
				Strategy:              SkillTriggerScoringStrategyLexicalWeightedKeywords,
				ConfidenceThreshold:   0.25,
				TieBreak:              SkillTriggerScoringTieBreakHighestPriority,
				SuppressLowConfidence: true,
				KeywordWeights: map[string]float64{
					"database": 1.5,
					"db":       1.5,
					"sql":      1.6,
					"search":   1.2,
					"retrieve": 1.2,
					"lookup":   1.1,
					"migrate":  1.3,
				},
				Lexical: SkillTriggerScoringLexicalConfig{
					TokenizerMode: SkillTriggerScoringTokenizerMixedCJKEN,
				},
				MaxSemanticCandidates: 5,
				Budget: SkillTriggerScoringBudgetConfig{
					Mode: SkillTriggerScoringBudgetModeAdaptive,
					Adaptive: SkillTriggerScoringAdaptiveBudgetConfig{
						MinK:           1,
						MaxK:           5,
						MinScoreMargin: 0.08,
					},
				},
				Embedding: SkillTriggerScoringEmbeddingConfig{
					Enabled:          false,
					Provider:         "openai",
					Model:            "text-embedding-3-small",
					Timeout:          300 * time.Millisecond,
					SimilarityMetric: SkillTriggerScoringSimilarityCosine,
					LexicalWeight:    0.7,
					EmbeddingWeight:  0.3,
				},
			},
		},
		ActionGate: ActionGateConfig{
			Enabled:        true,
			Policy:         ActionGatePolicyRequireConfirm,
			Timeout:        15 * time.Second,
			ToolNames:      nil,
			Keywords:       nil,
			DecisionByTool: map[string]string{},
			DecisionByWord: map[string]string{},
			ParameterRules: nil,
		},
		Clarification: ClarificationConfig{
			Enabled:       true,
			Timeout:       30 * time.Second,
			TimeoutPolicy: ClarificationTimeoutPolicyCancelByUser,
		},
		ContextAssembler: ContextAssemblerConfig{
			Enabled:       true,
			JournalPath:   filepath.Join(os.TempDir(), "baymax", "context-journal.jsonl"),
			PrefixVersion: "ca1",
			Storage: ContextAssemblerStorageConfig{
				Backend: "file",
				File: ContextAssemblerFileIOConfig{
					ReuseHandle:    false,
					BatchFlushSize: 1,
				},
			},
			Cache: ContextAssemblerCacheConfig{
				RunFinishedCleanup: true,
				PrefixCacheTTL:     30 * time.Minute,
				PrefixCacheMaxSize: 2048,
				CA3StateTTL:        30 * time.Minute,
				CA3StateMaxSize:    1024,
			},
			Guard: ContextAssemblerGuardConfig{
				FailFast: true,
			},
			PreCompaction: ContextAssemblerPreCompactionConfig{
				Enabled:               false,
				ToolResultMaxRunes:    8000,
				ToolResultHeadRunes:   800,
				KeepRecentToolResults: 6,
			},
			CA2: ContextAssemblerCA2Config{
				Enabled:     false,
				RoutingMode: "rules",
				Agentic: ContextAssemblerCA2AgenticConfig{
					DecisionTimeout: 80 * time.Millisecond,
					FailurePolicy:   ContextCA2AgenticFailurePolicyBestEffortRules,
				},
				StagePolicy: ContextAssemblerCA2StagePolicy{
					Stage1: "fail_fast",
					Stage2: "best_effort",
				},
				Timeout: ContextAssemblerCA2TimeoutConfig{
					Stage1: 80 * time.Millisecond,
					Stage2: 120 * time.Millisecond,
				},
				Stage2: ContextAssemblerCA2Stage2Config{
					Provider: "file",
					FilePath: filepath.Join(os.TempDir(), "baymax", "context-stage2.jsonl"),
					External: ContextAssemblerCA2ExternalConfig{
						Profile:                  ContextStage2ExternalProfileHTTPGeneric,
						TemplateResolutionSource: Stage2TemplateResolutionProfileDefaultsOnly,
						Endpoint:                 "",
						Method:                   "POST",
						Auth: ContextAssemblerCA2ExternalAuthConfig{
							BearerToken: "",
							HeaderName:  "Authorization",
						},
						Headers: map[string]string{},
						Mapping: ContextAssemblerCA2ExternalMappingConfig{
							Request: ContextAssemblerCA2RequestMappingConfig{
								Mode:           "plain",
								MethodName:     "",
								JSONRPCVersion: "2.0",
								QueryField:     "query",
								SessionIDField: "session_id",
								RunIDField:     "run_id",
								MaxItemsField:  "max_items",
							},
							Response: ContextAssemblerCA2ResponseMappingConfig{
								ChunksField:       "chunks",
								SourceField:       "source",
								ReasonField:       "reason",
								ErrorField:        "error",
								ErrorMessageField: "error.message",
							},
						},
						Hints: ContextAssemblerCA2ExternalHintConfig{
							Enabled:      false,
							Capabilities: []string{},
						},
					},
				},
				Routing: ContextAssemblerCA2RoutingConfig{
					MinInputChars:      120,
					TriggerKeywords:    []string{"search", "retrieve", "reference", "lookup", "资料", "检索"},
					RequireSystemGuard: true,
				},
				TailRecap: ContextAssemblerCA2TailRecapConfig{
					Enabled:       true,
					MaxItems:      4,
					MaxFieldChars: 256,
				},
			},
			CA3: ContextAssemblerCA3Config{
				Enabled:              true,
				MaxContextTokens:     128000,
				GoldilocksMinPercent: 35,
				GoldilocksMaxPercent: 60,
				PercentThresholds: ContextAssemblerCA3Thresholds{
					Safe:      20,
					Comfort:   40,
					Warning:   60,
					Danger:    75,
					Emergency: 90,
				},
				AbsoluteThresholds: ContextAssemblerCA3Thresholds{
					Safe:      24000,
					Comfort:   48000,
					Warning:   72000,
					Danger:    96000,
					Emergency: 115200,
				},
				Stage1: ContextAssemblerCA3StageThresholdOverrides{},
				Stage2: ContextAssemblerCA3StageThresholdOverrides{},
				Stage2Pass: ContextAssemblerCA3Stage2PassConfig{
					SkipNoDelta: false,
				},
				Protection: ContextAssemblerCA3ProtectionConfig{
					CriticalKeywords:  []string{"critical"},
					ImmutableKeywords: []string{"immutable"},
				},
				Squash: ContextAssemblerCA3SquashConfig{
					Enabled:         true,
					MaxContentRunes: 320,
				},
				Prune: ContextAssemblerCA3PruneConfig{
					Enabled:         true,
					TargetPercent:   55,
					KeywordPriority: []string{"error", "decision", "constraint", "risk", "todo"},
				},
				Emergency: ContextAssemblerCA3EmergencyConfig{
					RejectLowPriority:  true,
					HighPriorityTokens: []string{"urgent", "critical", "incident"},
				},
				Spill: ContextAssemblerCA3SpillConfig{
					Enabled:       true,
					Backend:       "file",
					Path:          filepath.Join(os.TempDir(), "baymax", "context-spill.jsonl"),
					SwapBackLimit: 4,
					File: ContextAssemblerFileIOConfig{
						ReuseHandle:    false,
						BatchFlushSize: 1,
					},
				},
				Tokenizer: ContextAssemblerCA3TokenizerConfig{
					Mode:               "sdk_preferred",
					Provider:           "openai",
					Model:              "gpt-5.4",
					SmallDeltaTokens:   1024 * 8,
					SDKRefreshInterval: 5 * time.Second,
				},
				Compaction: ContextAssemblerCA3CompactionConfig{
					Mode:            "truncate",
					SemanticTimeout: 800 * time.Millisecond,
					Quality: ContextAssemblerCA3CompactionQualityConfig{
						Threshold: 0.60,
						Weights: ContextAssemblerCA3CompactionQualityWeights{
							Coverage:    0.50,
							Compression: 0.30,
							Validity:    0.20,
						},
					},
					SemanticTemplate: ContextAssemblerCA3SemanticTemplateConfig{
						Prompt:              "Compress the text for context-window efficiency while preserving intent, constraints, decisions, todo, and risk details. Return plain text only in Chinese if source is Chinese, otherwise keep source language. Keep output under {{max_runes}} characters.\n\nUser input:\n{{input}}\n\nSource:\n{{source}}",
						AllowedPlaceholders: []string{"input", "source", "max_runes", "model", "messages_count"},
					},
					Embedding: ContextAssemblerCA3CompactionEmbeddingConfig{
						Enabled:          false,
						Selector:         "",
						Provider:         "openai",
						Model:            "text-embedding-3-small",
						Timeout:          800 * time.Millisecond,
						SimilarityMetric: "cosine",
						RuleWeight:       0.7,
						EmbeddingWeight:  0.3,
						Auth:             ContextAssemblerCA3EmbeddingAuthConfig{},
						ProviderAuth:     ContextAssemblerCA3EmbeddingProviderAuthsConfig{},
					},
					Reranker: ContextAssemblerCA3CompactionRerankerConfig{
						Enabled:           false,
						Timeout:           500 * time.Millisecond,
						MaxRetries:        1,
						ThresholdProfiles: map[string]float64{},
						Governance: ContextAssemblerCA3CompactionRerankerGovernanceConfig{
							Mode:                  CA3RerankerGovernanceModeEnforce,
							ProfileVersion:        "",
							RolloutProviderModels: []string{},
						},
					},
					Evidence: ContextAssemblerCA3CompactionEvidenceConfig{
						Keywords:     []string{"decision", "constraint", "todo", "risk"},
						RecentWindow: 0,
					},
				},
			},
		},
		Security: SecurityConfig{
			Scan: SecurityScanConfig{
				Mode:              SecurityScanModeStrict,
				GovulncheckEnable: true,
			},
			Redaction: SecurityRedactionConfig{
				Enabled:  true,
				Strategy: SecurityRedactionKeyword,
				Keywords: []string{"token", "password", "secret", "api_key", "apikey"},
			},
			ToolGovernance: SecurityToolGovernanceConfig{
				Enabled: true,
				Mode:    SecurityGovernanceModeEnforce,
				Permission: SecurityPermissionConfig{
					Default:    SecurityToolPolicyAllow,
					DenyAction: SecurityToolPolicyDeny,
					ByTool:     map[string]string{},
				},
				RateLimit: SecurityRateLimitConfig{
					Enabled:      true,
					Scope:        SecurityToolRateLimitScopeProcess,
					Window:       time.Minute,
					Limit:        120,
					ByToolLimit:  map[string]int{},
					ExceedAction: SecurityToolPolicyDeny,
				},
			},
			ModelIOFiltering: SecurityModelIOFilteringConfig{
				Enabled:                 true,
				RequireRegisteredFilter: false,
				Input: SecurityModelIOFilterStageConfig{
					Enabled:     true,
					BlockAction: SecurityModelIOFilterBlockActionDeny,
				},
				Output: SecurityModelIOFilterStageConfig{
					Enabled:     true,
					BlockAction: SecurityModelIOFilterBlockActionDeny,
				},
			},
			Sandbox: SecuritySandboxConfig{
				Enabled:  false,
				Mode:     SecuritySandboxModeObserve,
				Required: false,
				Policy: SecuritySandboxPolicyConfig{
					DefaultAction:  SecuritySandboxActionHost,
					ByTool:         map[string]string{},
					Profile:        SecuritySandboxDefaultProfile,
					ProfileByTool:  map[string]string{},
					FallbackAction: SecuritySandboxFallbackAllowAndRecord,
					FallbackActionByTool: map[string]string{
						SecuritySandboxSelectorLocalShell:       SecuritySandboxFallbackDeny,
						SecuritySandboxSelectorLocalProcessExec: SecuritySandboxFallbackDeny,
						SecuritySandboxSelectorLocalFSWrite:     SecuritySandboxFallbackDeny,
						SecuritySandboxSelectorMCPStdioCommand:  SecuritySandboxFallbackDeny,
					},
				},
				Executor: SecuritySandboxExecutorConfig{
					Backend:              SecuritySandboxBackendWindowsJob,
					SessionMode:          SecuritySandboxSessionModePerCall,
					RequiredCapabilities: []string{SecuritySandboxCapabilityStdoutStderrCapture},
				},
				Profiles: map[string]SecuritySandboxProfileConfig{
					SecuritySandboxDefaultProfile: {
						Network: SecuritySandboxNetworkPolicyConfig{
							Mode:            SecuritySandboxCapabilityNetworkOff,
							EgressAllowlist: []string{},
						},
						Filesystem: SecuritySandboxFilesystemPolicyConfig{
							ReadonlyRoot: true,
						},
						Mounts: []SecuritySandboxMountConfig{},
						ResourceLimits: SecuritySandboxResourceLimitsConfig{
							CPUMilli:    1000,
							MemoryBytes: 512 * 1024 * 1024,
							PIDLimit:    256,
						},
						Timeouts: SecuritySandboxTimeoutsConfig{
							LaunchTimeout: 2 * time.Second,
							ExecTimeout:   30 * time.Second,
						},
					},
				},
				Rollout: SecuritySandboxRolloutConfig{
					Phase:               SecuritySandboxRolloutPhaseObserve,
					TrafficRatio:        0,
					HealthWindow:        5 * time.Minute,
					ErrorBudget:         0.05,
					FreezeOnBreach:      true,
					Cooldown:            10 * time.Minute,
					ManualUnfreezeToken: "",
				},
				Capacity: SecuritySandboxCapacityConfig{
					MaxInflight:       32,
					MaxQueue:          128,
					ThrottleThreshold: 96,
					DenyThreshold:     120,
					DegradedPolicy:    SecuritySandboxCapacityDegradedPolicyAllowAndRecord,
				},
				Egress: SecuritySandboxEgressConfig{
					Enabled:       true,
					DefaultAction: SecuritySandboxEgressActionDeny,
					ByTool:        map[string]string{},
					Allowlist:     []string{},
					OnViolation:   SecuritySandboxEgressOnViolationDeny,
				},
			},
			SecurityEvent: SecurityEventConfig{
				Enabled: true,
				Alert: SecurityEventAlertConfig{
					TriggerPolicy: SecurityEventAlertPolicyDenyOnly,
					Sink:          SecurityEventAlertSinkCallback,
					Callback: SecurityEventAlertCallbackConfig{
						RequireRegistered: false,
					},
				},
				Delivery: SecurityEventDeliveryConfig{
					Mode: SecurityEventDeliveryModeAsync,
					Queue: SecurityEventDeliveryQueueConfig{
						Size:           128,
						OverflowPolicy: SecurityEventDeliveryOverflowDropOld,
					},
					Timeout: 1200 * time.Millisecond,
					Retry: SecurityEventDeliveryRetryConfig{
						MaxAttempts:    3,
						BackoffInitial: 120 * time.Millisecond,
						BackoffMax:     800 * time.Millisecond,
					},
					CircuitBreaker: SecurityEventDeliveryCircuitConfig{
						FailureThreshold: 5,
						OpenWindow:       5 * time.Second,
						HalfOpenProbes:   1,
					},
				},
				Severity: SecuritySeverityConfig{
					Default: SecurityEventSeverityHigh,
					ByPolicyKind: map[string]string{
						"permission": SecurityEventSeverityHigh,
						"rate_limit": SecurityEventSeverityHigh,
						"io_filter":  SecurityEventSeverityHigh,
					},
					ByReasonCode: map[string]string{
						"security.permission_denied":   SecurityEventSeverityHigh,
						"security.rate_limit_exceeded": SecurityEventSeverityHigh,
						"security.io_filter_denied":    SecurityEventSeverityHigh,
						"security.io_filter_error":     SecurityEventSeverityHigh,
						"security.io_filter_missing":   SecurityEventSeverityHigh,
						"security.io_filter_match":     SecurityEventSeverityMedium,
					},
				},
			},
		},
	}
}

func Load(opts LoadOptions) (Config, error) {
	cfg, _, err := loadWithSnapshot(opts)
	return cfg, err
}

func loadWithSnapshot(opts LoadOptions) (Config, map[string]any, error) {
	v := viper.New()
	envPrefix := strings.TrimSpace(opts.EnvPrefix)
	if envPrefix == "" {
		envPrefix = DefaultEnvPrefix
	}
	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	applyDefaults(v)

	if strings.TrimSpace(opts.FilePath) != "" {
		v.SetConfigFile(opts.FilePath)
		v.SetConfigType("yaml")
		if err := v.ReadInConfig(); err != nil {
			return Config{}, nil, fmt.Errorf("read runtime config: %w", err)
		}
	}
	applyContextAssemblerSemanticAliasCompatibility(v)

	cfg, err := buildConfig(v)
	if err != nil {
		return Config{}, nil, err
	}
	if err := Validate(cfg); err != nil {
		return Config{}, nil, err
	}
	raw, err := toMap(cfg)
	if err != nil {
		return Config{}, nil, err
	}
	return cfg, raw, nil
}

func Validate(cfg Config) error {
	if strings.TrimSpace(cfg.MCP.ActiveProfile) == "" {
		return errors.New("mcp.active_profile is required")
	}
	if len(cfg.MCP.Profiles) == 0 {
		return errors.New("mcp.profiles must not be empty")
	}
	if _, ok := cfg.MCP.Profiles[cfg.MCP.ActiveProfile]; !ok {
		return fmt.Errorf("mcp.active_profile=%q not found in mcp.profiles", cfg.MCP.ActiveProfile)
	}
	for name, p := range cfg.MCP.Profiles {
		if strings.TrimSpace(name) == "" {
			return errors.New("mcp.profiles contains empty profile name")
		}
		if p.CallTimeout <= 0 {
			return fmt.Errorf("mcp.profiles.%s.call_timeout must be > 0", name)
		}
		if p.Retry < 0 {
			return fmt.Errorf("mcp.profiles.%s.retry must be >= 0", name)
		}
		if p.Backoff <= 0 {
			return fmt.Errorf("mcp.profiles.%s.backoff must be > 0", name)
		}
		if p.QueueSize <= 0 {
			return fmt.Errorf("mcp.profiles.%s.queue_size must be > 0", name)
		}
		if p.ReadPoolSize <= 0 {
			return fmt.Errorf("mcp.profiles.%s.read_pool_size must be > 0", name)
		}
		if p.WritePoolSize <= 0 {
			return fmt.Errorf("mcp.profiles.%s.write_pool_size must be > 0", name)
		}
		if err := validateMCPBackpressure(p.Backpressure, fmt.Sprintf("mcp.profiles.%s.backpressure", name)); err != nil {
			return err
		}
	}
	if cfg.Concurrency.LocalMaxWorkers <= 0 {
		return errors.New("concurrency.local_max_workers must be > 0")
	}
	if cfg.Concurrency.LocalQueueSize <= 0 {
		return errors.New("concurrency.local_queue_size must be > 0")
	}
	if err := validateBackpressure(cfg.Concurrency.Backpressure, "concurrency.backpressure"); err != nil {
		return err
	}
	if cfg.Concurrency.CancelPropagationTimeout <= 0 {
		return errors.New("concurrency.cancel_propagation_timeout must be > 0")
	}
	if len(cfg.Concurrency.DropLowPriority.DroppablePriorities) == 0 {
		return errors.New("concurrency.drop_low_priority.droppable_priorities must not be empty")
	}
	for i, priority := range cfg.Concurrency.DropLowPriority.DroppablePriorities {
		if err := validateDropPriority(priority, fmt.Sprintf("concurrency.drop_low_priority.droppable_priorities[%d]", i)); err != nil {
			return err
		}
	}
	for tool, priority := range cfg.Concurrency.DropLowPriority.PriorityByTool {
		if strings.TrimSpace(tool) == "" {
			return errors.New("concurrency.drop_low_priority.priority_by_tool contains empty key")
		}
		if err := validateDropPriority(priority, fmt.Sprintf("concurrency.drop_low_priority.priority_by_tool.%s", tool)); err != nil {
			return err
		}
	}
	for keyword, priority := range cfg.Concurrency.DropLowPriority.PriorityByKeyword {
		if strings.TrimSpace(keyword) == "" {
			return errors.New("concurrency.drop_low_priority.priority_by_keyword contains empty key")
		}
		if err := validateDropPriority(priority, fmt.Sprintf("concurrency.drop_low_priority.priority_by_keyword.%s", keyword)); err != nil {
			return err
		}
	}
	if cfg.Diagnostics.MaxCallRecords <= 0 {
		return errors.New("diagnostics.max_call_records must be > 0")
	}
	if cfg.Diagnostics.MaxRunRecords <= 0 {
		return errors.New("diagnostics.max_run_records must be > 0")
	}
	if cfg.Diagnostics.MaxReloadErrors <= 0 {
		return errors.New("diagnostics.max_reload_errors must be > 0")
	}
	if cfg.Diagnostics.MaxSkillRecords <= 0 {
		return errors.New("diagnostics.max_skill_records must be > 0")
	}
	if cfg.Diagnostics.Cardinality.MaxMapEntries <= 0 {
		return errors.New("diagnostics.cardinality.max_map_entries must be > 0")
	}
	if cfg.Diagnostics.Cardinality.MaxListEntries <= 0 {
		return errors.New("diagnostics.cardinality.max_list_entries must be > 0")
	}
	if cfg.Diagnostics.Cardinality.MaxStringBytes <= 0 {
		return errors.New("diagnostics.cardinality.max_string_bytes must be > 0")
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Diagnostics.Cardinality.OverflowPolicy)) {
	case DiagnosticsCardinalityOverflowTruncateAndRecord, DiagnosticsCardinalityOverflowFailFast:
	default:
		return fmt.Errorf(
			"diagnostics.cardinality.overflow_policy must be one of [%s,%s], got %q",
			DiagnosticsCardinalityOverflowTruncateAndRecord,
			DiagnosticsCardinalityOverflowFailFast,
			cfg.Diagnostics.Cardinality.OverflowPolicy,
		)
	}
	if cfg.Diagnostics.TimelineTrend.LastNRuns <= 0 {
		return errors.New("diagnostics.timeline_trend.last_n_runs must be > 0")
	}
	if cfg.Diagnostics.TimelineTrend.TimeWindow <= 0 {
		return errors.New("diagnostics.timeline_trend.time_window must be > 0")
	}
	if cfg.Diagnostics.ContextStage2ExternalTrend.Window <= 0 {
		return errors.New("diagnostics.context_stage2_external_trend.window must be > 0")
	}
	if cfg.Diagnostics.ContextStage2ExternalTrend.Thresholds.P95LatencyMs <= 0 {
		return errors.New("diagnostics.context_stage2_external_trend.thresholds.p95_latency_ms must be > 0")
	}
	if cfg.Diagnostics.ContextStage2ExternalTrend.Thresholds.ErrorRate < 0 || cfg.Diagnostics.ContextStage2ExternalTrend.Thresholds.ErrorRate > 1 {
		return errors.New("diagnostics.context_stage2_external_trend.thresholds.error_rate must be in [0,1]")
	}
	if cfg.Diagnostics.ContextStage2ExternalTrend.Thresholds.HitRate < 0 || cfg.Diagnostics.ContextStage2ExternalTrend.Thresholds.HitRate > 1 {
		return errors.New("diagnostics.context_stage2_external_trend.thresholds.hit_rate must be in [0,1]")
	}
	if err := validateRuntimeReact(cfg.Runtime.React); err != nil {
		return err
	}
	if err := validateRuntimeRealtime(cfg.Runtime.Realtime); err != nil {
		return err
	}
	if err := validateRuntimeContext(cfg.Runtime.Context); err != nil {
		return err
	}
	if err := validateRuntimeOperationProfiles(cfg.Runtime.OperationProfiles); err != nil {
		return err
	}
	if err := validateRuntimeReadinessAdmission(cfg.Runtime.Readiness.Admission); err != nil {
		return err
	}
	if err := validateRuntimeAdmission(cfg.Runtime.Admission); err != nil {
		return err
	}
	if err := validateRuntimeState(cfg.Runtime.State); err != nil {
		return err
	}
	if err := validateRuntimeSession(cfg.Runtime.Session); err != nil {
		return err
	}
	if err := validateRuntimeHooks(cfg.Runtime.Hooks); err != nil {
		return err
	}
	if err := validateRuntimeToolMiddleware(cfg.Runtime.ToolMiddleware); err != nil {
		return err
	}
	if err := validateRuntimeSkill(cfg.Runtime.Skill); err != nil {
		return err
	}
	if err := validateRuntimeArbitrationVersion(cfg.Runtime.Arbitration.Version); err != nil {
		return err
	}
	if err := validateRuntimePolicy(cfg.Runtime.Policy); err != nil {
		return err
	}
	if err := validateRuntimeObservability(cfg.Runtime.Observability); err != nil {
		return err
	}
	if err := validateRuntimeEval(cfg.Runtime.Eval); err != nil {
		return err
	}
	if err := validateRuntimeDiagnostics(cfg.Runtime.Diagnostics); err != nil {
		return err
	}
	if err := validateRuntimeMemory(cfg.Runtime.Memory); err != nil {
		return err
	}
	if cfg.Adapter.Health.ProbeTimeout <= 0 {
		return errors.New("adapter.health.probe_timeout must be > 0")
	}
	if cfg.Adapter.Health.CacheTTL <= 0 {
		return errors.New("adapter.health.cache_ttl must be > 0")
	}
	if cfg.Adapter.Health.Backoff.Initial <= 0 {
		return errors.New("adapter.health.backoff.initial must be > 0")
	}
	if cfg.Adapter.Health.Backoff.Max < cfg.Adapter.Health.Backoff.Initial {
		return errors.New("adapter.health.backoff.max must be >= adapter.health.backoff.initial")
	}
	if cfg.Adapter.Health.Backoff.Multiplier <= 1 {
		return errors.New("adapter.health.backoff.multiplier must be > 1")
	}
	if cfg.Adapter.Health.Backoff.JitterRatio < 0 || cfg.Adapter.Health.Backoff.JitterRatio > 1 {
		return errors.New("adapter.health.backoff.jitter_ratio must be in [0,1]")
	}
	if cfg.Adapter.Health.Circuit.FailureThreshold <= 0 {
		return errors.New("adapter.health.circuit.failure_threshold must be > 0")
	}
	if cfg.Adapter.Health.Circuit.OpenDuration <= 0 {
		return errors.New("adapter.health.circuit.open_duration must be > 0")
	}
	if cfg.Adapter.Health.Circuit.HalfOpenMaxProbe <= 0 {
		return errors.New("adapter.health.circuit.half_open_max_probe must be > 0")
	}
	if cfg.Adapter.Health.Circuit.HalfOpenSuccessThreshold <= 0 {
		return errors.New("adapter.health.circuit.half_open_success_threshold must be > 0")
	}
	if err := validateAdapterAllowlistConfig(cfg.Adapter.Allowlist); err != nil {
		return err
	}
	if cfg.Reload.Debounce <= 0 {
		return errors.New("reload.debounce must be > 0")
	}
	if cfg.ProviderFallback.DiscoveryTimeout <= 0 {
		return errors.New("provider_fallback.discovery_timeout must be > 0")
	}
	if cfg.ProviderFallback.DiscoveryCacheTTL <= 0 {
		return errors.New("provider_fallback.discovery_cache_ttl must be > 0")
	}
	switch agg := strings.ToLower(strings.TrimSpace(cfg.Composer.Collab.DefaultAggregation)); agg {
	case ComposerCollabAggregationAllSettled, ComposerCollabAggregationFirstSuccess:
	default:
		return fmt.Errorf(
			"composer.collab.default_aggregation must be one of [%s,%s], got %q",
			ComposerCollabAggregationAllSettled,
			ComposerCollabAggregationFirstSuccess,
			cfg.Composer.Collab.DefaultAggregation,
		)
	}
	switch policy := strings.ToLower(strings.TrimSpace(cfg.Composer.Collab.FailurePolicy)); policy {
	case ComposerCollabFailurePolicyFailFast, ComposerCollabFailurePolicyBestEffort:
	default:
		return fmt.Errorf(
			"composer.collab.failure_policy must be one of [%s,%s], got %q",
			ComposerCollabFailurePolicyFailFast,
			ComposerCollabFailurePolicyBestEffort,
			cfg.Composer.Collab.FailurePolicy,
		)
	}
	if cfg.Composer.Collab.Retry.MaxAttempts <= 0 {
		return errors.New("composer.collab.retry.max_attempts must be > 0")
	}
	if cfg.Composer.Collab.Retry.BackoffInitial <= 0 {
		return errors.New("composer.collab.retry.backoff_initial must be > 0")
	}
	if cfg.Composer.Collab.Retry.BackoffMax < cfg.Composer.Collab.Retry.BackoffInitial {
		return errors.New("composer.collab.retry.backoff_max must be >= composer.collab.retry.backoff_initial")
	}
	if cfg.Composer.Collab.Retry.Multiplier <= 1 {
		return errors.New("composer.collab.retry.multiplier must be > 1")
	}
	if cfg.Composer.Collab.Retry.JitterRatio < 0 || cfg.Composer.Collab.Retry.JitterRatio > 1 {
		return errors.New("composer.collab.retry.jitter_ratio must be in [0,1]")
	}
	switch retryOn := strings.ToLower(strings.TrimSpace(cfg.Composer.Collab.Retry.RetryOn)); retryOn {
	case ComposerCollabRetryOnTransportOnly:
	default:
		return fmt.Errorf(
			"composer.collab.retry.retry_on must be one of [%s], got %q",
			ComposerCollabRetryOnTransportOnly,
			cfg.Composer.Collab.Retry.RetryOn,
		)
	}
	switch strategy := strings.ToLower(strings.TrimSpace(cfg.Teams.DefaultStrategy)); strategy {
	case TeamsStrategySerial, TeamsStrategyParallel, TeamsStrategyVote:
	default:
		return fmt.Errorf(
			"teams.default_strategy must be one of [%s,%s,%s], got %q",
			TeamsStrategySerial,
			TeamsStrategyParallel,
			TeamsStrategyVote,
			cfg.Teams.DefaultStrategy,
		)
	}
	if cfg.Teams.TaskTimeout <= 0 {
		return errors.New("teams.task_timeout must be > 0")
	}
	if cfg.Teams.Parallel.MaxWorkers <= 0 {
		return errors.New("teams.parallel.max_workers must be > 0")
	}
	switch tieBreak := strings.ToLower(strings.TrimSpace(cfg.Teams.Vote.TieBreak)); tieBreak {
	case TeamsVoteTieBreakHighestPriority, TeamsVoteTieBreakFirstTaskID:
	default:
		return fmt.Errorf(
			"teams.vote.tie_break must be one of [%s,%s], got %q",
			TeamsVoteTieBreakHighestPriority,
			TeamsVoteTieBreakFirstTaskID,
			cfg.Teams.Vote.TieBreak,
		)
	}
	if cfg.Teams.Remote.Enabled && !cfg.Teams.Enabled {
		return errors.New("teams.remote.enabled requires teams.enabled=true")
	}
	switch mode := strings.ToLower(strings.TrimSpace(cfg.Workflow.PlannerValidationMode)); mode {
	case WorkflowValidationModeStrict, WorkflowValidationModeWarn:
	default:
		return fmt.Errorf(
			"workflow.planner_validation_mode must be one of [%s,%s], got %q",
			WorkflowValidationModeStrict,
			WorkflowValidationModeWarn,
			cfg.Workflow.PlannerValidationMode,
		)
	}
	if cfg.Workflow.DefaultStepTimeout <= 0 {
		return errors.New("workflow.default_step_timeout must be > 0")
	}
	switch backend := strings.ToLower(strings.TrimSpace(cfg.Workflow.CheckpointBackend)); backend {
	case WorkflowCheckpointMemory:
	case WorkflowCheckpointFile:
		if strings.TrimSpace(cfg.Workflow.CheckpointPath) == "" {
			return errors.New("workflow.checkpoint_path is required when workflow.checkpoint_backend=file")
		}
	default:
		return fmt.Errorf(
			"workflow.checkpoint_backend must be one of [%s,%s], got %q",
			WorkflowCheckpointMemory,
			WorkflowCheckpointFile,
			cfg.Workflow.CheckpointBackend,
		)
	}
	if cfg.Workflow.Remote.Enabled && !cfg.Workflow.Enabled {
		return errors.New("workflow.remote.enabled requires workflow.enabled=true")
	}
	if cfg.Workflow.Remote.DefaultRetryMaxAttempts < 0 {
		return errors.New("workflow.remote.default_retry_max_attempts must be >= 0")
	}
	if cfg.A2A.ClientTimeout <= 0 {
		return errors.New("a2a.client_timeout must be > 0")
	}
	switch mode := strings.ToLower(strings.TrimSpace(cfg.A2A.Delivery.Mode)); mode {
	case A2ADeliveryModeCallback, A2ADeliveryModeSSE:
	default:
		return fmt.Errorf(
			"a2a.delivery.mode must be one of [%s,%s], got %q",
			A2ADeliveryModeCallback,
			A2ADeliveryModeSSE,
			cfg.A2A.Delivery.Mode,
		)
	}
	switch fallback := strings.ToLower(strings.TrimSpace(cfg.A2A.Delivery.FallbackMode)); fallback {
	case A2ADeliveryModeCallback, A2ADeliveryModeSSE:
	default:
		return fmt.Errorf(
			"a2a.delivery.fallback_mode must be one of [%s,%s], got %q",
			A2ADeliveryModeCallback,
			A2ADeliveryModeSSE,
			cfg.A2A.Delivery.FallbackMode,
		)
	}
	if cfg.A2A.Delivery.CallbackRetry.MaxAttempts <= 0 {
		return errors.New("a2a.delivery.callback_retry.max_attempts must be > 0")
	}
	if cfg.A2A.Delivery.CallbackRetry.Backoff < 0 {
		return errors.New("a2a.delivery.callback_retry.backoff must be >= 0")
	}
	if cfg.A2A.Delivery.SSEReconnect.MaxAttempts <= 0 {
		return errors.New("a2a.delivery.sse_reconnect.max_attempts must be > 0")
	}
	if cfg.A2A.Delivery.SSEReconnect.Backoff < 0 {
		return errors.New("a2a.delivery.sse_reconnect.backoff must be >= 0")
	}
	switch mode := strings.ToLower(strings.TrimSpace(cfg.A2A.Card.VersionPolicy.Mode)); mode {
	case A2ACardVersionPolicyStrictMajor:
	default:
		return fmt.Errorf(
			"a2a.card.version_policy.mode must be one of [%s], got %q",
			A2ACardVersionPolicyStrictMajor,
			cfg.A2A.Card.VersionPolicy.Mode,
		)
	}
	if cfg.A2A.Card.VersionPolicy.MinSupportedMinor < 0 {
		return errors.New("a2a.card.version_policy.min_supported_minor must be >= 0")
	}
	if cfg.A2A.CapabilityDiscovery.MaxCandidates <= 0 {
		return errors.New("a2a.capability_discovery.max_candidates must be > 0")
	}
	switch sink := strings.ToLower(strings.TrimSpace(cfg.A2A.AsyncReporting.Sink)); sink {
	case A2AAsyncReportingSinkCallback, A2AAsyncReportingSinkChannel:
	default:
		return fmt.Errorf(
			"a2a.async_reporting.sink must be one of [%s,%s], got %q",
			A2AAsyncReportingSinkCallback,
			A2AAsyncReportingSinkChannel,
			cfg.A2A.AsyncReporting.Sink,
		)
	}
	if cfg.A2A.AsyncReporting.Retry.MaxAttempts <= 0 {
		return errors.New("a2a.async_reporting.retry.max_attempts must be > 0")
	}
	if cfg.A2A.AsyncReporting.Retry.BackoffInitial < 0 {
		return errors.New("a2a.async_reporting.retry.backoff_initial must be >= 0")
	}
	if cfg.A2A.AsyncReporting.Retry.BackoffMax < cfg.A2A.AsyncReporting.Retry.BackoffInitial {
		return errors.New("a2a.async_reporting.retry.backoff_max must be >= a2a.async_reporting.retry.backoff_initial")
	}
	if err := ValidateRuntimeCoordinationConfig(cfg.Runtime.Coordination); err != nil {
		return err
	}
	switch backend := strings.ToLower(strings.TrimSpace(cfg.Mailbox.Backend)); backend {
	case MailboxBackendMemory:
	case MailboxBackendFile:
		if strings.TrimSpace(cfg.Mailbox.Path) == "" {
			return errors.New("mailbox.path is required when mailbox.backend=file")
		}
	case MailboxBackendRedis:
		if strings.ToLower(strings.TrimSpace(cfg.Runtime.Coordination.MailboxBackend)) != MailboxBackendRedis {
			return errors.New("mailbox.backend=redis requires runtime.coordination.mailbox_backend=redis with runtime.coordination.backend=redis")
		}
	default:
		return fmt.Errorf(
			"mailbox.backend must be one of [%s,%s,%s], got %q",
			MailboxBackendMemory,
			MailboxBackendFile,
			MailboxBackendRedis,
			cfg.Mailbox.Backend,
		)
	}
	if cfg.Mailbox.Persistence.Debounce < 0 {
		return errors.New("mailbox.persistence.debounce must be >= 0")
	}
	if cfg.Mailbox.Persistence.BatchSize <= 0 {
		return errors.New("mailbox.persistence.batch_size must be > 0")
	}
	if cfg.Mailbox.Retry.MaxAttempts <= 0 {
		return errors.New("mailbox.retry.max_attempts must be > 0")
	}
	if cfg.Mailbox.Retry.BackoffInitial < 0 {
		return errors.New("mailbox.retry.backoff_initial must be >= 0")
	}
	if cfg.Mailbox.Retry.BackoffMax < cfg.Mailbox.Retry.BackoffInitial {
		return errors.New("mailbox.retry.backoff_max must be >= mailbox.retry.backoff_initial")
	}
	if cfg.Mailbox.Retry.JitterRatio < 0 || cfg.Mailbox.Retry.JitterRatio > 1 {
		return errors.New("mailbox.retry.jitter_ratio must be in [0,1]")
	}
	if cfg.Mailbox.TTL < 0 {
		return errors.New("mailbox.ttl must be >= 0")
	}
	if cfg.Mailbox.Query.PageSizeDefault <= 0 {
		return errors.New("mailbox.query.page_size_default must be > 0")
	}
	if cfg.Mailbox.Query.PageSizeMax <= 0 {
		return errors.New("mailbox.query.page_size_max must be > 0")
	}
	if cfg.Mailbox.Query.PageSizeDefault > cfg.Mailbox.Query.PageSizeMax {
		return errors.New("mailbox.query.page_size_default must be <= mailbox.query.page_size_max")
	}
	if cfg.Mailbox.Query.PageSizeMax > 200 {
		return errors.New("mailbox.query.page_size_max must be <= 200")
	}
	if cfg.Mailbox.Worker.PollInterval <= 0 {
		return errors.New("mailbox.worker.poll_interval must be > 0")
	}
	if cfg.Mailbox.Worker.InflightTimeout <= 0 {
		return errors.New("mailbox.worker.inflight_timeout must be > 0")
	}
	if cfg.Mailbox.Worker.HeartbeatInterval <= 0 {
		return errors.New("mailbox.worker.heartbeat_interval must be > 0")
	}
	if cfg.Mailbox.Worker.HeartbeatInterval >= cfg.Mailbox.Worker.InflightTimeout {
		return errors.New("mailbox.worker.heartbeat_interval must be < mailbox.worker.inflight_timeout")
	}
	switch policy := strings.ToLower(strings.TrimSpace(cfg.Mailbox.Worker.HandlerErrorPolicy)); policy {
	case MailboxWorkerHandlerErrorRequeue, MailboxWorkerHandlerErrorNack:
	default:
		return fmt.Errorf(
			"mailbox.worker.handler_error_policy must be one of [%s,%s], got %q",
			MailboxWorkerHandlerErrorRequeue,
			MailboxWorkerHandlerErrorNack,
			cfg.Mailbox.Worker.HandlerErrorPolicy,
		)
	}
	switch policy := strings.ToLower(strings.TrimSpace(cfg.Mailbox.Worker.PanicPolicy)); policy {
	case MailboxWorkerPanicPolicyFollow:
	default:
		return fmt.Errorf(
			"mailbox.worker.panic_policy must be %q, got %q",
			MailboxWorkerPanicPolicyFollow,
			cfg.Mailbox.Worker.PanicPolicy,
		)
	}
	switch backend := strings.ToLower(strings.TrimSpace(cfg.Scheduler.Backend)); backend {
	case SchedulerBackendMemory:
	case SchedulerBackendFile:
		if strings.TrimSpace(cfg.Scheduler.Path) == "" {
			return errors.New("scheduler.path is required when scheduler.backend=file")
		}
	default:
		return fmt.Errorf(
			"scheduler.backend must be one of [%s,%s], got %q",
			SchedulerBackendMemory,
			SchedulerBackendFile,
			cfg.Scheduler.Backend,
		)
	}
	if cfg.Scheduler.Persistence.Debounce < 0 {
		return errors.New("scheduler.persistence.debounce must be >= 0")
	}
	if cfg.Scheduler.Persistence.BatchSize <= 0 {
		return errors.New("scheduler.persistence.batch_size must be > 0")
	}
	if cfg.Scheduler.LeaseTimeout <= 0 {
		return errors.New("scheduler.lease_timeout must be > 0")
	}
	if cfg.Scheduler.HeartbeatInterval <= 0 {
		return errors.New("scheduler.heartbeat_interval must be > 0")
	}
	if cfg.Scheduler.HeartbeatInterval >= cfg.Scheduler.LeaseTimeout {
		return errors.New("scheduler.heartbeat_interval must be < scheduler.lease_timeout")
	}
	if cfg.Scheduler.QueueLimit <= 0 {
		return errors.New("scheduler.queue_limit must be > 0")
	}
	if cfg.Scheduler.RetryMaxAttempts <= 0 {
		return errors.New("scheduler.retry_max_attempts must be > 0")
	}
	if cfg.Scheduler.TaskBoard.Control.MaxManualRetryPerTask <= 0 {
		return errors.New("scheduler.task_board.control.max_manual_retry_per_task must be > 0")
	}
	switch mode := strings.ToLower(strings.TrimSpace(cfg.Scheduler.QoS.Mode)); mode {
	case SchedulerQoSModeFIFO, SchedulerQoSModePrio:
	default:
		return fmt.Errorf(
			"scheduler.qos.mode must be one of [%s,%s], got %q",
			SchedulerQoSModeFIFO,
			SchedulerQoSModePrio,
			cfg.Scheduler.QoS.Mode,
		)
	}
	if cfg.Scheduler.QoS.Fairness.MaxConsecutiveClaimsPerPriority <= 0 {
		return errors.New("scheduler.qos.fairness.max_consecutive_claims_per_priority must be > 0")
	}
	if cfg.Scheduler.Retry.Backoff.Enabled {
		if cfg.Scheduler.Retry.Backoff.Initial <= 0 {
			return errors.New("scheduler.retry.backoff.initial must be > 0 when enabled")
		}
		if cfg.Scheduler.Retry.Backoff.Max <= 0 {
			return errors.New("scheduler.retry.backoff.max must be > 0 when enabled")
		}
		if cfg.Scheduler.Retry.Backoff.Max < cfg.Scheduler.Retry.Backoff.Initial {
			return errors.New("scheduler.retry.backoff.max must be >= scheduler.retry.backoff.initial")
		}
		if cfg.Scheduler.Retry.Backoff.Multiplier < 1 {
			return errors.New("scheduler.retry.backoff.multiplier must be >= 1")
		}
		if cfg.Scheduler.Retry.Backoff.JitterRatio < 0 || cfg.Scheduler.Retry.Backoff.JitterRatio > 1 {
			return errors.New("scheduler.retry.backoff.jitter_ratio must be in [0,1]")
		}
	}
	if cfg.Scheduler.AsyncAwait.ReportTimeout <= 0 {
		return errors.New("scheduler.async_await.report_timeout must be > 0")
	}
	switch policy := strings.ToLower(strings.TrimSpace(cfg.Scheduler.AsyncAwait.LateReportPolicy)); policy {
	case AsyncLateReportPolicyDropAndRecord:
	default:
		return fmt.Errorf(
			"scheduler.async_await.late_report_policy must be one of [%s], got %q",
			AsyncLateReportPolicyDropAndRecord,
			cfg.Scheduler.AsyncAwait.LateReportPolicy,
		)
	}
	switch terminal := strings.ToLower(strings.TrimSpace(cfg.Scheduler.AsyncAwait.TimeoutTerminal)); terminal {
	case AsyncTimeoutTerminalFailed, AsyncTimeoutTerminalDeadLetter:
	default:
		return fmt.Errorf(
			"scheduler.async_await.timeout_terminal must be one of [%s,%s], got %q",
			AsyncTimeoutTerminalFailed,
			AsyncTimeoutTerminalDeadLetter,
			cfg.Scheduler.AsyncAwait.TimeoutTerminal,
		)
	}
	if cfg.Scheduler.AsyncAwait.Reconcile.Interval <= 0 {
		return errors.New("scheduler.async_await.reconcile.interval must be > 0")
	}
	if cfg.Scheduler.AsyncAwait.Reconcile.BatchSize <= 0 {
		return errors.New("scheduler.async_await.reconcile.batch_size must be > 0")
	}
	if cfg.Scheduler.AsyncAwait.Reconcile.JitterRatio < 0 || cfg.Scheduler.AsyncAwait.Reconcile.JitterRatio > 1 {
		return errors.New("scheduler.async_await.reconcile.jitter_ratio must be in [0,1]")
	}
	switch policy := strings.ToLower(strings.TrimSpace(cfg.Scheduler.AsyncAwait.Reconcile.NotFoundPolicy)); policy {
	case AsyncReconcileNotFoundKeepTimeout:
	default:
		return fmt.Errorf(
			"scheduler.async_await.reconcile.not_found_policy must be one of [%s], got %q",
			AsyncReconcileNotFoundKeepTimeout,
			cfg.Scheduler.AsyncAwait.Reconcile.NotFoundPolicy,
		)
	}
	switch backend := strings.ToLower(strings.TrimSpace(cfg.Recovery.Backend)); backend {
	case RecoveryBackendMemory:
	case RecoveryBackendFile:
		if strings.TrimSpace(cfg.Recovery.Path) == "" {
			return errors.New("recovery.path is required when recovery.backend=file")
		}
	default:
		return fmt.Errorf(
			"recovery.backend must be one of [%s,%s], got %q",
			RecoveryBackendMemory,
			RecoveryBackendFile,
			cfg.Recovery.Backend,
		)
	}
	if cfg.Recovery.Persistence.Debounce < 0 {
		return errors.New("recovery.persistence.debounce must be >= 0")
	}
	if cfg.Recovery.Persistence.BatchSize <= 0 {
		return errors.New("recovery.persistence.batch_size must be > 0")
	}
	switch policy := strings.ToLower(strings.TrimSpace(cfg.Recovery.ConflictPolicy)); policy {
	case RecoveryConflictPolicyFailFast:
	default:
		return fmt.Errorf(
			"recovery.conflict_policy must be one of [%s], got %q",
			RecoveryConflictPolicyFailFast,
			cfg.Recovery.ConflictPolicy,
		)
	}
	switch policy := strings.ToLower(strings.TrimSpace(cfg.Recovery.ResumeBoundary)); policy {
	case RecoveryResumeBoundaryNextAttemptOnly:
	default:
		return fmt.Errorf(
			"recovery.resume_boundary must be one of [%s], got %q",
			RecoveryResumeBoundaryNextAttemptOnly,
			cfg.Recovery.ResumeBoundary,
		)
	}
	switch policy := strings.ToLower(strings.TrimSpace(cfg.Recovery.InflightPolicy)); policy {
	case RecoveryInflightPolicyNoRewind:
	default:
		return fmt.Errorf(
			"recovery.inflight_policy must be one of [%s], got %q",
			RecoveryInflightPolicyNoRewind,
			cfg.Recovery.InflightPolicy,
		)
	}
	switch policy := strings.ToLower(strings.TrimSpace(cfg.Recovery.TimeoutReentryPolicy)); policy {
	case RecoveryTimeoutReentryPolicySingleReentryFail:
	default:
		return fmt.Errorf(
			"recovery.timeout_reentry_policy must be one of [%s], got %q",
			RecoveryTimeoutReentryPolicySingleReentryFail,
			cfg.Recovery.TimeoutReentryPolicy,
		)
	}
	if cfg.Recovery.TimeoutReentryMaxPerTask != 1 {
		return errors.New("recovery.timeout_reentry_max_per_task must be 1")
	}
	if cfg.Subagent.MaxDepth <= 0 {
		return errors.New("subagent.max_depth must be > 0")
	}
	if cfg.Subagent.MaxActiveChildren <= 0 {
		return errors.New("subagent.max_active_children must be > 0")
	}
	if cfg.Subagent.ChildTimeoutBudget <= 0 {
		return errors.New("subagent.child_timeout_budget must be > 0")
	}
	scoring := cfg.Skill.TriggerScoring
	switch strategy := strings.ToLower(strings.TrimSpace(scoring.Strategy)); strategy {
	case SkillTriggerScoringStrategyLexicalWeightedKeywords, SkillTriggerScoringStrategyLexicalPlusEmbedding:
	default:
		return fmt.Errorf(
			"skill.trigger_scoring.strategy must be one of [%s,%s], got %q",
			SkillTriggerScoringStrategyLexicalWeightedKeywords,
			SkillTriggerScoringStrategyLexicalPlusEmbedding,
			scoring.Strategy,
		)
	}
	if scoring.ConfidenceThreshold < 0 || scoring.ConfidenceThreshold > 1 {
		return errors.New("skill.trigger_scoring.confidence_threshold must be in [0,1]")
	}
	switch tieBreak := strings.ToLower(strings.TrimSpace(scoring.TieBreak)); tieBreak {
	case SkillTriggerScoringTieBreakHighestPriority, SkillTriggerScoringTieBreakFirstRegistered:
	default:
		return fmt.Errorf("skill.trigger_scoring.tie_break must be one of [%s,%s], got %q", SkillTriggerScoringTieBreakHighestPriority, SkillTriggerScoringTieBreakFirstRegistered, scoring.TieBreak)
	}
	if len(scoring.KeywordWeights) == 0 {
		return errors.New("skill.trigger_scoring.keyword_weights must not be empty")
	}
	switch mode := strings.ToLower(strings.TrimSpace(scoring.Lexical.TokenizerMode)); mode {
	case SkillTriggerScoringTokenizerMixedCJKEN:
	default:
		return fmt.Errorf("skill.trigger_scoring.lexical.tokenizer_mode must be one of [%s], got %q", SkillTriggerScoringTokenizerMixedCJKEN, scoring.Lexical.TokenizerMode)
	}
	if scoring.MaxSemanticCandidates <= 0 {
		return errors.New("skill.trigger_scoring.max_semantic_candidates must be > 0")
	}
	switch mode := strings.ToLower(strings.TrimSpace(scoring.Budget.Mode)); mode {
	case SkillTriggerScoringBudgetModeFixed, SkillTriggerScoringBudgetModeAdaptive:
	default:
		return fmt.Errorf(
			"skill.trigger_scoring.budget.mode must be one of [%s,%s], got %q",
			SkillTriggerScoringBudgetModeFixed,
			SkillTriggerScoringBudgetModeAdaptive,
			scoring.Budget.Mode,
		)
	}
	if scoring.Budget.Adaptive.MinK <= 0 {
		return errors.New("skill.trigger_scoring.budget.adaptive.min_k must be > 0")
	}
	if scoring.Budget.Adaptive.MaxK < scoring.Budget.Adaptive.MinK {
		return errors.New("skill.trigger_scoring.budget.adaptive.max_k must be >= min_k")
	}
	if scoring.Budget.Adaptive.MaxK > scoring.MaxSemanticCandidates {
		return errors.New("skill.trigger_scoring.budget.adaptive.max_k must be <= max_semantic_candidates")
	}
	if scoring.Budget.Adaptive.MinScoreMargin < 0 || scoring.Budget.Adaptive.MinScoreMargin > 1 {
		return errors.New("skill.trigger_scoring.budget.adaptive.min_score_margin must be in [0,1]")
	}
	for keyword, weight := range scoring.KeywordWeights {
		k := strings.TrimSpace(strings.ToLower(keyword))
		if k == "" {
			return errors.New("skill.trigger_scoring.keyword_weights contains empty key")
		}
		if weight <= 0 {
			return fmt.Errorf("skill.trigger_scoring.keyword_weights.%s must be > 0", k)
		}
	}
	if err := validateSkillTriggerEmbeddingConfig(scoring, "skill.trigger_scoring.embedding"); err != nil {
		return err
	}
	if cfg.ProviderFallback.Enabled {
		if len(cfg.ProviderFallback.Providers) == 0 {
			return errors.New("provider_fallback.providers must not be empty when enabled")
		}
		seen := map[string]struct{}{}
		for i, provider := range cfg.ProviderFallback.Providers {
			name := strings.ToLower(strings.TrimSpace(provider))
			if name == "" {
				return fmt.Errorf("provider_fallback.providers[%d] must not be empty", i)
			}
			if _, ok := seen[name]; ok {
				return fmt.Errorf("provider_fallback.providers[%d]=%q is duplicated", i, name)
			}
			seen[name] = struct{}{}
			cfg.ProviderFallback.Providers[i] = name
		}
	}
	if cfg.ActionGate.Enabled {
		policy := strings.ToLower(strings.TrimSpace(cfg.ActionGate.Policy))
		if err := validateActionGatePolicy(policy, "action_gate.policy"); err != nil {
			return err
		}
		if cfg.ActionGate.Timeout <= 0 {
			return errors.New("action_gate.timeout must be > 0")
		}
		for i, name := range cfg.ActionGate.ToolNames {
			if strings.TrimSpace(name) == "" {
				return fmt.Errorf("action_gate.tool_names[%d] must not be empty", i)
			}
		}
		for i, keyword := range cfg.ActionGate.Keywords {
			if strings.TrimSpace(keyword) == "" {
				return fmt.Errorf("action_gate.keywords[%d] must not be empty", i)
			}
		}
		for tool, decision := range cfg.ActionGate.DecisionByTool {
			if strings.TrimSpace(tool) == "" {
				return errors.New("action_gate.decision_by_tool contains empty key")
			}
			if err := validateActionGatePolicy(decision, fmt.Sprintf("action_gate.decision_by_tool.%s", tool)); err != nil {
				return err
			}
		}
		for keyword, decision := range cfg.ActionGate.DecisionByWord {
			if strings.TrimSpace(keyword) == "" {
				return errors.New("action_gate.decision_by_keyword contains empty key")
			}
			if err := validateActionGatePolicy(decision, fmt.Sprintf("action_gate.decision_by_keyword.%s", keyword)); err != nil {
				return err
			}
		}
		seenRuleID := map[string]struct{}{}
		for i, rule := range cfg.ActionGate.ParameterRules {
			if strings.TrimSpace(rule.ID) == "" {
				return fmt.Errorf("action_gate.parameter_rules[%d].id must not be empty", i)
			}
			ruleID := strings.ToLower(strings.TrimSpace(rule.ID))
			if _, ok := seenRuleID[ruleID]; ok {
				return fmt.Errorf("action_gate.parameter_rules[%d].id=%q is duplicated", i, rule.ID)
			}
			seenRuleID[ruleID] = struct{}{}
			for j, tool := range rule.ToolNames {
				if strings.TrimSpace(tool) == "" {
					return fmt.Errorf("action_gate.parameter_rules[%d].tool_names[%d] must not be empty", i, j)
				}
			}
			if strings.TrimSpace(string(rule.Action)) != "" {
				if err := validateActionGatePolicy(strings.TrimSpace(string(rule.Action)), fmt.Sprintf("action_gate.parameter_rules[%d].action", i)); err != nil {
					return err
				}
			}
			if err := validateActionGateRuleCondition(rule.Condition, fmt.Sprintf("action_gate.parameter_rules[%d].condition", i)); err != nil {
				return err
			}
		}
	}
	if cfg.Clarification.Enabled {
		if cfg.Clarification.Timeout <= 0 {
			return errors.New("clarification.timeout must be > 0")
		}
		policy := strings.ToLower(strings.TrimSpace(cfg.Clarification.TimeoutPolicy))
		if policy != ClarificationTimeoutPolicyCancelByUser {
			return fmt.Errorf("clarification.timeout_policy must be %q, got %q", ClarificationTimeoutPolicyCancelByUser, cfg.Clarification.TimeoutPolicy)
		}
	}
	if cfg.ContextAssembler.Enabled {
		if strings.TrimSpace(cfg.ContextAssembler.JournalPath) == "" {
			return errors.New("context_assembler.journal_path is required when enabled")
		}
		if strings.TrimSpace(cfg.ContextAssembler.PrefixVersion) == "" {
			return errors.New("context_assembler.prefix_version is required when enabled")
		}
		backend := strings.ToLower(strings.TrimSpace(cfg.ContextAssembler.Storage.Backend))
		if backend == "" {
			backend = "file"
		}
		switch backend {
		case "file", "db":
		default:
			return fmt.Errorf("context_assembler.storage.backend must be one of [file,db], got %q", cfg.ContextAssembler.Storage.Backend)
		}
		cfg.ContextAssembler.Storage.Backend = backend
		if backend == "file" && cfg.ContextAssembler.Storage.File.BatchFlushSize <= 0 {
			return errors.New("context_assembler.storage.file.batch_flush_size must be > 0")
		}
		if err := validateContextAssemblerCacheConfig(cfg.ContextAssembler.Cache); err != nil {
			return err
		}
		if err := validateContextAssemblerPreCompactionConfig(cfg.ContextAssembler.PreCompaction); err != nil {
			return err
		}
		if cfg.ContextAssembler.CA2.Enabled {
			mode := strings.ToLower(strings.TrimSpace(cfg.ContextAssembler.CA2.RoutingMode))
			switch mode {
			case "rules", "agentic":
			default:
				return fmt.Errorf("context_assembler.ca2.routing_mode must be one of [rules,agentic], got %q", cfg.ContextAssembler.CA2.RoutingMode)
			}
			cfg.ContextAssembler.CA2.RoutingMode = mode
			if cfg.ContextAssembler.CA2.Agentic.DecisionTimeout <= 0 {
				return errors.New("context_assembler.ca2.agentic.decision_timeout must be > 0")
			}
			agenticPolicy := strings.ToLower(strings.TrimSpace(cfg.ContextAssembler.CA2.Agentic.FailurePolicy))
			if agenticPolicy == "" {
				agenticPolicy = ContextCA2AgenticFailurePolicyBestEffortRules
			}
			if err := validateCA2AgenticFailurePolicy(agenticPolicy, "context_assembler.ca2.agentic.failure_policy"); err != nil {
				return err
			}
			cfg.ContextAssembler.CA2.Agentic.FailurePolicy = agenticPolicy

			stage1Policy := strings.ToLower(strings.TrimSpace(cfg.ContextAssembler.CA2.StagePolicy.Stage1))
			if err := validateStagePolicy(stage1Policy, "context_assembler.ca2.stage_policy.stage1"); err != nil {
				return err
			}
			cfg.ContextAssembler.CA2.StagePolicy.Stage1 = stage1Policy
			stage2Policy := strings.ToLower(strings.TrimSpace(cfg.ContextAssembler.CA2.StagePolicy.Stage2))
			if err := validateStagePolicy(stage2Policy, "context_assembler.ca2.stage_policy.stage2"); err != nil {
				return err
			}
			cfg.ContextAssembler.CA2.StagePolicy.Stage2 = stage2Policy
			if cfg.ContextAssembler.CA2.Timeout.Stage1 <= 0 {
				return errors.New("context_assembler.ca2.timeout.stage1 must be > 0")
			}
			if cfg.ContextAssembler.CA2.Timeout.Stage2 <= 0 {
				return errors.New("context_assembler.ca2.timeout.stage2 must be > 0")
			}
			provider := strings.ToLower(strings.TrimSpace(cfg.ContextAssembler.CA2.Stage2.Provider))
			switch provider {
			case ContextStage2ProviderFile, ContextStage2ProviderHTTP, ContextStage2ProviderRAG, ContextStage2ProviderDB, ContextStage2ProviderElasticsearch, ContextStage2ProviderMemory:
			default:
				return fmt.Errorf("context_assembler.ca2.stage2.provider must be one of [file,http,rag,db,elasticsearch,memory], got %q", cfg.ContextAssembler.CA2.Stage2.Provider)
			}
			cfg.ContextAssembler.CA2.Stage2.Provider = provider
			if provider == ContextStage2ProviderFile && strings.TrimSpace(cfg.ContextAssembler.CA2.Stage2.FilePath) == "" {
				return errors.New("context_assembler.ca2.stage2.file_path is required when provider=file")
			}
			if provider != ContextStage2ProviderFile && provider != ContextStage2ProviderMemory {
				precheck := PrecheckStage2External(provider, cfg.ContextAssembler.CA2.Stage2.External)
				if err := precheck.FirstError(); err != nil {
					return err
				}
			}
			if cfg.ContextAssembler.CA2.Routing.MinInputChars < 0 {
				return errors.New("context_assembler.ca2.routing.min_input_chars must be >= 0")
			}
			if cfg.ContextAssembler.CA2.TailRecap.MaxItems <= 0 {
				return errors.New("context_assembler.ca2.tail_recap.max_items must be > 0")
			}
			if cfg.ContextAssembler.CA2.TailRecap.MaxFieldChars <= 0 {
				return errors.New("context_assembler.ca2.tail_recap.max_field_chars must be > 0")
			}
		}
		if cfg.ContextAssembler.CA3.Enabled {
			if err := validateCA3Config(cfg.ContextAssembler.CA3); err != nil {
				return err
			}
		}
	}
	scanMode := strings.ToLower(strings.TrimSpace(cfg.Security.Scan.Mode))
	switch scanMode {
	case SecurityScanModeStrict, SecurityScanModeWarn:
	default:
		return fmt.Errorf("security.scan.mode must be one of [strict,warn], got %q", cfg.Security.Scan.Mode)
	}
	redactionStrategy := strings.ToLower(strings.TrimSpace(cfg.Security.Redaction.Strategy))
	switch redactionStrategy {
	case SecurityRedactionKeyword:
	default:
		return fmt.Errorf("security.redaction.strategy must be one of [keyword], got %q", cfg.Security.Redaction.Strategy)
	}
	if cfg.Security.Redaction.Enabled && len(normalizeKeywords(cfg.Security.Redaction.Keywords)) == 0 {
		return errors.New("security.redaction.keywords must not be empty when security.redaction.enabled=true")
	}
	if err := validateSecurityToolGovernance(cfg.Security.ToolGovernance); err != nil {
		return err
	}
	if err := validateSecurityModelIOFiltering(cfg.Security.ModelIOFiltering); err != nil {
		return err
	}
	if err := validateSecuritySandboxConfig(cfg.Security.Sandbox); err != nil {
		return err
	}
	return validateSecurityEventConfig(cfg.Security.SecurityEvent)
}

func validateStagePolicy(v, field string) error {
	switch v {
	case "fail_fast", "best_effort":
		return nil
	default:
		return fmt.Errorf("%s must be one of [fail_fast,best_effort]", field)
	}
}

func validateCA2AgenticFailurePolicy(v, field string) error {
	switch v {
	case ContextCA2AgenticFailurePolicyBestEffortRules:
		return nil
	default:
		return fmt.Errorf("%s must be one of [%s]", field, ContextCA2AgenticFailurePolicyBestEffortRules)
	}
}

func validateContextAssemblerPreCompactionConfig(cfg ContextAssemblerPreCompactionConfig) error {
	if !cfg.Enabled {
		return nil
	}
	if cfg.ToolResultMaxRunes <= 0 {
		return errors.New("context_assembler.pre_compaction.tool_result_max_runes must be > 0")
	}
	if cfg.ToolResultHeadRunes < 0 || cfg.ToolResultHeadRunes >= cfg.ToolResultMaxRunes {
		return errors.New("context_assembler.pre_compaction.tool_result_head_runes must be in [0,tool_result_max_runes)")
	}
	if cfg.KeepRecentToolResults < 0 {
		return errors.New("context_assembler.pre_compaction.keep_recent_tool_results must be >= 0")
	}
	return nil
}

func validateContextAssemblerCacheConfig(cfg ContextAssemblerCacheConfig) error {
	if cfg.PrefixCacheTTL < 0 {
		return errors.New("context_assembler.cache.prefix_cache_ttl must be >= 0")
	}
	if cfg.CA3StateTTL < 0 {
		return errors.New("context_assembler.cache.ca3_state_ttl must be >= 0")
	}
	if cfg.PrefixCacheMaxSize < 0 {
		return errors.New("context_assembler.cache.prefix_cache_max_size must be >= 0")
	}
	if cfg.CA3StateMaxSize < 0 {
		return errors.New("context_assembler.cache.ca3_state_max_size must be >= 0")
	}
	return nil
}

func validateSkillTriggerEmbeddingConfig(scoring SkillTriggerScoringConfig, field string) error {
	embedding := scoring.Embedding
	if embedding.Timeout <= 0 {
		return fmt.Errorf("%s.timeout must be > 0", field)
	}
	metric := strings.ToLower(strings.TrimSpace(embedding.SimilarityMetric))
	if metric == "" {
		metric = SkillTriggerScoringSimilarityCosine
	}
	if metric != SkillTriggerScoringSimilarityCosine {
		return fmt.Errorf("%s.similarity_metric must be %s, got %q", field, SkillTriggerScoringSimilarityCosine, embedding.SimilarityMetric)
	}
	if embedding.LexicalWeight < 0 || embedding.LexicalWeight > 1 {
		return fmt.Errorf("%s.lexical_weight must be in [0,1]", field)
	}
	if embedding.EmbeddingWeight < 0 || embedding.EmbeddingWeight > 1 {
		return fmt.Errorf("%s.embedding_weight must be in [0,1]", field)
	}
	if (embedding.LexicalWeight + embedding.EmbeddingWeight) <= 0 {
		return fmt.Errorf("%s.lexical_weight + %s.embedding_weight must be > 0", field, field)
	}
	strategy := strings.ToLower(strings.TrimSpace(scoring.Strategy))
	if strategy == SkillTriggerScoringStrategyLexicalPlusEmbedding && !embedding.Enabled {
		return fmt.Errorf("%s.enabled must be true when skill.trigger_scoring.strategy=%s", field, SkillTriggerScoringStrategyLexicalPlusEmbedding)
	}
	if !embedding.Enabled {
		return nil
	}
	provider := strings.ToLower(strings.TrimSpace(embedding.Provider))
	switch provider {
	case "openai", "gemini", "anthropic":
	default:
		return fmt.Errorf("%s.provider must be one of [openai,gemini,anthropic], got %q", field, embedding.Provider)
	}
	if strings.TrimSpace(embedding.Model) == "" {
		return fmt.Errorf("%s.model must not be empty when %s.enabled=true", field, field)
	}
	return nil
}

func validateBackpressure(v types.BackpressureMode, field string) error {
	switch v {
	case types.BackpressureBlock, types.BackpressureReject, types.BackpressureDropLowPriority:
		return nil
	default:
		return fmt.Errorf("%s must be one of [block,reject,drop_low_priority]", field)
	}
}

func validateMCPBackpressure(v types.BackpressureMode, field string) error {
	switch v {
	case types.BackpressureBlock, types.BackpressureReject:
		return nil
	default:
		return fmt.Errorf("%s must be one of [block,reject]", field)
	}
}

func validateDropPriority(v, field string) error {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case DropPriorityLow, DropPriorityNormal, DropPriorityHigh:
		return nil
	default:
		return fmt.Errorf("%s must be one of [low,normal,high], got %q", field, v)
	}
}

func validateActionGatePolicy(v, field string) error {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case ActionGatePolicyAllow, ActionGatePolicyRequireConfirm, ActionGatePolicyDeny:
		return nil
	default:
		return fmt.Errorf("%s must be one of [allow,require_confirm,deny]", field)
	}
}

func validateSecurityToolGovernance(cfg SecurityToolGovernanceConfig) error {
	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))
	if mode == "" {
		mode = SecurityGovernanceModeEnforce
	}
	switch mode {
	case SecurityGovernanceModeEnforce:
	default:
		return fmt.Errorf("security.tool_governance.mode must be one of [%s], got %q", SecurityGovernanceModeEnforce, cfg.Mode)
	}
	if err := validateSecurityPolicyValue(cfg.Permission.Default, "security.tool_governance.permission.default", []string{SecurityToolPolicyAllow, SecurityToolPolicyDeny}); err != nil {
		return err
	}
	if err := validateSecurityPolicyValue(cfg.Permission.DenyAction, "security.tool_governance.permission.deny_action", []string{SecurityToolPolicyDeny}); err != nil {
		return err
	}
	for key, policy := range cfg.Permission.ByTool {
		if err := validateNamespaceToolKey(key, fmt.Sprintf("security.tool_governance.permission.by_tool.%s", key)); err != nil {
			return err
		}
		if err := validateSecurityPolicyValue(policy, fmt.Sprintf("security.tool_governance.permission.by_tool.%s", key), []string{SecurityToolPolicyAllow, SecurityToolPolicyDeny}); err != nil {
			return err
		}
	}
	if cfg.RateLimit.Enabled {
		scope := strings.ToLower(strings.TrimSpace(cfg.RateLimit.Scope))
		if scope == "" {
			scope = SecurityToolRateLimitScopeProcess
		}
		switch scope {
		case SecurityToolRateLimitScopeProcess:
		default:
			return fmt.Errorf("security.tool_governance.rate_limit.scope must be one of [%s], got %q", SecurityToolRateLimitScopeProcess, cfg.RateLimit.Scope)
		}
		if cfg.RateLimit.Window <= 0 {
			return errors.New("security.tool_governance.rate_limit.window must be > 0")
		}
		if cfg.RateLimit.Limit <= 0 {
			return errors.New("security.tool_governance.rate_limit.limit must be > 0")
		}
		for key, limit := range cfg.RateLimit.ByToolLimit {
			if err := validateNamespaceToolKey(key, fmt.Sprintf("security.tool_governance.rate_limit.by_tool_limit.%s", key)); err != nil {
				return err
			}
			if limit <= 0 {
				return fmt.Errorf("security.tool_governance.rate_limit.by_tool_limit.%s must be > 0", key)
			}
		}
		if err := validateSecurityPolicyValue(cfg.RateLimit.ExceedAction, "security.tool_governance.rate_limit.exceed_action", []string{SecurityToolPolicyDeny}); err != nil {
			return err
		}
	}
	return nil
}

func validateSecurityModelIOFiltering(cfg SecurityModelIOFilteringConfig) error {
	if !cfg.Enabled {
		return nil
	}
	if err := validateSecurityModelIOFilterStage(cfg.Input, SecurityModelIOFilterStageInput); err != nil {
		return err
	}
	return validateSecurityModelIOFilterStage(cfg.Output, SecurityModelIOFilterStageOutput)
}

func validateSecurityModelIOFilterStage(cfg SecurityModelIOFilterStageConfig, stage string) error {
	field := fmt.Sprintf("security.model_io_filtering.%s.block_action", stage)
	return validateSecurityPolicyValue(cfg.BlockAction, field, []string{SecurityModelIOFilterBlockActionDeny})
}

func validateSecuritySandboxConfig(cfg SecuritySandboxConfig) error {
	if err := validateSecurityPolicyValue(cfg.Mode, "security.sandbox.mode", []string{SecuritySandboxModeObserve, SecuritySandboxModeEnforce}); err != nil {
		return err
	}
	if err := validateSecurityPolicyValue(cfg.Policy.DefaultAction, "security.sandbox.policy.default_action", []string{
		SecuritySandboxActionHost, SecuritySandboxActionSandbox, SecuritySandboxActionDeny,
	}); err != nil {
		return err
	}
	for key, action := range cfg.Policy.ByTool {
		if err := validateNamespaceToolKey(key, fmt.Sprintf("security.sandbox.policy.by_tool.%s", key)); err != nil {
			return err
		}
		if err := validateSecurityPolicyValue(action, fmt.Sprintf("security.sandbox.policy.by_tool.%s", key), []string{
			SecuritySandboxActionHost, SecuritySandboxActionSandbox, SecuritySandboxActionDeny,
		}); err != nil {
			return err
		}
	}
	if err := validateSecurityPolicyValue(cfg.Policy.FallbackAction, "security.sandbox.policy.fallback_action", []string{
		SecuritySandboxFallbackAllowAndRecord, SecuritySandboxFallbackDeny,
	}); err != nil {
		return err
	}
	for key, action := range cfg.Policy.FallbackActionByTool {
		if err := validateNamespaceToolKey(key, fmt.Sprintf("security.sandbox.policy.fallback_action_by_tool.%s", key)); err != nil {
			return err
		}
		if err := validateSecurityPolicyValue(action, fmt.Sprintf("security.sandbox.policy.fallback_action_by_tool.%s", key), []string{
			SecuritySandboxFallbackAllowAndRecord, SecuritySandboxFallbackDeny,
		}); err != nil {
			return err
		}
	}
	if strings.TrimSpace(cfg.Policy.Profile) == "" {
		return errors.New("security.sandbox.policy.profile must not be empty")
	}
	if err := validateSecurityPolicyValue(cfg.Executor.Backend, "security.sandbox.executor.backend", []string{
		SecuritySandboxBackendLinuxNSJail,
		SecuritySandboxBackendLinuxBwrap,
		SecuritySandboxBackendOCIRuntime,
		SecuritySandboxBackendWindowsJob,
	}); err != nil {
		return err
	}
	if err := validateSecurityPolicyValue(cfg.Executor.SessionMode, "security.sandbox.executor.session_mode", []string{
		SecuritySandboxSessionModePerCall,
		SecuritySandboxSessionModePerSession,
	}); err != nil {
		return err
	}
	if err := validateSandboxExternalBackend(cfg.Executor); err != nil {
		return err
	}
	validCaps := map[string]struct{}{
		SecuritySandboxCapabilityNetworkOff:          {},
		SecuritySandboxCapabilityNetworkEgressAllow:  {},
		SecuritySandboxCapabilityReadonlyRoot:        {},
		SecuritySandboxCapabilityMountRWAllow:        {},
		SecuritySandboxCapabilityCPULimit:            {},
		SecuritySandboxCapabilityMemoryLimit:         {},
		SecuritySandboxCapabilityPIDLimit:            {},
		SecuritySandboxCapabilitySessionPerCall:      {},
		SecuritySandboxCapabilitySessionPerSession:   {},
		SecuritySandboxCapabilityStdoutStderrCapture: {},
		SecuritySandboxCapabilityOOMSignal:           {},
	}
	for _, cap := range cfg.Executor.RequiredCapabilities {
		if _, ok := validCaps[cap]; !ok {
			return fmt.Errorf("security.sandbox.executor.required_capabilities contains unsupported capability %q", cap)
		}
	}
	if len(cfg.Profiles) == 0 {
		return errors.New("security.sandbox.profiles must not be empty")
	}
	for name, profile := range cfg.Profiles {
		profileName := strings.ToLower(strings.TrimSpace(name))
		if profileName == "" {
			return errors.New("security.sandbox.profiles contains empty profile name")
		}
		if profile.ResourceLimits.CPUMilli <= 0 {
			return fmt.Errorf("security.sandbox.profiles.%s.resource_limits.cpu_milli must be > 0", profileName)
		}
		if profile.ResourceLimits.MemoryBytes <= 0 {
			return fmt.Errorf("security.sandbox.profiles.%s.resource_limits.memory_bytes must be > 0", profileName)
		}
		if profile.ResourceLimits.PIDLimit <= 0 {
			return fmt.Errorf("security.sandbox.profiles.%s.resource_limits.pid_limit must be > 0", profileName)
		}
		if profile.Timeouts.LaunchTimeout <= 0 {
			return fmt.Errorf("security.sandbox.profiles.%s.timeouts.launch_timeout must be > 0", profileName)
		}
		if profile.Timeouts.ExecTimeout <= 0 {
			return fmt.Errorf("security.sandbox.profiles.%s.timeouts.exec_timeout must be > 0", profileName)
		}
		for i := range profile.Mounts {
			mount := profile.Mounts[i]
			if strings.TrimSpace(mount.Source) == "" || strings.TrimSpace(mount.Target) == "" {
				return fmt.Errorf("security.sandbox.profiles.%s.mounts[%d].source/target must not be empty", profileName, i)
			}
		}
	}
	for selector, profileName := range cfg.Policy.ProfileByTool {
		if err := validateNamespaceToolKey(selector, fmt.Sprintf("security.sandbox.policy.profile_by_tool.%s", selector)); err != nil {
			return err
		}
		_ = profileName
	}
	if err := validateSecuritySandboxRolloutConfig(cfg.Rollout); err != nil {
		return err
	}
	if err := validateSecuritySandboxCapacityConfig(cfg.Capacity); err != nil {
		return err
	}
	return validateSecuritySandboxEgressConfig(cfg.Egress)
}

func validateSecuritySandboxRolloutConfig(cfg SecuritySandboxRolloutConfig) error {
	if err := validateSecurityPolicyValue(cfg.Phase, "security.sandbox.rollout.phase", []string{
		SecuritySandboxRolloutPhaseObserve,
		SecuritySandboxRolloutPhaseCanary,
		SecuritySandboxRolloutPhaseBaseline,
		SecuritySandboxRolloutPhaseFull,
		SecuritySandboxRolloutPhaseFrozen,
	}); err != nil {
		return err
	}
	if cfg.TrafficRatio < 0 || cfg.TrafficRatio > 1 {
		return errors.New("security.sandbox.rollout.traffic_ratio must be in [0,1]")
	}
	if cfg.HealthWindow <= 0 {
		return errors.New("security.sandbox.rollout.health_window must be > 0")
	}
	if cfg.ErrorBudget < 0 || cfg.ErrorBudget > 1 {
		return errors.New("security.sandbox.rollout.error_budget must be in [0,1]")
	}
	if cfg.Cooldown < 0 {
		return errors.New("security.sandbox.rollout.cooldown must be >= 0")
	}
	return nil
}

func validateSecuritySandboxCapacityConfig(cfg SecuritySandboxCapacityConfig) error {
	if cfg.MaxInflight <= 0 {
		return errors.New("security.sandbox.capacity.max_inflight must be > 0")
	}
	if cfg.MaxQueue <= 0 {
		return errors.New("security.sandbox.capacity.max_queue must be > 0")
	}
	if cfg.ThrottleThreshold < 0 {
		return errors.New("security.sandbox.capacity.throttle_threshold must be >= 0")
	}
	if cfg.DenyThreshold < 0 {
		return errors.New("security.sandbox.capacity.deny_threshold must be >= 0")
	}
	if cfg.ThrottleThreshold > cfg.DenyThreshold {
		return errors.New("security.sandbox.capacity.throttle_threshold must be <= security.sandbox.capacity.deny_threshold")
	}
	if cfg.ThrottleThreshold > cfg.MaxQueue {
		return errors.New("security.sandbox.capacity.throttle_threshold must be <= security.sandbox.capacity.max_queue")
	}
	if cfg.DenyThreshold > cfg.MaxQueue {
		return errors.New("security.sandbox.capacity.deny_threshold must be <= security.sandbox.capacity.max_queue")
	}
	return validateSecurityPolicyValue(cfg.DegradedPolicy, "security.sandbox.capacity.degraded_policy", []string{
		SecuritySandboxCapacityDegradedPolicyAllowAndRecord,
		SecuritySandboxCapacityDegradedPolicyFailFast,
	})
}

func validateSecuritySandboxEgressConfig(cfg SecuritySandboxEgressConfig) error {
	if err := validateSecurityPolicyValue(cfg.DefaultAction, "security.sandbox.egress.default_action", []string{
		SecuritySandboxEgressActionDeny,
		SecuritySandboxEgressActionAllow,
		SecuritySandboxEgressActionAllowAndRecord,
	}); err != nil {
		return err
	}
	for selector, action := range cfg.ByTool {
		if err := validateNamespaceToolKey(selector, fmt.Sprintf("security.sandbox.egress.by_tool.%s", selector)); err != nil {
			return err
		}
		if err := validateSecurityPolicyValue(action, fmt.Sprintf("security.sandbox.egress.by_tool.%s", selector), []string{
			SecuritySandboxEgressActionDeny,
			SecuritySandboxEgressActionAllow,
			SecuritySandboxEgressActionAllowAndRecord,
		}); err != nil {
			return err
		}
	}
	seenAllowlist := make(map[string]struct{}, len(cfg.Allowlist))
	for i, rawPattern := range cfg.Allowlist {
		field := fmt.Sprintf("security.sandbox.egress.allowlist[%d]", i)
		if err := validateSandboxEgressAllowlistPattern(rawPattern, field); err != nil {
			return err
		}
		normalized := strings.ToLower(strings.TrimSpace(rawPattern))
		if _, exists := seenAllowlist[normalized]; exists {
			return fmt.Errorf("%s duplicates %q", field, normalized)
		}
		seenAllowlist[normalized] = struct{}{}
	}
	if err := validateSecurityPolicyValue(cfg.OnViolation, "security.sandbox.egress.on_violation", []string{
		SecuritySandboxEgressOnViolationDeny,
		SecuritySandboxEgressOnViolationAllowAndRecord,
	}); err != nil {
		return err
	}
	if strings.ToLower(strings.TrimSpace(cfg.DefaultAction)) == SecuritySandboxEgressActionAllow && len(cfg.Allowlist) > 0 {
		return fmt.Errorf(
			"security.sandbox.egress.rule_conflict: allowlist requires security.sandbox.egress.default_action not be %q",
			SecuritySandboxEgressActionAllow,
		)
	}
	return nil
}

func validateAdapterAllowlistConfig(cfg AdapterAllowlistConfig) error {
	if err := validateSecurityPolicyValue(cfg.EnforcementMode, "adapter.allowlist.enforcement_mode", []string{
		AdapterAllowlistEnforcementModeObserve,
		AdapterAllowlistEnforcementModeEnforce,
	}); err != nil {
		return err
	}
	if err := validateSecurityPolicyValue(cfg.OnUnknownSignature, "adapter.allowlist.on_unknown_signature", []string{
		AdapterAllowlistUnknownSignatureDeny,
		AdapterAllowlistUnknownSignatureAllowAndRecord,
	}); err != nil {
		return err
	}
	mode := strings.ToLower(strings.TrimSpace(cfg.EnforcementMode))
	unknownSignature := strings.ToLower(strings.TrimSpace(cfg.OnUnknownSignature))
	if mode == AdapterAllowlistEnforcementModeObserve && unknownSignature == AdapterAllowlistUnknownSignatureDeny {
		return fmt.Errorf(
			"adapter.allowlist.policy_conflict: on_unknown_signature=%q conflicts with enforcement_mode=%q",
			cfg.OnUnknownSignature,
			cfg.EnforcementMode,
		)
	}
	if mode == AdapterAllowlistEnforcementModeEnforce && unknownSignature == AdapterAllowlistUnknownSignatureAllowAndRecord {
		return fmt.Errorf(
			"adapter.allowlist.policy_conflict: on_unknown_signature=%q conflicts with enforcement_mode=%q",
			cfg.OnUnknownSignature,
			cfg.EnforcementMode,
		)
	}
	seen := make(map[string]struct{}, len(cfg.Entries))
	for i, entry := range cfg.Entries {
		field := fmt.Sprintf("adapter.allowlist.entries[%d]", i)
		if strings.TrimSpace(entry.AdapterID) == "" {
			return fmt.Errorf("%s.adapter_id must not be empty", field)
		}
		if strings.TrimSpace(entry.Publisher) == "" {
			return fmt.Errorf("%s.publisher must not be empty", field)
		}
		if strings.TrimSpace(entry.Version) == "" {
			return fmt.Errorf("%s.version must not be empty", field)
		}
		if err := validateSecurityPolicyValue(entry.SignatureStatus, field+".signature_status", []string{
			AdapterAllowlistSignatureStatusValid,
			AdapterAllowlistSignatureStatusInvalid,
			AdapterAllowlistSignatureStatusUnknown,
		}); err != nil {
			return err
		}
		identityKey := strings.ToLower(strings.Join([]string{
			strings.TrimSpace(entry.AdapterID),
			strings.TrimSpace(entry.Publisher),
			strings.TrimSpace(entry.Version),
		}, "|"))
		if _, exists := seen[identityKey]; exists {
			return fmt.Errorf("%s duplicates adapter identity %q", field, identityKey)
		}
		seen[identityKey] = struct{}{}
	}
	return nil
}

func validateSandboxEgressAllowlistPattern(raw, field string) error {
	pattern := strings.ToLower(strings.TrimSpace(raw))
	if pattern == "" {
		return fmt.Errorf("%s must not be empty", field)
	}

	if strings.Contains(pattern, "://") {
		parsed, err := url.Parse(pattern)
		if err != nil || strings.TrimSpace(parsed.Host) == "" {
			return fmt.Errorf("%s must be a valid host pattern, got %q", field, raw)
		}
		if strings.TrimSpace(parsed.Path) != "" || strings.TrimSpace(parsed.RawQuery) != "" || strings.TrimSpace(parsed.Fragment) != "" {
			return fmt.Errorf("%s must not contain path/query/fragment, got %q", field, raw)
		}
		pattern = strings.ToLower(strings.TrimSpace(parsed.Host))
	}

	if strings.Contains(pattern, "/") {
		return fmt.Errorf("%s must be a host pattern, got %q", field, raw)
	}
	if host, _, err := net.SplitHostPort(pattern); err == nil {
		pattern = strings.TrimSpace(host)
	}
	pattern = strings.TrimPrefix(pattern, "[")
	pattern = strings.TrimSuffix(pattern, "]")
	if ip := net.ParseIP(pattern); ip != nil {
		return nil
	}

	if strings.HasPrefix(pattern, "*.") {
		pattern = strings.TrimPrefix(pattern, "*.")
		if strings.Contains(pattern, "*") {
			return fmt.Errorf("%s wildcard must only appear as prefix '*.', got %q", field, raw)
		}
	} else if strings.Contains(pattern, "*") {
		return fmt.Errorf("%s wildcard must only appear as prefix '*.', got %q", field, raw)
	}

	if pattern == "" {
		return fmt.Errorf("%s must not be empty", field)
	}
	if strings.HasPrefix(pattern, ".") || strings.HasSuffix(pattern, ".") || strings.Contains(pattern, "..") {
		return fmt.Errorf("%s must be a valid host pattern, got %q", field, raw)
	}
	if strings.ContainsAny(pattern, " \t\n\r\\/@") {
		return fmt.Errorf("%s must be a valid host pattern, got %q", field, raw)
	}

	labels := strings.Split(pattern, ".")
	for _, label := range labels {
		if !isValidDNSLabel(label) {
			return fmt.Errorf("%s must be a valid host pattern, got %q", field, raw)
		}
	}
	return nil
}

func isValidDNSLabel(label string) bool {
	if len(label) == 0 || len(label) > 63 {
		return false
	}
	for i := 0; i < len(label); i++ {
		ch := label[i]
		isAlphaNum := (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')
		if isAlphaNum {
			continue
		}
		if ch == '-' && i > 0 && i < len(label)-1 {
			continue
		}
		return false
	}
	return true
}

func validateSandboxRolloutPhaseTransition(fromPhase, toPhase string) error {
	from := strings.ToLower(strings.TrimSpace(fromPhase))
	to := strings.ToLower(strings.TrimSpace(toPhase))
	if to == "" {
		return errors.New("security.sandbox.rollout.phase must not be empty")
	}
	if from == "" || from == to {
		return nil
	}

	switch from {
	case SecuritySandboxRolloutPhaseObserve:
		if to == SecuritySandboxRolloutPhaseCanary {
			return nil
		}
	case SecuritySandboxRolloutPhaseCanary:
		if to == SecuritySandboxRolloutPhaseBaseline || to == SecuritySandboxRolloutPhaseFrozen {
			return nil
		}
	case SecuritySandboxRolloutPhaseBaseline:
		if to == SecuritySandboxRolloutPhaseFull || to == SecuritySandboxRolloutPhaseFrozen {
			return nil
		}
	case SecuritySandboxRolloutPhaseFull:
		if to == SecuritySandboxRolloutPhaseFrozen {
			return nil
		}
	case SecuritySandboxRolloutPhaseFrozen:
		if to == SecuritySandboxRolloutPhaseCanary || to == SecuritySandboxRolloutPhaseObserve {
			return nil
		}
	}

	return fmt.Errorf("security.sandbox.rollout.phase transition %q -> %q is invalid", from, to)
}

func resolveSandboxActionPolicy(cfg SecuritySandboxConfig, namespaceTool string) string {
	key := strings.ToLower(strings.TrimSpace(namespaceTool))
	if action, ok := cfg.Policy.ByTool[key]; ok {
		return strings.ToLower(strings.TrimSpace(action))
	}
	action := strings.ToLower(strings.TrimSpace(cfg.Policy.DefaultAction))
	if action == "" {
		return SecuritySandboxActionHost
	}
	return action
}

func resolveSandboxFallbackPolicy(cfg SecuritySandboxConfig, namespaceTool string) string {
	key := strings.ToLower(strings.TrimSpace(namespaceTool))
	if action, ok := cfg.Policy.FallbackActionByTool[key]; ok {
		return strings.ToLower(strings.TrimSpace(action))
	}
	if isHighRiskSandboxSelector(key) {
		return SecuritySandboxFallbackDeny
	}
	action := strings.ToLower(strings.TrimSpace(cfg.Policy.FallbackAction))
	if action == "" {
		return SecuritySandboxFallbackAllowAndRecord
	}
	return action
}

func resolveSandboxProfile(cfg SecuritySandboxConfig, namespaceTool string) string {
	key := strings.ToLower(strings.TrimSpace(namespaceTool))
	if profile, ok := cfg.Policy.ProfileByTool[key]; ok {
		return strings.ToLower(strings.TrimSpace(profile))
	}
	profile := strings.ToLower(strings.TrimSpace(cfg.Policy.Profile))
	if profile == "" {
		return SecuritySandboxDefaultProfile
	}
	return profile
}

func isHighRiskSandboxSelector(selector string) bool {
	switch strings.ToLower(strings.TrimSpace(selector)) {
	case SecuritySandboxSelectorLocalShell,
		SecuritySandboxSelectorLocalProcessExec,
		SecuritySandboxSelectorLocalFSWrite,
		SecuritySandboxSelectorMCPStdioCommand:
		return true
	default:
		return false
	}
}

func validateSecurityEventConfig(cfg SecurityEventConfig) error {
	if err := validateSecurityEventAlert(cfg.Alert); err != nil {
		return err
	}
	if err := validateSecurityEventDelivery(cfg.Delivery); err != nil {
		return err
	}
	if err := validateSecuritySeverity(cfg.Severity.Default, "security.security_event.severity.default"); err != nil {
		return err
	}
	for key, level := range cfg.Severity.ByPolicyKind {
		kind := strings.ToLower(strings.TrimSpace(key))
		if kind == "" {
			return errors.New("security.security_event.severity.by_policy_kind contains empty key")
		}
		switch kind {
		case "permission", "rate_limit", "io_filter":
		default:
			return fmt.Errorf("security.security_event.severity.by_policy_kind.%s must be one of [permission,rate_limit,io_filter]", kind)
		}
		if err := validateSecuritySeverity(level, fmt.Sprintf("security.security_event.severity.by_policy_kind.%s", kind)); err != nil {
			return err
		}
	}
	for key, level := range cfg.Severity.ByReasonCode {
		reason := strings.ToLower(strings.TrimSpace(key))
		if reason == "" {
			return errors.New("security.security_event.severity.by_reason_code contains empty key")
		}
		if err := validateSecuritySeverity(level, fmt.Sprintf("security.security_event.severity.by_reason_code.%s", reason)); err != nil {
			return err
		}
	}
	return nil
}

func validateSecurityEventAlert(cfg SecurityEventAlertConfig) error {
	switch strings.ToLower(strings.TrimSpace(cfg.TriggerPolicy)) {
	case SecurityEventAlertPolicyDenyOnly:
	default:
		return fmt.Errorf("security.security_event.alert.trigger_policy must be one of [%s], got %q", SecurityEventAlertPolicyDenyOnly, cfg.TriggerPolicy)
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Sink)) {
	case SecurityEventAlertSinkCallback:
	default:
		return fmt.Errorf("security.security_event.alert.sink must be one of [%s], got %q", SecurityEventAlertSinkCallback, cfg.Sink)
	}
	return nil
}

func validateSecurityEventDelivery(cfg SecurityEventDeliveryConfig) error {
	switch strings.ToLower(strings.TrimSpace(cfg.Mode)) {
	case SecurityEventDeliveryModeSync, SecurityEventDeliveryModeAsync:
	default:
		return fmt.Errorf(
			"security.security_event.delivery.mode must be one of [%s,%s], got %q",
			SecurityEventDeliveryModeSync,
			SecurityEventDeliveryModeAsync,
			cfg.Mode,
		)
	}
	if cfg.Queue.Size <= 0 {
		return errors.New("security.security_event.delivery.queue.size must be > 0")
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Queue.OverflowPolicy)) {
	case SecurityEventDeliveryOverflowDropOld:
	default:
		return fmt.Errorf(
			"security.security_event.delivery.queue.overflow_policy must be one of [%s], got %q",
			SecurityEventDeliveryOverflowDropOld,
			cfg.Queue.OverflowPolicy,
		)
	}
	if cfg.Timeout <= 0 {
		return errors.New("security.security_event.delivery.timeout must be > 0")
	}
	if cfg.Retry.MaxAttempts <= 0 || cfg.Retry.MaxAttempts > 3 {
		return errors.New("security.security_event.delivery.retry.max_attempts must be in [1,3]")
	}
	if cfg.Retry.BackoffInitial <= 0 {
		return errors.New("security.security_event.delivery.retry.backoff_initial must be > 0")
	}
	if cfg.Retry.BackoffMax <= 0 {
		return errors.New("security.security_event.delivery.retry.backoff_max must be > 0")
	}
	if cfg.Retry.BackoffMax < cfg.Retry.BackoffInitial {
		return errors.New("security.security_event.delivery.retry.backoff_max must be >= backoff_initial")
	}
	if cfg.CircuitBreaker.FailureThreshold <= 0 {
		return errors.New("security.security_event.delivery.circuit_breaker.failure_threshold must be > 0")
	}
	if cfg.CircuitBreaker.OpenWindow <= 0 {
		return errors.New("security.security_event.delivery.circuit_breaker.open_window must be > 0")
	}
	if cfg.CircuitBreaker.HalfOpenProbes <= 0 {
		return errors.New("security.security_event.delivery.circuit_breaker.half_open_probes must be > 0")
	}
	return nil
}

func validateSecuritySeverity(value, field string) error {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case SecurityEventSeverityLow, SecurityEventSeverityMedium, SecurityEventSeverityHigh:
		return nil
	default:
		return fmt.Errorf("%s must be one of [%s,%s,%s], got %q", field, SecurityEventSeverityLow, SecurityEventSeverityMedium, SecurityEventSeverityHigh, value)
	}
}

func validateSecurityPolicyValue(value, field string, allowed []string) error {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" && len(allowed) > 0 {
		normalized = allowed[0]
	}
	for _, item := range allowed {
		if normalized == item {
			return nil
		}
	}
	return fmt.Errorf("%s must be one of [%s], got %q", field, strings.Join(allowed, ","), value)
}

func validateNamespaceToolKey(raw, field string) error {
	key := strings.ToLower(strings.TrimSpace(raw))
	parts := strings.Split(key, "+")
	if len(parts) != 2 {
		return fmt.Errorf("%s must be in namespace+tool format, got %q", field, raw)
	}
	if strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return fmt.Errorf("%s must be in namespace+tool format, got %q", field, raw)
	}
	return nil
}

func validateActionGateRuleCondition(c types.ActionGateRuleCondition, field string) error {
	if len(c.All) > 0 && len(c.Any) > 0 {
		return fmt.Errorf("%s must not define both all and any", field)
	}
	if len(c.All) > 0 {
		for i, child := range c.All {
			if err := validateActionGateRuleCondition(child, fmt.Sprintf("%s.all[%d]", field, i)); err != nil {
				return err
			}
		}
		return nil
	}
	if len(c.Any) > 0 {
		for i, child := range c.Any {
			if err := validateActionGateRuleCondition(child, fmt.Sprintf("%s.any[%d]", field, i)); err != nil {
				return err
			}
		}
		return nil
	}
	if strings.TrimSpace(c.Path) == "" {
		return fmt.Errorf("%s.path must not be empty", field)
	}
	switch strings.ToLower(strings.TrimSpace(string(c.Operator))) {
	case string(types.ActionGateRuleOperatorEQ),
		string(types.ActionGateRuleOperatorNE),
		string(types.ActionGateRuleOperatorContains),
		string(types.ActionGateRuleOperatorRegex),
		string(types.ActionGateRuleOperatorIn),
		string(types.ActionGateRuleOperatorNotIn),
		string(types.ActionGateRuleOperatorGT),
		string(types.ActionGateRuleOperatorGTE),
		string(types.ActionGateRuleOperatorLT),
		string(types.ActionGateRuleOperatorLTE),
		string(types.ActionGateRuleOperatorExists):
	default:
		return fmt.Errorf("%s.operator=%q is not supported", field, c.Operator)
	}
	return nil
}

func validateCA3Config(cfg ContextAssemblerCA3Config) error {
	if cfg.MaxContextTokens <= 0 {
		return errors.New("context_assembler.ca3.max_context_tokens must be > 0")
	}
	if cfg.GoldilocksMinPercent < 0 || cfg.GoldilocksMinPercent > 100 {
		return errors.New("context_assembler.ca3.goldilocks_min_percent must be in [0,100]")
	}
	if cfg.GoldilocksMaxPercent < 0 || cfg.GoldilocksMaxPercent > 100 {
		return errors.New("context_assembler.ca3.goldilocks_max_percent must be in [0,100]")
	}
	if cfg.GoldilocksMinPercent >= cfg.GoldilocksMaxPercent {
		return errors.New("context_assembler.ca3.goldilocks_min_percent must be < goldilocks_max_percent")
	}
	if err := validateCA3Thresholds("context_assembler.ca3.percent_thresholds", cfg.PercentThresholds, 0, 100); err != nil {
		return err
	}
	if err := validateCA3Thresholds("context_assembler.ca3.absolute_thresholds", cfg.AbsoluteThresholds, 0, cfg.MaxContextTokens); err != nil {
		return err
	}
	if err := validateCA3StageOverride("context_assembler.ca3.stage1.percent_thresholds", cfg.Stage1.PercentThresholds, 0, 100); err != nil {
		return err
	}
	if err := validateCA3StageOverride("context_assembler.ca3.stage1.absolute_thresholds", cfg.Stage1.AbsoluteThresholds, 0, cfg.MaxContextTokens); err != nil {
		return err
	}
	if err := validateCA3StageOverride("context_assembler.ca3.stage2.percent_thresholds", cfg.Stage2.PercentThresholds, 0, 100); err != nil {
		return err
	}
	if err := validateCA3StageOverride("context_assembler.ca3.stage2.absolute_thresholds", cfg.Stage2.AbsoluteThresholds, 0, cfg.MaxContextTokens); err != nil {
		return err
	}
	if cfg.Squash.Enabled && cfg.Squash.MaxContentRunes <= 0 {
		return errors.New("context_assembler.ca3.squash.max_content_runes must be > 0")
	}
	if cfg.Prune.Enabled {
		if cfg.Prune.TargetPercent < 0 || cfg.Prune.TargetPercent > 100 {
			return errors.New("context_assembler.ca3.prune.target_percent must be in [0,100]")
		}
		if cfg.Prune.TargetPercent > cfg.GoldilocksMaxPercent {
			return errors.New("context_assembler.ca3.prune.target_percent must be <= goldilocks_max_percent")
		}
	}
	if cfg.Spill.Enabled {
		backend := strings.ToLower(strings.TrimSpace(cfg.Spill.Backend))
		if backend == "" {
			backend = "file"
		}
		switch backend {
		case "file":
		case "db", "object":
			// Placeholder only. Keep accepted for forward-compatible configs.
		default:
			return fmt.Errorf("context_assembler.ca3.spill.backend must be one of [file,db,object], got %q", cfg.Spill.Backend)
		}
		if backend == "file" && strings.TrimSpace(cfg.Spill.Path) == "" {
			return errors.New("context_assembler.ca3.spill.path is required when spill.backend=file")
		}
		if backend == "file" && cfg.Spill.File.BatchFlushSize <= 0 {
			return errors.New("context_assembler.ca3.spill.file.batch_flush_size must be > 0")
		}
		if cfg.Spill.SwapBackLimit <= 0 {
			return errors.New("context_assembler.ca3.spill.swap_back_limit must be > 0")
		}
	}
	mode := strings.ToLower(strings.TrimSpace(cfg.Tokenizer.Mode))
	if mode == "" {
		mode = "sdk_preferred"
	}
	switch mode {
	case "estimate_only", "sdk_preferred":
	default:
		return fmt.Errorf("context_assembler.ca3.tokenizer.mode must be one of [estimate_only,sdk_preferred], got %q", cfg.Tokenizer.Mode)
	}
	provider := strings.ToLower(strings.TrimSpace(cfg.Tokenizer.Provider))
	if provider == "" {
		provider = "anthropic"
	}
	switch provider {
	case "anthropic", "gemini", "openai":
	default:
		return fmt.Errorf("context_assembler.ca3.tokenizer.provider must be one of [anthropic,gemini,openai], got %q", cfg.Tokenizer.Provider)
	}
	if cfg.Tokenizer.SmallDeltaTokens < 0 {
		return errors.New("context_assembler.ca3.tokenizer.small_delta_tokens must be >= 0")
	}
	if cfg.Tokenizer.SDKRefreshInterval <= 0 {
		return errors.New("context_assembler.ca3.tokenizer.sdk_refresh_interval must be > 0")
	}
	compactionMode := strings.ToLower(strings.TrimSpace(cfg.Compaction.Mode))
	if compactionMode == "" {
		compactionMode = "truncate"
	}
	switch compactionMode {
	case "truncate", "semantic":
	default:
		return fmt.Errorf("context_assembler.ca3.compaction.mode must be one of [truncate,semantic], got %q", cfg.Compaction.Mode)
	}
	if cfg.Compaction.SemanticTimeout <= 0 {
		return errors.New("context_assembler.ca3.compaction.semantic_timeout must be > 0")
	}
	if cfg.Compaction.Quality.Threshold < 0 || cfg.Compaction.Quality.Threshold > 1 {
		return errors.New("context_assembler.ca3.compaction.quality.threshold must be in [0,1]")
	}
	weights := cfg.Compaction.Quality.Weights
	if weights.Coverage < 0 || weights.Compression < 0 || weights.Validity < 0 {
		return errors.New("context_assembler.ca3.compaction.quality.weights.* must be >= 0")
	}
	if (weights.Coverage + weights.Compression + weights.Validity) <= 0 {
		return errors.New("context_assembler.ca3.compaction.quality.weights total must be > 0")
	}
	if err := validateSemanticTemplate(cfg.Compaction.SemanticTemplate); err != nil {
		return err
	}
	embedding := cfg.Compaction.Embedding
	if strings.TrimSpace(embedding.SimilarityMetric) == "" {
		embedding.SimilarityMetric = "cosine"
	}
	if !strings.EqualFold(strings.TrimSpace(embedding.SimilarityMetric), "cosine") {
		return fmt.Errorf("context_assembler.ca3.compaction.embedding.similarity_metric must be cosine, got %q", cfg.Compaction.Embedding.SimilarityMetric)
	}
	if embedding.RuleWeight < 0 || embedding.RuleWeight > 1 {
		return errors.New("context_assembler.ca3.compaction.embedding.rule_weight must be in [0,1]")
	}
	if embedding.EmbeddingWeight < 0 || embedding.EmbeddingWeight > 1 {
		return errors.New("context_assembler.ca3.compaction.embedding.embedding_weight must be in [0,1]")
	}
	if (embedding.RuleWeight + embedding.EmbeddingWeight) <= 0 {
		return errors.New("context_assembler.ca3.compaction.embedding.rule_weight + embedding.embedding_weight must be > 0")
	}
	if embedding.Enabled {
		if strings.TrimSpace(embedding.Selector) == "" {
			return errors.New("context_assembler.ca3.compaction.embedding.selector is required when embedding.enabled=true")
		}
		provider := strings.ToLower(strings.TrimSpace(embedding.Provider))
		switch provider {
		case "openai", "gemini", "anthropic":
		default:
			return fmt.Errorf("context_assembler.ca3.compaction.embedding.provider must be one of [openai,gemini,anthropic], got %q", cfg.Compaction.Embedding.Provider)
		}
		if strings.TrimSpace(embedding.Model) == "" {
			return errors.New("context_assembler.ca3.compaction.embedding.model is required when embedding.enabled=true")
		}
		if embedding.Timeout <= 0 {
			return errors.New("context_assembler.ca3.compaction.embedding.timeout must be > 0 when embedding.enabled=true")
		}
	}
	reranker := cfg.Compaction.Reranker
	if reranker.MaxRetries < 0 {
		return errors.New("context_assembler.ca3.compaction.reranker.max_retries must be >= 0")
	}
	govMode := strings.ToLower(strings.TrimSpace(reranker.Governance.Mode))
	if govMode == "" {
		govMode = CA3RerankerGovernanceModeEnforce
	}
	switch govMode {
	case CA3RerankerGovernanceModeEnforce, CA3RerankerGovernanceModeDryRun:
	default:
		return fmt.Errorf(
			"context_assembler.ca3.compaction.reranker.governance.mode must be one of [%s,%s], got %q",
			CA3RerankerGovernanceModeEnforce,
			CA3RerankerGovernanceModeDryRun,
			reranker.Governance.Mode,
		)
	}
	for idx, key := range reranker.Governance.RolloutProviderModels {
		normalized := strings.ToLower(strings.TrimSpace(key))
		if normalized == "" {
			return fmt.Errorf("context_assembler.ca3.compaction.reranker.governance.rollout_provider_models[%d] must not be empty", idx)
		}
		if !isValidProviderModelKey(normalized) {
			return fmt.Errorf("context_assembler.ca3.compaction.reranker.governance.rollout_provider_models[%d] must be in provider:model format, got %q", idx, key)
		}
	}
	if reranker.Enabled {
		if !embedding.Enabled {
			return errors.New("context_assembler.ca3.compaction.reranker requires embedding.enabled=true")
		}
		if reranker.Timeout <= 0 {
			return errors.New("context_assembler.ca3.compaction.reranker.timeout must be > 0 when reranker.enabled=true")
		}
		if len(reranker.ThresholdProfiles) == 0 {
			return errors.New("context_assembler.ca3.compaction.reranker.threshold_profiles must not be empty when reranker.enabled=true")
		}
		selectedKey := buildCA3ThresholdProfileKey(embedding.Provider, embedding.Model)
		if selectedKey == "" {
			return errors.New("context_assembler.ca3.compaction.reranker requires embedding provider/model to resolve threshold profile")
		}
		threshold, ok := reranker.ThresholdProfiles[selectedKey]
		if !ok {
			return fmt.Errorf("context_assembler.ca3.compaction.reranker.threshold_profiles missing key %q", selectedKey)
		}
		if threshold < 0 || threshold > 1 {
			return fmt.Errorf("context_assembler.ca3.compaction.reranker.threshold_profiles[%q] must be in [0,1]", selectedKey)
		}
	}
	for key, value := range reranker.ThresholdProfiles {
		if strings.TrimSpace(key) == "" {
			return errors.New("context_assembler.ca3.compaction.reranker.threshold_profiles contains empty key")
		}
		if value < 0 || value > 1 {
			return fmt.Errorf("context_assembler.ca3.compaction.reranker.threshold_profiles[%q] must be in [0,1]", key)
		}
	}
	if cfg.Compaction.Evidence.RecentWindow < 0 {
		return errors.New("context_assembler.ca3.compaction.evidence.recent_window must be >= 0")
	}
	return nil
}

func buildCA3ThresholdProfileKey(provider, model string) string {
	p := strings.ToLower(strings.TrimSpace(provider))
	m := strings.ToLower(strings.TrimSpace(model))
	if p == "" || m == "" {
		return ""
	}
	return p + ":" + m
}

func isValidProviderModelKey(key string) bool {
	parts := strings.SplitN(strings.TrimSpace(key), ":", 2)
	if len(parts) != 2 {
		return false
	}
	return strings.TrimSpace(parts[0]) != "" && strings.TrimSpace(parts[1]) != ""
}

func validateSemanticTemplate(cfg ContextAssemblerCA3SemanticTemplateConfig) error {
	prompt := strings.TrimSpace(cfg.Prompt)
	if prompt == "" {
		return errors.New("context_assembler.ca3.compaction.semantic_template.prompt must not be empty")
	}
	allowed := normalizeKeywords(cfg.AllowedPlaceholders)
	if len(allowed) == 0 {
		return errors.New("context_assembler.ca3.compaction.semantic_template.allowed_placeholders must not be empty")
	}
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, key := range allowed {
		allowedSet[key] = struct{}{}
	}
	if strings.Count(prompt, "{{") != strings.Count(prompt, "}}") {
		return errors.New("context_assembler.ca3.compaction.semantic_template.prompt has unbalanced placeholders")
	}
	parts := strings.Split(prompt, "{{")
	for i := 1; i < len(parts); i++ {
		right := strings.SplitN(parts[i], "}}", 2)
		if len(right) < 2 {
			return errors.New("context_assembler.ca3.compaction.semantic_template.prompt has invalid placeholder")
		}
		name := strings.ToLower(strings.TrimSpace(right[0]))
		if name == "" {
			return errors.New("context_assembler.ca3.compaction.semantic_template.prompt has empty placeholder")
		}
		if _, ok := allowedSet[name]; !ok {
			return fmt.Errorf("context_assembler.ca3.compaction.semantic_template.prompt placeholder %q is not allowed", name)
		}
	}
	return nil
}

func validateCA3Thresholds(field string, thresholds ContextAssemblerCA3Thresholds, min, max int) error {
	values := []struct {
		name  string
		value int
	}{
		{name: "safe", value: thresholds.Safe},
		{name: "comfort", value: thresholds.Comfort},
		{name: "warning", value: thresholds.Warning},
		{name: "danger", value: thresholds.Danger},
		{name: "emergency", value: thresholds.Emergency},
	}
	prev := min - 1
	for _, item := range values {
		if item.value < min || item.value > max {
			return fmt.Errorf("%s.%s must be in [%d,%d]", field, item.name, min, max)
		}
		if item.value <= prev {
			return fmt.Errorf("%s must be strictly increasing", field)
		}
		prev = item.value
	}
	return nil
}

func validateCA3StageOverride(field string, thresholds ContextAssemblerCA3Thresholds, min, max int) error {
	if thresholds.Safe == 0 && thresholds.Comfort == 0 && thresholds.Warning == 0 && thresholds.Danger == 0 && thresholds.Emergency == 0 {
		return nil
	}
	return validateCA3Thresholds(field, thresholds, min, max)
}

func validateRuntimeOperationProfiles(cfg RuntimeOperationProfilesConfig) error {
	defaultProfile := strings.ToLower(strings.TrimSpace(cfg.DefaultProfile))
	switch defaultProfile {
	case OperationProfileLegacy, OperationProfileInteractive, OperationProfileBackground, OperationProfileBatch:
	default:
		return fmt.Errorf(
			"runtime.operation_profiles.default_profile must be one of [%s,%s,%s,%s], got %q",
			OperationProfileLegacy,
			OperationProfileInteractive,
			OperationProfileBackground,
			OperationProfileBatch,
			cfg.DefaultProfile,
		)
	}
	if cfg.Legacy.Timeout <= 0 {
		return errors.New("runtime.operation_profiles.legacy.timeout must be > 0")
	}
	if cfg.Interactive.Timeout <= 0 {
		return errors.New("runtime.operation_profiles.interactive.timeout must be > 0")
	}
	if cfg.Background.Timeout <= 0 {
		return errors.New("runtime.operation_profiles.background.timeout must be > 0")
	}
	if cfg.Batch.Timeout <= 0 {
		return errors.New("runtime.operation_profiles.batch.timeout must be > 0")
	}
	return nil
}

func validateRuntimeReact(cfg RuntimeReactConfig) error {
	return ValidateRuntimeReactConfig(cfg)
}

func validateRuntimeReadinessAdmission(cfg RuntimeReadinessAdmissionConfig) error {
	switch mode := strings.ToLower(strings.TrimSpace(cfg.Mode)); mode {
	case ReadinessAdmissionModeFailFast:
	default:
		return fmt.Errorf(
			"runtime.readiness.admission.mode must be one of [%s], got %q",
			ReadinessAdmissionModeFailFast,
			cfg.Mode,
		)
	}
	switch blockOn := strings.ToLower(strings.TrimSpace(cfg.BlockOn)); blockOn {
	case ReadinessAdmissionBlockOnBlockedOnly:
	default:
		return fmt.Errorf(
			"runtime.readiness.admission.block_on must be one of [%s], got %q",
			ReadinessAdmissionBlockOnBlockedOnly,
			cfg.BlockOn,
		)
	}
	switch policy := strings.ToLower(strings.TrimSpace(cfg.DegradedPolicy)); policy {
	case ReadinessAdmissionDegradedPolicyAllowAndRecord, ReadinessAdmissionDegradedPolicyFailFast:
	default:
		return fmt.Errorf(
			"runtime.readiness.admission.degraded_policy must be one of [%s,%s], got %q",
			ReadinessAdmissionDegradedPolicyAllowAndRecord,
			ReadinessAdmissionDegradedPolicyFailFast,
			cfg.DegradedPolicy,
		)
	}
	return nil
}

func validateRuntimeAdmission(cfg RuntimeAdmissionConfig) error {
	if cfg.Budget.Cost.DegradeThreshold <= 0 {
		return errors.New("runtime.admission.budget.cost.degrade_threshold must be > 0")
	}
	if cfg.Budget.Cost.HardThreshold <= 0 {
		return errors.New("runtime.admission.budget.cost.hard_threshold must be > 0")
	}
	if cfg.Budget.Cost.DegradeThreshold > cfg.Budget.Cost.HardThreshold {
		return errors.New("runtime.admission.budget.cost.degrade_threshold must be <= runtime.admission.budget.cost.hard_threshold")
	}
	if cfg.Budget.Latency.DegradeThreshold <= 0 {
		return errors.New("runtime.admission.budget.latency.degrade_threshold must be > 0")
	}
	if cfg.Budget.Latency.HardThreshold <= 0 {
		return errors.New("runtime.admission.budget.latency.hard_threshold must be > 0")
	}
	if cfg.Budget.Latency.DegradeThreshold > cfg.Budget.Latency.HardThreshold {
		return errors.New("runtime.admission.budget.latency.degrade_threshold must be <= runtime.admission.budget.latency.hard_threshold")
	}

	switch strings.ToLower(strings.TrimSpace(cfg.DegradePolicy.ConflictPolicy)) {
	case RuntimeAdmissionDegradeConflictPolicyFirstAction, RuntimeAdmissionDegradeConflictPolicyFailFast:
	default:
		return fmt.Errorf(
			"runtime.admission.degrade_policy.conflict_policy must be one of [%s,%s], got %q",
			RuntimeAdmissionDegradeConflictPolicyFirstAction,
			RuntimeAdmissionDegradeConflictPolicyFailFast,
			cfg.DegradePolicy.ConflictPolicy,
		)
	}
	if cfg.DegradePolicy.Enabled && len(cfg.DegradePolicy.ActionOrder) == 0 {
		return errors.New("runtime.admission.degrade_policy.action_order must not be empty when enabled=true")
	}

	seen := map[string]struct{}{}
	for i := range cfg.DegradePolicy.ActionOrder {
		action := strings.ToLower(strings.TrimSpace(cfg.DegradePolicy.ActionOrder[i]))
		switch action {
		case RuntimeAdmissionDegradeActionReduceToolCallLimit,
			RuntimeAdmissionDegradeActionTrimMemoryContext,
			RuntimeAdmissionDegradeActionSandboxThrottle:
		default:
			return fmt.Errorf(
				"runtime.admission.degrade_policy.action_order[%d] must be one of [%s,%s,%s], got %q",
				i,
				RuntimeAdmissionDegradeActionReduceToolCallLimit,
				RuntimeAdmissionDegradeActionTrimMemoryContext,
				RuntimeAdmissionDegradeActionSandboxThrottle,
				cfg.DegradePolicy.ActionOrder[i],
			)
		}
		if _, ok := seen[action]; ok && strings.ToLower(strings.TrimSpace(cfg.DegradePolicy.ConflictPolicy)) == RuntimeAdmissionDegradeConflictPolicyFailFast {
			return fmt.Errorf("runtime.admission.degrade_policy.action_order[%d]=%q duplicates existing action while conflict_policy=fail_fast", i, action)
		}
		seen[action] = struct{}{}
	}

	return nil
}

func validateRuntimeHooks(cfg RuntimeHooksConfig) error {
	return ValidateRuntimeHooksConfig(cfg)
}

func validateRuntimeState(cfg RuntimeStateConfig) error {
	return ValidateRuntimeStateSnapshotConfig(cfg.Snapshot)
}

func validateRuntimeSession(cfg RuntimeSessionConfig) error {
	return ValidateRuntimeSessionStateConfig(cfg.State)
}

func validateRuntimeRealtime(cfg RuntimeRealtimeConfig) error {
	return ValidateRuntimeRealtimeConfig(cfg)
}

func validateRuntimeContext(cfg RuntimeContextConfig) error {
	return ValidateRuntimeContextConfig(cfg)
}

func validateRuntimeToolMiddleware(cfg RuntimeToolMiddlewareConfig) error {
	return ValidateRuntimeToolMiddlewareConfig(cfg)
}

func validateRuntimeSkill(cfg RuntimeSkillConfig) error {
	return ValidateRuntimeSkillConfig(cfg)
}

func validateRuntimeArbitrationVersion(cfg RuntimeArbitrationVersionConfig) error {
	return ValidateRuntimeArbitrationVersionConfig(cfg)
}

func validateRuntimePolicy(cfg RuntimePolicyConfig) error {
	return ValidateRuntimePolicyConfig(cfg)
}

func validateRuntimeObservability(cfg RuntimeObservabilityConfig) error {
	return ValidateRuntimeObservabilityConfig(cfg)
}

func validateRuntimeEval(cfg RuntimeEvalConfig) error {
	return ValidateRuntimeEvalConfig(cfg)
}

func validateRuntimeDiagnostics(cfg RuntimeDiagnosticsConfig) error {
	return ValidateRuntimeDiagnosticsConfig(cfg)
}

func validateRuntimeMemory(cfg RuntimeMemoryConfig) error {
	return ValidateRuntimeMemoryConfig(cfg)
}

func applyDefaults(v *viper.Viper) {
	base := DefaultConfig()
	v.SetDefault("mcp.active_profile", base.MCP.ActiveProfile)
	for name, p := range base.MCP.Profiles {
		prefix := "mcp.profiles." + name + "."
		v.SetDefault(prefix+"call_timeout", p.CallTimeout)
		v.SetDefault(prefix+"retry", p.Retry)
		v.SetDefault(prefix+"backoff", p.Backoff)
		v.SetDefault(prefix+"queue_size", p.QueueSize)
		v.SetDefault(prefix+"backpressure", string(p.Backpressure))
		v.SetDefault(prefix+"read_pool_size", p.ReadPoolSize)
		v.SetDefault(prefix+"write_pool_size", p.WritePoolSize)
	}
	v.SetDefault("concurrency.local_max_workers", base.Concurrency.LocalMaxWorkers)
	v.SetDefault("concurrency.local_queue_size", base.Concurrency.LocalQueueSize)
	v.SetDefault("concurrency.backpressure", string(base.Concurrency.Backpressure))
	v.SetDefault("concurrency.cancel_propagation_timeout", base.Concurrency.CancelPropagationTimeout)
	v.SetDefault("concurrency.drop_low_priority.priority_by_tool", base.Concurrency.DropLowPriority.PriorityByTool)
	v.SetDefault("concurrency.drop_low_priority.priority_by_keyword", base.Concurrency.DropLowPriority.PriorityByKeyword)
	v.SetDefault("concurrency.drop_low_priority.droppable_priorities", base.Concurrency.DropLowPriority.DroppablePriorities)
	v.SetDefault("diagnostics.max_call_records", base.Diagnostics.MaxCallRecords)
	v.SetDefault("diagnostics.max_run_records", base.Diagnostics.MaxRunRecords)
	v.SetDefault("diagnostics.max_reload_errors", base.Diagnostics.MaxReloadErrors)
	v.SetDefault("diagnostics.max_skill_records", base.Diagnostics.MaxSkillRecords)
	v.SetDefault("diagnostics.cardinality.enabled", base.Diagnostics.Cardinality.Enabled)
	v.SetDefault("diagnostics.cardinality.max_map_entries", base.Diagnostics.Cardinality.MaxMapEntries)
	v.SetDefault("diagnostics.cardinality.max_list_entries", base.Diagnostics.Cardinality.MaxListEntries)
	v.SetDefault("diagnostics.cardinality.max_string_bytes", base.Diagnostics.Cardinality.MaxStringBytes)
	v.SetDefault("diagnostics.cardinality.overflow_policy", base.Diagnostics.Cardinality.OverflowPolicy)
	v.SetDefault("diagnostics.timeline_trend.enabled", base.Diagnostics.TimelineTrend.Enabled)
	v.SetDefault("diagnostics.timeline_trend.last_n_runs", base.Diagnostics.TimelineTrend.LastNRuns)
	v.SetDefault("diagnostics.timeline_trend.time_window", base.Diagnostics.TimelineTrend.TimeWindow)
	v.SetDefault("diagnostics.context_stage2_external_trend.enabled", base.Diagnostics.ContextStage2ExternalTrend.Enabled)
	v.SetDefault("diagnostics.context_stage2_external_trend.window", base.Diagnostics.ContextStage2ExternalTrend.Window)
	v.SetDefault("diagnostics.context_stage2_external_trend.thresholds.p95_latency_ms", base.Diagnostics.ContextStage2ExternalTrend.Thresholds.P95LatencyMs)
	v.SetDefault("diagnostics.context_stage2_external_trend.thresholds.error_rate", base.Diagnostics.ContextStage2ExternalTrend.Thresholds.ErrorRate)
	v.SetDefault("diagnostics.context_stage2_external_trend.thresholds.hit_rate", base.Diagnostics.ContextStage2ExternalTrend.Thresholds.HitRate)
	v.SetDefault("runtime.react.enabled", base.Runtime.React.Enabled)
	v.SetDefault("runtime.react.max_iterations", base.Runtime.React.MaxIterations)
	v.SetDefault("runtime.react.tool_call_limit", base.Runtime.React.ToolCallLimit)
	v.SetDefault("runtime.react.stream_tool_dispatch_enabled", base.Runtime.React.StreamToolDispatchEnabled)
	v.SetDefault("runtime.react.on_budget_exhausted", base.Runtime.React.OnBudgetExhausted)
	v.SetDefault("runtime.react.plan_notebook.enabled", base.Runtime.React.PlanNotebook.Enabled)
	v.SetDefault("runtime.react.plan_notebook.max_history", base.Runtime.React.PlanNotebook.MaxHistory)
	v.SetDefault("runtime.react.plan_notebook.on_recover_conflict", base.Runtime.React.PlanNotebook.OnRecoverConflict)
	v.SetDefault("runtime.react.plan_change_hook.enabled", base.Runtime.React.PlanChangeHook.Enabled)
	v.SetDefault("runtime.react.plan_change_hook.fail_mode", base.Runtime.React.PlanChangeHook.FailMode)
	v.SetDefault("runtime.react.plan_change_hook.timeout_ms", base.Runtime.React.PlanChangeHook.TimeoutMs)
	v.SetDefault("runtime.realtime.protocol.enabled", base.Runtime.Realtime.Protocol.Enabled)
	v.SetDefault("runtime.realtime.protocol.version", base.Runtime.Realtime.Protocol.Version)
	v.SetDefault("runtime.realtime.protocol.max_buffered_events", base.Runtime.Realtime.Protocol.MaxBufferedEvents)
	v.SetDefault("runtime.realtime.interrupt_resume.enabled", base.Runtime.Realtime.InterruptResume.Enabled)
	v.SetDefault("runtime.realtime.interrupt_resume.resume_cursor_ttl_ms", base.Runtime.Realtime.InterruptResume.ResumeCursorTTLMS)
	v.SetDefault("runtime.realtime.interrupt_resume.idempotency_window_ms", base.Runtime.Realtime.InterruptResume.IdempotencyWindowMS)
	v.SetDefault("runtime.coordination.backend", base.Runtime.Coordination.Backend)
	v.SetDefault("runtime.coordination.file_dir", base.Runtime.Coordination.FileDir)
	v.SetDefault("runtime.coordination.redis.addr", base.Runtime.Coordination.Redis.Addr)
	v.SetDefault("runtime.coordination.redis.username", base.Runtime.Coordination.Redis.Username)
	v.SetDefault("runtime.coordination.redis.password", base.Runtime.Coordination.Redis.Password)
	v.SetDefault("runtime.coordination.redis.db", base.Runtime.Coordination.Redis.DB)
	v.SetDefault("runtime.coordination.redis.dial_timeout_ms", base.Runtime.Coordination.Redis.DialTimeoutMS)
	v.SetDefault("runtime.coordination.redis.op_timeout_ms", base.Runtime.Coordination.Redis.OpTimeoutMS)
	v.SetDefault("runtime.coordination.redis.key_prefix", base.Runtime.Coordination.Redis.KeyPrefix)
	v.SetDefault("runtime.coordination.redis.lease_ttl_ms", base.Runtime.Coordination.Redis.LeaseTTLMS)
	v.SetDefault("runtime.coordination.redis.inflight_timeout_ms", base.Runtime.Coordination.Redis.InflightTimeoutMS)
	v.SetDefault("runtime.coordination.mailbox_backend", base.Runtime.Coordination.MailboxBackend)
	v.SetDefault("runtime.coordination.instance_registry", base.Runtime.Coordination.InstanceRegistry)
	v.SetDefault("runtime.context.jit.reference_first.enabled", base.Runtime.Context.JIT.ReferenceFirst.Enabled)
	v.SetDefault("runtime.context.jit.reference_first.max_refs", base.Runtime.Context.JIT.ReferenceFirst.MaxRefs)
	v.SetDefault("runtime.context.jit.reference_first.max_resolve_tokens", base.Runtime.Context.JIT.ReferenceFirst.MaxResolveTokens)
	v.SetDefault("runtime.context.jit.isolate_handoff.enabled", base.Runtime.Context.JIT.IsolateHandoff.Enabled)
	v.SetDefault("runtime.context.jit.isolate_handoff.default_ttl_ms", base.Runtime.Context.JIT.IsolateHandoff.DefaultTTLMS)
	v.SetDefault("runtime.context.jit.isolate_handoff.min_confidence", base.Runtime.Context.JIT.IsolateHandoff.MinConfidence)
	v.SetDefault("runtime.context.jit.edit_gate.enabled", base.Runtime.Context.JIT.EditGate.Enabled)
	v.SetDefault("runtime.context.jit.edit_gate.clear_at_least_tokens", base.Runtime.Context.JIT.EditGate.ClearAtLeastTokens)
	v.SetDefault("runtime.context.jit.edit_gate.min_gain_ratio", base.Runtime.Context.JIT.EditGate.MinGainRatio)
	v.SetDefault("runtime.context.jit.compaction.quality_threshold", base.Runtime.Context.JIT.Compaction.QualityThreshold)
	v.SetDefault("runtime.context.jit.compaction.fallback_policy", base.Runtime.Context.JIT.Compaction.FallbackPolicy)
	v.SetDefault("runtime.context.jit.compaction.rule_eligibility.allow_oldest_tool_result", base.Runtime.Context.JIT.Compaction.RuleEligibility.AllowOldestToolResult)
	v.SetDefault("runtime.context.jit.compaction.rule_eligibility.min_retained_evidence", base.Runtime.Context.JIT.Compaction.RuleEligibility.MinRetainedEvidence)
	registerRuntimeContextHandoffDefaults(v, base)
	v.SetDefault("runtime.context.jit.swap_back.enabled", base.Runtime.Context.JIT.SwapBack.Enabled)
	v.SetDefault("runtime.context.jit.swap_back.min_relevance_score", base.Runtime.Context.JIT.SwapBack.MinRelevanceScore)
	v.SetDefault("runtime.context.jit.swap_back.ranking_strategy", base.Runtime.Context.JIT.SwapBack.RankingStrategy)
	v.SetDefault("runtime.context.jit.swap_back.candidate_window", base.Runtime.Context.JIT.SwapBack.CandidateWindow)
	v.SetDefault("runtime.context.jit.lifecycle_tiering.enabled", base.Runtime.Context.JIT.LifecycleTiering.Enabled)
	v.SetDefault("runtime.context.jit.lifecycle_tiering.hot_ttl_ms", base.Runtime.Context.JIT.LifecycleTiering.HotTTLMS)
	v.SetDefault("runtime.context.jit.lifecycle_tiering.warm_ttl_ms", base.Runtime.Context.JIT.LifecycleTiering.WarmTTLMS)
	v.SetDefault("runtime.context.jit.lifecycle_tiering.cold_ttl_ms", base.Runtime.Context.JIT.LifecycleTiering.ColdTTLMS)
	v.SetDefault("runtime.context.jit.cold_store.retention.max_age_ms", base.Runtime.Context.JIT.ColdStore.Retention.MaxAgeMS)
	v.SetDefault("runtime.context.jit.cold_store.retention.max_records", base.Runtime.Context.JIT.ColdStore.Retention.MaxRecords)
	v.SetDefault("runtime.context.jit.cold_store.quota.max_bytes", base.Runtime.Context.JIT.ColdStore.Quota.MaxBytes)
	v.SetDefault("runtime.context.jit.cold_store.cleanup.enabled", base.Runtime.Context.JIT.ColdStore.Cleanup.Enabled)
	v.SetDefault("runtime.context.jit.cold_store.cleanup.batch_size", base.Runtime.Context.JIT.ColdStore.Cleanup.BatchSize)
	v.SetDefault("runtime.context.jit.cold_store.compact.enabled", base.Runtime.Context.JIT.ColdStore.Compact.Enabled)
	v.SetDefault("runtime.context.jit.cold_store.compact.min_fragmentation_ratio", base.Runtime.Context.JIT.ColdStore.Compact.MinFragmentationRatio)
	v.SetDefault("runtime.readiness.enabled", base.Runtime.Readiness.Enabled)
	v.SetDefault("runtime.readiness.strict", base.Runtime.Readiness.Strict)
	v.SetDefault("runtime.readiness.remote_probe_enabled", base.Runtime.Readiness.RemoteProbeEnabled)
	v.SetDefault("runtime.readiness.admission.enabled", base.Runtime.Readiness.Admission.Enabled)
	v.SetDefault("runtime.readiness.admission.mode", base.Runtime.Readiness.Admission.Mode)
	v.SetDefault("runtime.readiness.admission.block_on", base.Runtime.Readiness.Admission.BlockOn)
	v.SetDefault("runtime.readiness.admission.degraded_policy", base.Runtime.Readiness.Admission.DegradedPolicy)
	v.SetDefault("runtime.admission.budget.cost.degrade_threshold", base.Runtime.Admission.Budget.Cost.DegradeThreshold)
	v.SetDefault("runtime.admission.budget.cost.hard_threshold", base.Runtime.Admission.Budget.Cost.HardThreshold)
	v.SetDefault("runtime.admission.budget.latency.degrade_threshold", base.Runtime.Admission.Budget.Latency.DegradeThreshold)
	v.SetDefault("runtime.admission.budget.latency.hard_threshold", base.Runtime.Admission.Budget.Latency.HardThreshold)
	v.SetDefault("runtime.admission.degrade_policy.enabled", base.Runtime.Admission.DegradePolicy.Enabled)
	v.SetDefault("runtime.admission.degrade_policy.action_order", base.Runtime.Admission.DegradePolicy.ActionOrder)
	v.SetDefault("runtime.admission.degrade_policy.conflict_policy", base.Runtime.Admission.DegradePolicy.ConflictPolicy)
	v.SetDefault("runtime.state.snapshot.enabled", base.Runtime.State.Snapshot.Enabled)
	v.SetDefault("runtime.state.snapshot.restore_mode", base.Runtime.State.Snapshot.RestoreMode)
	v.SetDefault("runtime.state.snapshot.compat_window", base.Runtime.State.Snapshot.CompatWindow)
	v.SetDefault("runtime.state.snapshot.schema_version", base.Runtime.State.Snapshot.SchemaVersion)
	v.SetDefault("runtime.state.snapshot.entropy.retention.max_snapshots", base.Runtime.State.Snapshot.Entropy.Retention.MaxSnapshots)
	v.SetDefault("runtime.state.snapshot.entropy.quota.max_bytes", base.Runtime.State.Snapshot.Entropy.Quota.MaxBytes)
	v.SetDefault("runtime.state.snapshot.entropy.cleanup.enabled", base.Runtime.State.Snapshot.Entropy.Cleanup.Enabled)
	v.SetDefault("runtime.state.snapshot.entropy.cleanup.batch_size", base.Runtime.State.Snapshot.Entropy.Cleanup.BatchSize)
	v.SetDefault("runtime.session.state.enabled", base.Runtime.Session.State.Enabled)
	v.SetDefault("runtime.session.state.partial_restore_policy", base.Runtime.Session.State.PartialRestorePolicy)
	v.SetDefault("runtime.hooks.enabled", base.Runtime.Hooks.Enabled)
	v.SetDefault("runtime.hooks.phases", base.Runtime.Hooks.Phases)
	v.SetDefault("runtime.hooks.fail_mode", base.Runtime.Hooks.FailMode)
	v.SetDefault("runtime.hooks.timeout", base.Runtime.Hooks.Timeout)
	v.SetDefault("runtime.tool_middleware.enabled", base.Runtime.ToolMiddleware.Enabled)
	v.SetDefault("runtime.tool_middleware.timeout", base.Runtime.ToolMiddleware.Timeout)
	v.SetDefault("runtime.tool_middleware.fail_mode", base.Runtime.ToolMiddleware.FailMode)
	v.SetDefault("runtime.skill.discovery.mode", base.Runtime.Skill.Discovery.Mode)
	v.SetDefault("runtime.skill.discovery.roots", base.Runtime.Skill.Discovery.Roots)
	v.SetDefault("runtime.skill.discovery.ancestor_layers", base.Runtime.Skill.Discovery.AncestorLayers)
	v.SetDefault("runtime.skill.discovery.max_layer_depth", base.Runtime.Skill.Discovery.MaxLayerDepth)
	v.SetDefault("runtime.skill.discovery.global_root", base.Runtime.Skill.Discovery.GlobalRoot)
	v.SetDefault("runtime.skill.preprocess.enabled", base.Runtime.Skill.Preprocess.Enabled)
	v.SetDefault("runtime.skill.preprocess.phase", base.Runtime.Skill.Preprocess.Phase)
	v.SetDefault("runtime.skill.preprocess.fail_mode", base.Runtime.Skill.Preprocess.FailMode)
	v.SetDefault("runtime.skill.bundle_mapping.prompt_mode", base.Runtime.Skill.BundleMapping.PromptMode)
	v.SetDefault("runtime.skill.bundle_mapping.whitelist_mode", base.Runtime.Skill.BundleMapping.WhitelistMode)
	v.SetDefault("runtime.skill.bundle_mapping.conflict_policy", base.Runtime.Skill.BundleMapping.ConflictPolicy)
	v.SetDefault("runtime.arbitration.version.enabled", base.Runtime.Arbitration.Version.Enabled)
	v.SetDefault("runtime.arbitration.version.default", base.Runtime.Arbitration.Version.Default)
	v.SetDefault("runtime.arbitration.version.compat_window", base.Runtime.Arbitration.Version.CompatWindow)
	v.SetDefault("runtime.arbitration.version.on_unsupported", base.Runtime.Arbitration.Version.OnUnsupported)
	v.SetDefault("runtime.arbitration.version.on_mismatch", base.Runtime.Arbitration.Version.OnMismatch)
	v.SetDefault("runtime.policy.precedence.version", base.Runtime.Policy.Precedence.Version)
	for stage, rank := range base.Runtime.Policy.Precedence.Matrix {
		v.SetDefault("runtime.policy.precedence.matrix."+stage, rank)
	}
	v.SetDefault("runtime.policy.tie_breaker.mode", base.Runtime.Policy.TieBreaker.Mode)
	v.SetDefault("runtime.policy.tie_breaker.source_order", base.Runtime.Policy.TieBreaker.SourceOrder)
	v.SetDefault("runtime.policy.explainability.enabled", base.Runtime.Policy.Explainability.Enabled)
	v.SetDefault("runtime.operation_profiles.default_profile", base.Runtime.OperationProfiles.DefaultProfile)
	v.SetDefault("runtime.operation_profiles.legacy.timeout", base.Runtime.OperationProfiles.Legacy.Timeout)
	v.SetDefault("runtime.operation_profiles.interactive.timeout", base.Runtime.OperationProfiles.Interactive.Timeout)
	v.SetDefault("runtime.operation_profiles.background.timeout", base.Runtime.OperationProfiles.Background.Timeout)
	v.SetDefault("runtime.operation_profiles.batch.timeout", base.Runtime.OperationProfiles.Batch.Timeout)
	v.SetDefault("runtime.observability.export.enabled", base.Runtime.Observability.Export.Enabled)
	v.SetDefault("runtime.observability.export.profile", base.Runtime.Observability.Export.Profile)
	v.SetDefault("runtime.observability.export.endpoint", base.Runtime.Observability.Export.Endpoint)
	v.SetDefault("runtime.observability.export.queue_capacity", base.Runtime.Observability.Export.QueueCapacity)
	v.SetDefault("runtime.observability.export.max_batch_size", base.Runtime.Observability.Export.MaxBatchSize)
	v.SetDefault("runtime.observability.export.max_flush_latency", base.Runtime.Observability.Export.MaxFlushLatency)
	v.SetDefault("runtime.observability.export.on_error", base.Runtime.Observability.Export.OnError)
	v.SetDefault("runtime.observability.tracing.otel.enabled", base.Runtime.Observability.Tracing.OTel.Enabled)
	v.SetDefault("runtime.observability.tracing.otel.protocol", base.Runtime.Observability.Tracing.OTel.Protocol)
	v.SetDefault("runtime.observability.tracing.otel.endpoint", base.Runtime.Observability.Tracing.OTel.Endpoint)
	v.SetDefault("runtime.observability.tracing.otel.sample_ratio", base.Runtime.Observability.Tracing.OTel.SampleRatio)
	v.SetDefault("runtime.observability.tracing.otel.export_timeout", base.Runtime.Observability.Tracing.OTel.ExportTimeout)
	v.SetDefault("runtime.observability.tracing.otel.resource_attributes", base.Runtime.Observability.Tracing.OTel.ResourceAttributes)
	v.SetDefault("runtime.observability.tracing.otel.schema_version", base.Runtime.Observability.Tracing.OTel.SchemaVersion)
	v.SetDefault("runtime.observability.tracing.otel.on_error", base.Runtime.Observability.Tracing.OTel.OnError)
	v.SetDefault("runtime.eval.agent.enabled", base.Runtime.Eval.Agent.Enabled)
	v.SetDefault("runtime.eval.agent.suite_id", base.Runtime.Eval.Agent.SuiteID)
	v.SetDefault("runtime.eval.agent.task_success_threshold", base.Runtime.Eval.Agent.TaskSuccessThreshold)
	v.SetDefault("runtime.eval.agent.tool_correctness_threshold", base.Runtime.Eval.Agent.ToolCorrectnessThreshold)
	v.SetDefault("runtime.eval.agent.deny_intercept_accuracy_threshold", base.Runtime.Eval.Agent.DenyInterceptAccuracyThreshold)
	v.SetDefault("runtime.eval.agent.cost_budget_threshold", base.Runtime.Eval.Agent.CostBudgetThreshold)
	v.SetDefault("runtime.eval.agent.latency_budget_threshold", base.Runtime.Eval.Agent.LatencyBudgetThreshold)
	v.SetDefault("runtime.eval.execution.mode", base.Runtime.Eval.Execution.Mode)
	v.SetDefault("runtime.eval.execution.shard.total", base.Runtime.Eval.Execution.Shard.Total)
	v.SetDefault("runtime.eval.execution.retry.max_attempts", base.Runtime.Eval.Execution.Retry.MaxAttempts)
	v.SetDefault("runtime.eval.execution.resume.enabled", base.Runtime.Eval.Execution.Resume.Enabled)
	v.SetDefault("runtime.eval.execution.resume.max_count", base.Runtime.Eval.Execution.Resume.MaxCount)
	v.SetDefault("runtime.eval.execution.aggregation", base.Runtime.Eval.Execution.Aggregation)
	v.SetDefault("runtime.diagnostics.bundle.enabled", base.Runtime.Diagnostics.Bundle.Enabled)
	v.SetDefault("runtime.diagnostics.bundle.output_dir", base.Runtime.Diagnostics.Bundle.OutputDir)
	v.SetDefault("runtime.diagnostics.bundle.max_size_mb", base.Runtime.Diagnostics.Bundle.MaxSizeMB)
	v.SetDefault("runtime.diagnostics.bundle.include_sections", base.Runtime.Diagnostics.Bundle.IncludeSections)
	v.SetDefault("runtime.memory.mode", base.Runtime.Memory.Mode)
	v.SetDefault("runtime.memory.external.provider", base.Runtime.Memory.External.Provider)
	v.SetDefault("runtime.memory.external.profile", base.Runtime.Memory.External.Profile)
	v.SetDefault("runtime.memory.external.contract_version", base.Runtime.Memory.External.ContractVersion)
	v.SetDefault("runtime.memory.builtin.root_dir", base.Runtime.Memory.Builtin.RootDir)
	v.SetDefault("runtime.memory.builtin.compaction.enabled", base.Runtime.Memory.Builtin.Compaction.Enabled)
	v.SetDefault("runtime.memory.builtin.compaction.min_ops", base.Runtime.Memory.Builtin.Compaction.MinOps)
	v.SetDefault("runtime.memory.builtin.compaction.max_wal_bytes", base.Runtime.Memory.Builtin.Compaction.MaxWALBytes)
	v.SetDefault("runtime.memory.builtin.compaction.fsync_batch_size", base.Runtime.Memory.Builtin.Compaction.FsyncBatchSize)
	v.SetDefault("runtime.memory.fallback.policy", base.Runtime.Memory.Fallback.Policy)
	v.SetDefault("runtime.memory.scope.default", base.Runtime.Memory.Scope.Default)
	v.SetDefault("runtime.memory.scope.allowed", base.Runtime.Memory.Scope.Allowed)
	v.SetDefault("runtime.memory.scope.allow_override", base.Runtime.Memory.Scope.AllowOverride)
	v.SetDefault("runtime.memory.scope.global_namespace", base.Runtime.Memory.Scope.GlobalNamespace)
	v.SetDefault("runtime.memory.write_mode", base.Runtime.Memory.WriteMode.Mode)
	v.SetDefault("runtime.memory.write_mode.automatic_window", base.Runtime.Memory.WriteMode.AutomaticWindow)
	v.SetDefault("runtime.memory.write_mode.agentic_window", base.Runtime.Memory.WriteMode.AgenticWindow)
	v.SetDefault("runtime.memory.write_mode.idempotency_window", base.Runtime.Memory.WriteMode.IdempotencyWindow)
	v.SetDefault("runtime.memory.injection_budget.max_records", base.Runtime.Memory.InjectionBudget.MaxRecords)
	v.SetDefault("runtime.memory.injection_budget.max_bytes", base.Runtime.Memory.InjectionBudget.MaxBytes)
	v.SetDefault("runtime.memory.injection_budget.truncate_policy", base.Runtime.Memory.InjectionBudget.TruncatePolicy)
	v.SetDefault("runtime.memory.lifecycle.retention_days", base.Runtime.Memory.Lifecycle.RetentionDays)
	v.SetDefault("runtime.memory.lifecycle.ttl_enabled", base.Runtime.Memory.Lifecycle.TTLEnabled)
	v.SetDefault("runtime.memory.lifecycle.ttl", base.Runtime.Memory.Lifecycle.TTL)
	v.SetDefault("runtime.memory.lifecycle.forget_scope_allow", base.Runtime.Memory.Lifecycle.ForgetScopeAllow)
	v.SetDefault("runtime.memory.search.hybrid.enabled", base.Runtime.Memory.Search.Hybrid.Enabled)
	v.SetDefault("runtime.memory.search.hybrid.keyword_weight", base.Runtime.Memory.Search.Hybrid.KeywordWeight)
	v.SetDefault("runtime.memory.search.hybrid.vector_weight", base.Runtime.Memory.Search.Hybrid.VectorWeight)
	v.SetDefault("runtime.memory.search.rerank.enabled", base.Runtime.Memory.Search.Rerank.Enabled)
	v.SetDefault("runtime.memory.search.rerank.max_candidates", base.Runtime.Memory.Search.Rerank.MaxCandidates)
	v.SetDefault("runtime.memory.search.temporal_decay.enabled", base.Runtime.Memory.Search.TemporalDecay.Enabled)
	v.SetDefault("runtime.memory.search.temporal_decay.half_life", base.Runtime.Memory.Search.TemporalDecay.HalfLife)
	v.SetDefault("runtime.memory.search.temporal_decay.max_boost_rate", base.Runtime.Memory.Search.TemporalDecay.MaxBoostRate)
	v.SetDefault("runtime.memory.search.index_update_policy", base.Runtime.Memory.Search.IndexUpdatePolicy)
	v.SetDefault("runtime.memory.search.drift_recovery_policy", base.Runtime.Memory.Search.DriftRecoveryPolicy)
	v.SetDefault("adapter.health.enabled", base.Adapter.Health.Enabled)
	v.SetDefault("adapter.health.strict", base.Adapter.Health.Strict)
	v.SetDefault("adapter.health.probe_timeout", base.Adapter.Health.ProbeTimeout)
	v.SetDefault("adapter.health.cache_ttl", base.Adapter.Health.CacheTTL)
	v.SetDefault("adapter.health.backoff.enabled", base.Adapter.Health.Backoff.Enabled)
	v.SetDefault("adapter.health.backoff.initial", base.Adapter.Health.Backoff.Initial)
	v.SetDefault("adapter.health.backoff.max", base.Adapter.Health.Backoff.Max)
	v.SetDefault("adapter.health.backoff.multiplier", base.Adapter.Health.Backoff.Multiplier)
	v.SetDefault("adapter.health.backoff.jitter_ratio", base.Adapter.Health.Backoff.JitterRatio)
	v.SetDefault("adapter.health.circuit.enabled", base.Adapter.Health.Circuit.Enabled)
	v.SetDefault("adapter.health.circuit.failure_threshold", base.Adapter.Health.Circuit.FailureThreshold)
	v.SetDefault("adapter.health.circuit.open_duration", base.Adapter.Health.Circuit.OpenDuration)
	v.SetDefault("adapter.health.circuit.half_open_max_probe", base.Adapter.Health.Circuit.HalfOpenMaxProbe)
	v.SetDefault("adapter.health.circuit.half_open_success_threshold", base.Adapter.Health.Circuit.HalfOpenSuccessThreshold)
	v.SetDefault("adapter.allowlist.enabled", base.Adapter.Allowlist.Enabled)
	v.SetDefault("adapter.allowlist.enforcement_mode", base.Adapter.Allowlist.EnforcementMode)
	v.SetDefault("adapter.allowlist.entries", base.Adapter.Allowlist.Entries)
	v.SetDefault("adapter.allowlist.on_unknown_signature", base.Adapter.Allowlist.OnUnknownSignature)
	v.SetDefault("reload.enabled", base.Reload.Enabled)
	v.SetDefault("reload.debounce", base.Reload.Debounce)
	v.SetDefault("provider_fallback.enabled", base.ProviderFallback.Enabled)
	v.SetDefault("provider_fallback.providers", base.ProviderFallback.Providers)
	v.SetDefault("provider_fallback.discovery_timeout", base.ProviderFallback.DiscoveryTimeout)
	v.SetDefault("provider_fallback.discovery_cache_ttl", base.ProviderFallback.DiscoveryCacheTTL)
	v.SetDefault("composer.collab.enabled", base.Composer.Collab.Enabled)
	v.SetDefault("composer.collab.default_aggregation", base.Composer.Collab.DefaultAggregation)
	v.SetDefault("composer.collab.failure_policy", base.Composer.Collab.FailurePolicy)
	v.SetDefault("composer.collab.retry.enabled", base.Composer.Collab.Retry.Enabled)
	v.SetDefault("composer.collab.retry.max_attempts", base.Composer.Collab.Retry.MaxAttempts)
	v.SetDefault("composer.collab.retry.backoff_initial", base.Composer.Collab.Retry.BackoffInitial)
	v.SetDefault("composer.collab.retry.backoff_max", base.Composer.Collab.Retry.BackoffMax)
	v.SetDefault("composer.collab.retry.multiplier", base.Composer.Collab.Retry.Multiplier)
	v.SetDefault("composer.collab.retry.jitter_ratio", base.Composer.Collab.Retry.JitterRatio)
	v.SetDefault("composer.collab.retry.retry_on", base.Composer.Collab.Retry.RetryOn)
	v.SetDefault("teams.enabled", base.Teams.Enabled)
	v.SetDefault("teams.default_strategy", base.Teams.DefaultStrategy)
	v.SetDefault("teams.task_timeout", base.Teams.TaskTimeout)
	v.SetDefault("teams.parallel.max_workers", base.Teams.Parallel.MaxWorkers)
	v.SetDefault("teams.vote.tie_break", base.Teams.Vote.TieBreak)
	v.SetDefault("teams.remote.enabled", base.Teams.Remote.Enabled)
	v.SetDefault("teams.remote.require_peer_id", base.Teams.Remote.RequirePeerID)
	v.SetDefault("workflow.enabled", base.Workflow.Enabled)
	v.SetDefault("workflow.planner_validation_mode", base.Workflow.PlannerValidationMode)
	v.SetDefault("workflow.default_step_timeout", base.Workflow.DefaultStepTimeout)
	v.SetDefault("workflow.checkpoint_backend", base.Workflow.CheckpointBackend)
	v.SetDefault("workflow.checkpoint_path", base.Workflow.CheckpointPath)
	v.SetDefault("workflow.graph_composability.enabled", base.Workflow.GraphComposability.Enabled)
	v.SetDefault("workflow.remote.enabled", base.Workflow.Remote.Enabled)
	v.SetDefault("workflow.remote.require_peer_id", base.Workflow.Remote.RequirePeerID)
	v.SetDefault("workflow.remote.default_retry_max_attempts", base.Workflow.Remote.DefaultRetryMaxAttempts)
	v.SetDefault("a2a.enabled", base.A2A.Enabled)
	v.SetDefault("a2a.client_timeout", base.A2A.ClientTimeout)
	v.SetDefault("a2a.delivery.mode", base.A2A.Delivery.Mode)
	v.SetDefault("a2a.delivery.fallback_mode", base.A2A.Delivery.FallbackMode)
	v.SetDefault("a2a.delivery.callback_retry.max_attempts", base.A2A.Delivery.CallbackRetry.MaxAttempts)
	v.SetDefault("a2a.delivery.callback_retry.backoff", base.A2A.Delivery.CallbackRetry.Backoff)
	v.SetDefault("a2a.delivery.sse_reconnect.max_attempts", base.A2A.Delivery.SSEReconnect.MaxAttempts)
	v.SetDefault("a2a.delivery.sse_reconnect.backoff", base.A2A.Delivery.SSEReconnect.Backoff)
	v.SetDefault("a2a.card.version_policy.mode", base.A2A.Card.VersionPolicy.Mode)
	v.SetDefault("a2a.card.version_policy.min_supported_minor", base.A2A.Card.VersionPolicy.MinSupportedMinor)
	v.SetDefault("a2a.capability_discovery.enabled", base.A2A.CapabilityDiscovery.Enabled)
	v.SetDefault("a2a.capability_discovery.require_all", base.A2A.CapabilityDiscovery.RequireAll)
	v.SetDefault("a2a.capability_discovery.max_candidates", base.A2A.CapabilityDiscovery.MaxCandidates)
	v.SetDefault("a2a.async_reporting.enabled", base.A2A.AsyncReporting.Enabled)
	v.SetDefault("a2a.async_reporting.sink", base.A2A.AsyncReporting.Sink)
	v.SetDefault("a2a.async_reporting.retry.max_attempts", base.A2A.AsyncReporting.Retry.MaxAttempts)
	v.SetDefault("a2a.async_reporting.retry.backoff_initial", base.A2A.AsyncReporting.Retry.BackoffInitial)
	v.SetDefault("a2a.async_reporting.retry.backoff_max", base.A2A.AsyncReporting.Retry.BackoffMax)
	v.SetDefault("mailbox.enabled", base.Mailbox.Enabled)
	v.SetDefault("mailbox.backend", base.Mailbox.Backend)
	v.SetDefault("mailbox.path", base.Mailbox.Path)
	v.SetDefault("mailbox.persistence.debounce", base.Mailbox.Persistence.Debounce)
	v.SetDefault("mailbox.persistence.batch_size", base.Mailbox.Persistence.BatchSize)
	v.SetDefault("mailbox.retry.max_attempts", base.Mailbox.Retry.MaxAttempts)
	v.SetDefault("mailbox.retry.backoff_initial", base.Mailbox.Retry.BackoffInitial)
	v.SetDefault("mailbox.retry.backoff_max", base.Mailbox.Retry.BackoffMax)
	v.SetDefault("mailbox.retry.jitter_ratio", base.Mailbox.Retry.JitterRatio)
	v.SetDefault("mailbox.ttl", base.Mailbox.TTL)
	v.SetDefault("mailbox.dlq.enabled", base.Mailbox.DLQ.Enabled)
	v.SetDefault("mailbox.query.page_size_default", base.Mailbox.Query.PageSizeDefault)
	v.SetDefault("mailbox.query.page_size_max", base.Mailbox.Query.PageSizeMax)
	v.SetDefault("mailbox.worker.enabled", base.Mailbox.Worker.Enabled)
	v.SetDefault("mailbox.worker.poll_interval", base.Mailbox.Worker.PollInterval)
	v.SetDefault("mailbox.worker.handler_error_policy", base.Mailbox.Worker.HandlerErrorPolicy)
	v.SetDefault("mailbox.worker.inflight_timeout", base.Mailbox.Worker.InflightTimeout)
	v.SetDefault("mailbox.worker.heartbeat_interval", base.Mailbox.Worker.HeartbeatInterval)
	v.SetDefault("mailbox.worker.reclaim_on_consume", base.Mailbox.Worker.ReclaimOnConsume)
	v.SetDefault("mailbox.worker.panic_policy", base.Mailbox.Worker.PanicPolicy)
	v.SetDefault("scheduler.enabled", base.Scheduler.Enabled)
	v.SetDefault("scheduler.backend", base.Scheduler.Backend)
	v.SetDefault("scheduler.path", base.Scheduler.Path)
	v.SetDefault("scheduler.persistence.debounce", base.Scheduler.Persistence.Debounce)
	v.SetDefault("scheduler.persistence.batch_size", base.Scheduler.Persistence.BatchSize)
	v.SetDefault("scheduler.lease_timeout", base.Scheduler.LeaseTimeout)
	v.SetDefault("scheduler.heartbeat_interval", base.Scheduler.HeartbeatInterval)
	v.SetDefault("scheduler.queue_limit", base.Scheduler.QueueLimit)
	v.SetDefault("scheduler.retry_max_attempts", base.Scheduler.RetryMaxAttempts)
	v.SetDefault("scheduler.qos.mode", base.Scheduler.QoS.Mode)
	v.SetDefault("scheduler.qos.fairness.max_consecutive_claims_per_priority", base.Scheduler.QoS.Fairness.MaxConsecutiveClaimsPerPriority)
	v.SetDefault("scheduler.task_board.control.enabled", base.Scheduler.TaskBoard.Control.Enabled)
	v.SetDefault("scheduler.task_board.control.max_manual_retry_per_task", base.Scheduler.TaskBoard.Control.MaxManualRetryPerTask)
	v.SetDefault("scheduler.async_await.report_timeout", base.Scheduler.AsyncAwait.ReportTimeout)
	v.SetDefault("scheduler.async_await.late_report_policy", base.Scheduler.AsyncAwait.LateReportPolicy)
	v.SetDefault("scheduler.async_await.timeout_terminal", base.Scheduler.AsyncAwait.TimeoutTerminal)
	v.SetDefault("scheduler.async_await.reconcile.enabled", base.Scheduler.AsyncAwait.Reconcile.Enabled)
	v.SetDefault("scheduler.async_await.reconcile.interval", base.Scheduler.AsyncAwait.Reconcile.Interval)
	v.SetDefault("scheduler.async_await.reconcile.batch_size", base.Scheduler.AsyncAwait.Reconcile.BatchSize)
	v.SetDefault("scheduler.async_await.reconcile.jitter_ratio", base.Scheduler.AsyncAwait.Reconcile.JitterRatio)
	v.SetDefault("scheduler.async_await.reconcile.not_found_policy", base.Scheduler.AsyncAwait.Reconcile.NotFoundPolicy)
	v.SetDefault("scheduler.dlq.enabled", base.Scheduler.DLQ.Enabled)
	v.SetDefault("scheduler.retry.backoff.enabled", base.Scheduler.Retry.Backoff.Enabled)
	v.SetDefault("scheduler.retry.backoff.initial", base.Scheduler.Retry.Backoff.Initial)
	v.SetDefault("scheduler.retry.backoff.max", base.Scheduler.Retry.Backoff.Max)
	v.SetDefault("scheduler.retry.backoff.multiplier", base.Scheduler.Retry.Backoff.Multiplier)
	v.SetDefault("scheduler.retry.backoff.jitter_ratio", base.Scheduler.Retry.Backoff.JitterRatio)
	v.SetDefault("recovery.enabled", base.Recovery.Enabled)
	v.SetDefault("recovery.backend", base.Recovery.Backend)
	v.SetDefault("recovery.path", base.Recovery.Path)
	v.SetDefault("recovery.persistence.debounce", base.Recovery.Persistence.Debounce)
	v.SetDefault("recovery.persistence.batch_size", base.Recovery.Persistence.BatchSize)
	v.SetDefault("recovery.conflict_policy", base.Recovery.ConflictPolicy)
	v.SetDefault("recovery.resume_boundary", base.Recovery.ResumeBoundary)
	v.SetDefault("recovery.inflight_policy", base.Recovery.InflightPolicy)
	v.SetDefault("recovery.timeout_reentry_policy", base.Recovery.TimeoutReentryPolicy)
	v.SetDefault("recovery.timeout_reentry_max_per_task", base.Recovery.TimeoutReentryMaxPerTask)
	v.SetDefault("subagent.max_depth", base.Subagent.MaxDepth)
	v.SetDefault("subagent.max_active_children", base.Subagent.MaxActiveChildren)
	v.SetDefault("subagent.child_timeout_budget", base.Subagent.ChildTimeoutBudget)
	v.SetDefault("skill.trigger_scoring.strategy", base.Skill.TriggerScoring.Strategy)
	v.SetDefault("skill.trigger_scoring.confidence_threshold", base.Skill.TriggerScoring.ConfidenceThreshold)
	v.SetDefault("skill.trigger_scoring.tie_break", base.Skill.TriggerScoring.TieBreak)
	v.SetDefault("skill.trigger_scoring.suppress_low_confidence", base.Skill.TriggerScoring.SuppressLowConfidence)
	v.SetDefault("skill.trigger_scoring.keyword_weights", base.Skill.TriggerScoring.KeywordWeights)
	v.SetDefault("skill.trigger_scoring.lexical.tokenizer_mode", base.Skill.TriggerScoring.Lexical.TokenizerMode)
	v.SetDefault("skill.trigger_scoring.max_semantic_candidates", base.Skill.TriggerScoring.MaxSemanticCandidates)
	v.SetDefault("skill.trigger_scoring.budget.mode", base.Skill.TriggerScoring.Budget.Mode)
	v.SetDefault("skill.trigger_scoring.budget.adaptive.min_k", base.Skill.TriggerScoring.Budget.Adaptive.MinK)
	v.SetDefault("skill.trigger_scoring.budget.adaptive.max_k", base.Skill.TriggerScoring.Budget.Adaptive.MaxK)
	v.SetDefault("skill.trigger_scoring.budget.adaptive.min_score_margin", base.Skill.TriggerScoring.Budget.Adaptive.MinScoreMargin)
	v.SetDefault("skill.trigger_scoring.embedding.enabled", base.Skill.TriggerScoring.Embedding.Enabled)
	v.SetDefault("skill.trigger_scoring.embedding.provider", base.Skill.TriggerScoring.Embedding.Provider)
	v.SetDefault("skill.trigger_scoring.embedding.model", base.Skill.TriggerScoring.Embedding.Model)
	v.SetDefault("skill.trigger_scoring.embedding.timeout", base.Skill.TriggerScoring.Embedding.Timeout)
	v.SetDefault("skill.trigger_scoring.embedding.similarity_metric", base.Skill.TriggerScoring.Embedding.SimilarityMetric)
	v.SetDefault("skill.trigger_scoring.embedding.lexical_weight", base.Skill.TriggerScoring.Embedding.LexicalWeight)
	v.SetDefault("skill.trigger_scoring.embedding.embedding_weight", base.Skill.TriggerScoring.Embedding.EmbeddingWeight)
	v.SetDefault("action_gate.enabled", base.ActionGate.Enabled)
	v.SetDefault("action_gate.policy", base.ActionGate.Policy)
	v.SetDefault("action_gate.timeout", base.ActionGate.Timeout)
	v.SetDefault("action_gate.tool_names", base.ActionGate.ToolNames)
	v.SetDefault("action_gate.keywords", base.ActionGate.Keywords)
	v.SetDefault("action_gate.decision_by_tool", base.ActionGate.DecisionByTool)
	v.SetDefault("action_gate.decision_by_keyword", base.ActionGate.DecisionByWord)
	v.SetDefault("action_gate.parameter_rules", base.ActionGate.ParameterRules)
	v.SetDefault("clarification.enabled", base.Clarification.Enabled)
	v.SetDefault("clarification.timeout", base.Clarification.Timeout)
	v.SetDefault("clarification.timeout_policy", base.Clarification.TimeoutPolicy)
	v.SetDefault("context_assembler.enabled", base.ContextAssembler.Enabled)
	v.SetDefault("context_assembler.pre_compaction.enabled", base.ContextAssembler.PreCompaction.Enabled)
	v.SetDefault("context_assembler.pre_compaction.tool_result_max_runes", base.ContextAssembler.PreCompaction.ToolResultMaxRunes)
	v.SetDefault("context_assembler.pre_compaction.tool_result_head_runes", base.ContextAssembler.PreCompaction.ToolResultHeadRunes)
	v.SetDefault("context_assembler.pre_compaction.keep_recent_tool_results", base.ContextAssembler.PreCompaction.KeepRecentToolResults)
	v.SetDefault("context_assembler.journal_path", base.ContextAssembler.JournalPath)
	v.SetDefault("context_assembler.prefix_version", base.ContextAssembler.PrefixVersion)
	v.SetDefault("context_assembler.storage.backend", base.ContextAssembler.Storage.Backend)
	v.SetDefault("context_assembler.storage.file.reuse_handle", base.ContextAssembler.Storage.File.ReuseHandle)
	v.SetDefault("context_assembler.storage.file.batch_flush_size", base.ContextAssembler.Storage.File.BatchFlushSize)
	v.SetDefault("context_assembler.cache.run_finished_cleanup", base.ContextAssembler.Cache.RunFinishedCleanup)
	v.SetDefault("context_assembler.cache.prefix_cache_ttl", base.ContextAssembler.Cache.PrefixCacheTTL)
	v.SetDefault("context_assembler.cache.prefix_cache_max_size", base.ContextAssembler.Cache.PrefixCacheMaxSize)
	v.SetDefault("context_assembler.cache.ca3_state_ttl", base.ContextAssembler.Cache.CA3StateTTL)
	v.SetDefault("context_assembler.cache.ca3_state_max_size", base.ContextAssembler.Cache.CA3StateMaxSize)
	v.SetDefault("context_assembler.guard.fail_fast", base.ContextAssembler.Guard.FailFast)
	v.SetDefault("context_assembler.ca2.enabled", base.ContextAssembler.CA2.Enabled)
	v.SetDefault("context_assembler.ca2.routing_mode", base.ContextAssembler.CA2.RoutingMode)
	v.SetDefault("context_assembler.ca2.agentic.decision_timeout", base.ContextAssembler.CA2.Agentic.DecisionTimeout)
	v.SetDefault("context_assembler.ca2.agentic.failure_policy", base.ContextAssembler.CA2.Agentic.FailurePolicy)
	v.SetDefault("context_assembler.ca2.stage_policy.stage1", base.ContextAssembler.CA2.StagePolicy.Stage1)
	v.SetDefault("context_assembler.ca2.stage_policy.stage2", base.ContextAssembler.CA2.StagePolicy.Stage2)
	v.SetDefault("context_assembler.ca2.timeout.stage1", base.ContextAssembler.CA2.Timeout.Stage1)
	v.SetDefault("context_assembler.ca2.timeout.stage2", base.ContextAssembler.CA2.Timeout.Stage2)
	v.SetDefault("context_assembler.ca2.stage2.provider", base.ContextAssembler.CA2.Stage2.Provider)
	v.SetDefault("context_assembler.ca2.stage2.file_path", base.ContextAssembler.CA2.Stage2.FilePath)
	v.SetDefault("context_assembler.ca2.stage2.external.profile", base.ContextAssembler.CA2.Stage2.External.Profile)
	v.SetDefault("context_assembler.ca2.stage2.external.hints.enabled", base.ContextAssembler.CA2.Stage2.External.Hints.Enabled)
	v.SetDefault("context_assembler.ca2.stage2.external.hints.capabilities", base.ContextAssembler.CA2.Stage2.External.Hints.Capabilities)
	v.SetDefault("context_assembler.ca2.routing.min_input_chars", base.ContextAssembler.CA2.Routing.MinInputChars)
	v.SetDefault("context_assembler.ca2.routing.trigger_keywords", base.ContextAssembler.CA2.Routing.TriggerKeywords)
	v.SetDefault("context_assembler.ca2.routing.require_system_guard", base.ContextAssembler.CA2.Routing.RequireSystemGuard)
	v.SetDefault("context_assembler.ca2.tail_recap.enabled", base.ContextAssembler.CA2.TailRecap.Enabled)
	v.SetDefault("context_assembler.ca2.tail_recap.max_items", base.ContextAssembler.CA2.TailRecap.MaxItems)
	v.SetDefault("context_assembler.ca2.tail_recap.max_field_chars", base.ContextAssembler.CA2.TailRecap.MaxFieldChars)
	v.SetDefault("context_assembler.ca3.enabled", base.ContextAssembler.CA3.Enabled)
	v.SetDefault("context_assembler.ca3.max_context_tokens", base.ContextAssembler.CA3.MaxContextTokens)
	v.SetDefault("context_assembler.ca3.goldilocks_min_percent", base.ContextAssembler.CA3.GoldilocksMinPercent)
	v.SetDefault("context_assembler.ca3.goldilocks_max_percent", base.ContextAssembler.CA3.GoldilocksMaxPercent)
	v.SetDefault("context_assembler.ca3.percent_thresholds.safe", base.ContextAssembler.CA3.PercentThresholds.Safe)
	v.SetDefault("context_assembler.ca3.percent_thresholds.comfort", base.ContextAssembler.CA3.PercentThresholds.Comfort)
	v.SetDefault("context_assembler.ca3.percent_thresholds.warning", base.ContextAssembler.CA3.PercentThresholds.Warning)
	v.SetDefault("context_assembler.ca3.percent_thresholds.danger", base.ContextAssembler.CA3.PercentThresholds.Danger)
	v.SetDefault("context_assembler.ca3.percent_thresholds.emergency", base.ContextAssembler.CA3.PercentThresholds.Emergency)
	v.SetDefault("context_assembler.ca3.absolute_thresholds.safe", base.ContextAssembler.CA3.AbsoluteThresholds.Safe)
	v.SetDefault("context_assembler.ca3.absolute_thresholds.comfort", base.ContextAssembler.CA3.AbsoluteThresholds.Comfort)
	v.SetDefault("context_assembler.ca3.absolute_thresholds.warning", base.ContextAssembler.CA3.AbsoluteThresholds.Warning)
	v.SetDefault("context_assembler.ca3.absolute_thresholds.danger", base.ContextAssembler.CA3.AbsoluteThresholds.Danger)
	v.SetDefault("context_assembler.ca3.absolute_thresholds.emergency", base.ContextAssembler.CA3.AbsoluteThresholds.Emergency)
	v.SetDefault("context_assembler.ca3.stage2_pass.skip_no_delta", base.ContextAssembler.CA3.Stage2Pass.SkipNoDelta)
	v.SetDefault("context_assembler.ca3.protection.critical_keywords", base.ContextAssembler.CA3.Protection.CriticalKeywords)
	v.SetDefault("context_assembler.ca3.protection.immutable_keywords", base.ContextAssembler.CA3.Protection.ImmutableKeywords)
	v.SetDefault("context_assembler.ca3.squash.enabled", base.ContextAssembler.CA3.Squash.Enabled)
	v.SetDefault("context_assembler.ca3.squash.max_content_runes", base.ContextAssembler.CA3.Squash.MaxContentRunes)
	v.SetDefault("context_assembler.ca3.prune.enabled", base.ContextAssembler.CA3.Prune.Enabled)
	v.SetDefault("context_assembler.ca3.prune.target_percent", base.ContextAssembler.CA3.Prune.TargetPercent)
	v.SetDefault("context_assembler.ca3.prune.keyword_priority", base.ContextAssembler.CA3.Prune.KeywordPriority)
	v.SetDefault("context_assembler.ca3.emergency.reject_low_priority", base.ContextAssembler.CA3.Emergency.RejectLowPriority)
	v.SetDefault("context_assembler.ca3.emergency.high_priority_tokens", base.ContextAssembler.CA3.Emergency.HighPriorityTokens)
	v.SetDefault("context_assembler.ca3.spill.enabled", base.ContextAssembler.CA3.Spill.Enabled)
	v.SetDefault("context_assembler.ca3.spill.backend", base.ContextAssembler.CA3.Spill.Backend)
	v.SetDefault("context_assembler.ca3.spill.path", base.ContextAssembler.CA3.Spill.Path)
	v.SetDefault("context_assembler.ca3.spill.swap_back_limit", base.ContextAssembler.CA3.Spill.SwapBackLimit)
	v.SetDefault("context_assembler.ca3.spill.file.reuse_handle", base.ContextAssembler.CA3.Spill.File.ReuseHandle)
	v.SetDefault("context_assembler.ca3.spill.file.batch_flush_size", base.ContextAssembler.CA3.Spill.File.BatchFlushSize)
	v.SetDefault("context_assembler.ca3.tokenizer.mode", base.ContextAssembler.CA3.Tokenizer.Mode)
	v.SetDefault("context_assembler.ca3.tokenizer.provider", base.ContextAssembler.CA3.Tokenizer.Provider)
	v.SetDefault("context_assembler.ca3.tokenizer.model", base.ContextAssembler.CA3.Tokenizer.Model)
	v.SetDefault("context_assembler.ca3.tokenizer.small_delta_tokens", base.ContextAssembler.CA3.Tokenizer.SmallDeltaTokens)
	v.SetDefault("context_assembler.ca3.tokenizer.sdk_refresh_interval", base.ContextAssembler.CA3.Tokenizer.SDKRefreshInterval)
	v.SetDefault("context_assembler.ca3.compaction.mode", base.ContextAssembler.CA3.Compaction.Mode)
	v.SetDefault("context_assembler.ca3.compaction.semantic_timeout", base.ContextAssembler.CA3.Compaction.SemanticTimeout)
	v.SetDefault("context_assembler.ca3.compaction.quality.threshold", base.ContextAssembler.CA3.Compaction.Quality.Threshold)
	v.SetDefault("context_assembler.ca3.compaction.quality.weights.coverage", base.ContextAssembler.CA3.Compaction.Quality.Weights.Coverage)
	v.SetDefault("context_assembler.ca3.compaction.quality.weights.compression", base.ContextAssembler.CA3.Compaction.Quality.Weights.Compression)
	v.SetDefault("context_assembler.ca3.compaction.quality.weights.validity", base.ContextAssembler.CA3.Compaction.Quality.Weights.Validity)
	v.SetDefault("context_assembler.ca3.compaction.semantic_template.prompt", base.ContextAssembler.CA3.Compaction.SemanticTemplate.Prompt)
	v.SetDefault("context_assembler.ca3.compaction.semantic_template.allowed_placeholders", base.ContextAssembler.CA3.Compaction.SemanticTemplate.AllowedPlaceholders)
	v.SetDefault("context_assembler.ca3.compaction.embedding.enabled", base.ContextAssembler.CA3.Compaction.Embedding.Enabled)
	v.SetDefault("context_assembler.ca3.compaction.embedding.selector", base.ContextAssembler.CA3.Compaction.Embedding.Selector)
	v.SetDefault("context_assembler.ca3.compaction.embedding.provider", base.ContextAssembler.CA3.Compaction.Embedding.Provider)
	v.SetDefault("context_assembler.ca3.compaction.embedding.model", base.ContextAssembler.CA3.Compaction.Embedding.Model)
	v.SetDefault("context_assembler.ca3.compaction.embedding.timeout", base.ContextAssembler.CA3.Compaction.Embedding.Timeout)
	v.SetDefault("context_assembler.ca3.compaction.embedding.similarity_metric", base.ContextAssembler.CA3.Compaction.Embedding.SimilarityMetric)
	v.SetDefault("context_assembler.ca3.compaction.embedding.rule_weight", base.ContextAssembler.CA3.Compaction.Embedding.RuleWeight)
	v.SetDefault("context_assembler.ca3.compaction.embedding.embedding_weight", base.ContextAssembler.CA3.Compaction.Embedding.EmbeddingWeight)
	v.SetDefault("context_assembler.ca3.compaction.embedding.auth.api_key", base.ContextAssembler.CA3.Compaction.Embedding.Auth.APIKey)
	v.SetDefault("context_assembler.ca3.compaction.embedding.auth.base_url", base.ContextAssembler.CA3.Compaction.Embedding.Auth.BaseURL)
	v.SetDefault("context_assembler.ca3.compaction.embedding.provider_auth.openai.api_key", base.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.OpenAI.APIKey)
	v.SetDefault("context_assembler.ca3.compaction.embedding.provider_auth.openai.base_url", base.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.OpenAI.BaseURL)
	v.SetDefault("context_assembler.ca3.compaction.embedding.provider_auth.gemini.api_key", base.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.Gemini.APIKey)
	v.SetDefault("context_assembler.ca3.compaction.embedding.provider_auth.gemini.base_url", base.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.Gemini.BaseURL)
	v.SetDefault("context_assembler.ca3.compaction.embedding.provider_auth.anthropic.api_key", base.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.Anthropic.APIKey)
	v.SetDefault("context_assembler.ca3.compaction.embedding.provider_auth.anthropic.base_url", base.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.Anthropic.BaseURL)
	v.SetDefault("context_assembler.ca3.compaction.reranker.enabled", base.ContextAssembler.CA3.Compaction.Reranker.Enabled)
	v.SetDefault("context_assembler.ca3.compaction.reranker.timeout", base.ContextAssembler.CA3.Compaction.Reranker.Timeout)
	v.SetDefault("context_assembler.ca3.compaction.reranker.max_retries", base.ContextAssembler.CA3.Compaction.Reranker.MaxRetries)
	v.SetDefault("context_assembler.ca3.compaction.reranker.threshold_profiles", base.ContextAssembler.CA3.Compaction.Reranker.ThresholdProfiles)
	v.SetDefault("context_assembler.ca3.compaction.reranker.governance.mode", base.ContextAssembler.CA3.Compaction.Reranker.Governance.Mode)
	v.SetDefault("context_assembler.ca3.compaction.reranker.governance.profile_version", base.ContextAssembler.CA3.Compaction.Reranker.Governance.ProfileVersion)
	v.SetDefault("context_assembler.ca3.compaction.reranker.governance.rollout_provider_models", base.ContextAssembler.CA3.Compaction.Reranker.Governance.RolloutProviderModels)
	v.SetDefault("context_assembler.ca3.compaction.evidence.keywords", base.ContextAssembler.CA3.Compaction.Evidence.Keywords)
	v.SetDefault("context_assembler.ca3.compaction.evidence.recent_window", base.ContextAssembler.CA3.Compaction.Evidence.RecentWindow)
	v.SetDefault("security.scan.mode", base.Security.Scan.Mode)
	v.SetDefault("security.scan.govulncheck_enabled", base.Security.Scan.GovulncheckEnable)
	v.SetDefault("security.redaction.enabled", base.Security.Redaction.Enabled)
	v.SetDefault("security.redaction.strategy", base.Security.Redaction.Strategy)
	v.SetDefault("security.redaction.keywords", base.Security.Redaction.Keywords)
	v.SetDefault("security.tool_governance.enabled", base.Security.ToolGovernance.Enabled)
	v.SetDefault("security.tool_governance.recoverable_denial.enabled", base.Security.ToolGovernance.RecoverableDenial.Enabled)
	v.SetDefault("security.tool_governance.mode", base.Security.ToolGovernance.Mode)
	v.SetDefault("security.tool_governance.permission.default", base.Security.ToolGovernance.Permission.Default)
	v.SetDefault("security.tool_governance.permission.deny_action", base.Security.ToolGovernance.Permission.DenyAction)
	v.SetDefault("security.tool_governance.permission.by_tool", base.Security.ToolGovernance.Permission.ByTool)
	v.SetDefault("security.tool_governance.rate_limit.enabled", base.Security.ToolGovernance.RateLimit.Enabled)
	v.SetDefault("security.tool_governance.rate_limit.scope", base.Security.ToolGovernance.RateLimit.Scope)
	v.SetDefault("security.tool_governance.rate_limit.window", base.Security.ToolGovernance.RateLimit.Window)
	v.SetDefault("security.tool_governance.rate_limit.limit", base.Security.ToolGovernance.RateLimit.Limit)
	v.SetDefault("security.tool_governance.rate_limit.by_tool_limit", base.Security.ToolGovernance.RateLimit.ByToolLimit)
	v.SetDefault("security.tool_governance.rate_limit.exceed_action", base.Security.ToolGovernance.RateLimit.ExceedAction)
	v.SetDefault("security.model_io_filtering.enabled", base.Security.ModelIOFiltering.Enabled)
	v.SetDefault("security.model_io_filtering.require_registered_filter", base.Security.ModelIOFiltering.RequireRegisteredFilter)
	v.SetDefault("security.model_io_filtering.input.enabled", base.Security.ModelIOFiltering.Input.Enabled)
	v.SetDefault("security.model_io_filtering.input.block_action", base.Security.ModelIOFiltering.Input.BlockAction)
	v.SetDefault("security.model_io_filtering.output.enabled", base.Security.ModelIOFiltering.Output.Enabled)
	v.SetDefault("security.model_io_filtering.output.block_action", base.Security.ModelIOFiltering.Output.BlockAction)
	v.SetDefault("security.sandbox.enabled", base.Security.Sandbox.Enabled)
	v.SetDefault("security.sandbox.mode", base.Security.Sandbox.Mode)
	v.SetDefault("security.sandbox.required", base.Security.Sandbox.Required)
	v.SetDefault("security.sandbox.policy.default_action", base.Security.Sandbox.Policy.DefaultAction)
	v.SetDefault("security.sandbox.policy.by_tool", base.Security.Sandbox.Policy.ByTool)
	v.SetDefault("security.sandbox.policy.profile", base.Security.Sandbox.Policy.Profile)
	v.SetDefault("security.sandbox.policy.profile_by_tool", base.Security.Sandbox.Policy.ProfileByTool)
	v.SetDefault("security.sandbox.policy.fallback_action", base.Security.Sandbox.Policy.FallbackAction)
	v.SetDefault("security.sandbox.policy.fallback_action_by_tool", base.Security.Sandbox.Policy.FallbackActionByTool)
	v.SetDefault("security.sandbox.executor.backend", base.Security.Sandbox.Executor.Backend)
	v.SetDefault("security.sandbox.executor.session_mode", base.Security.Sandbox.Executor.SessionMode)
	v.SetDefault("security.sandbox.executor.required_capabilities", base.Security.Sandbox.Executor.RequiredCapabilities)
	v.SetDefault("security.sandbox.executor.external_backend", base.Security.Sandbox.Executor.ExternalBackend)
	v.SetDefault("security.sandbox.executor.external_base_url", base.Security.Sandbox.Executor.ExternalBaseURL)
	v.SetDefault("security.sandbox.profiles", base.Security.Sandbox.Profiles)
	v.SetDefault("security.sandbox.rollout.phase", base.Security.Sandbox.Rollout.Phase)
	v.SetDefault("security.sandbox.rollout.traffic_ratio", base.Security.Sandbox.Rollout.TrafficRatio)
	v.SetDefault("security.sandbox.rollout.health_window", base.Security.Sandbox.Rollout.HealthWindow)
	v.SetDefault("security.sandbox.rollout.error_budget", base.Security.Sandbox.Rollout.ErrorBudget)
	v.SetDefault("security.sandbox.rollout.freeze_on_breach", base.Security.Sandbox.Rollout.FreezeOnBreach)
	v.SetDefault("security.sandbox.rollout.cooldown", base.Security.Sandbox.Rollout.Cooldown)
	v.SetDefault("security.sandbox.rollout.manual_unfreeze_token", base.Security.Sandbox.Rollout.ManualUnfreezeToken)
	v.SetDefault("security.sandbox.capacity.max_inflight", base.Security.Sandbox.Capacity.MaxInflight)
	v.SetDefault("security.sandbox.capacity.max_queue", base.Security.Sandbox.Capacity.MaxQueue)
	v.SetDefault("security.sandbox.capacity.throttle_threshold", base.Security.Sandbox.Capacity.ThrottleThreshold)
	v.SetDefault("security.sandbox.capacity.deny_threshold", base.Security.Sandbox.Capacity.DenyThreshold)
	v.SetDefault("security.sandbox.capacity.degraded_policy", base.Security.Sandbox.Capacity.DegradedPolicy)
	v.SetDefault("security.sandbox.egress.enabled", base.Security.Sandbox.Egress.Enabled)
	v.SetDefault("security.sandbox.egress.default_action", base.Security.Sandbox.Egress.DefaultAction)
	v.SetDefault("security.sandbox.egress.by_tool", base.Security.Sandbox.Egress.ByTool)
	v.SetDefault("security.sandbox.egress.allowlist", base.Security.Sandbox.Egress.Allowlist)
	v.SetDefault("security.sandbox.egress.on_violation", base.Security.Sandbox.Egress.OnViolation)
	for profile, profileCfg := range base.Security.Sandbox.Profiles {
		prefix := "security.sandbox.profiles." + strings.ToLower(strings.TrimSpace(profile)) + "."
		v.SetDefault(prefix+"network.mode", profileCfg.Network.Mode)
		v.SetDefault(prefix+"network.egress_allowlist", profileCfg.Network.EgressAllowlist)
		v.SetDefault(prefix+"filesystem.readonly_root", profileCfg.Filesystem.ReadonlyRoot)
		v.SetDefault(prefix+"mounts", profileCfg.Mounts)
		v.SetDefault(prefix+"resource_limits.cpu_milli", profileCfg.ResourceLimits.CPUMilli)
		v.SetDefault(prefix+"resource_limits.memory_bytes", profileCfg.ResourceLimits.MemoryBytes)
		v.SetDefault(prefix+"resource_limits.pid_limit", profileCfg.ResourceLimits.PIDLimit)
		v.SetDefault(prefix+"timeouts.launch_timeout", profileCfg.Timeouts.LaunchTimeout)
		v.SetDefault(prefix+"timeouts.exec_timeout", profileCfg.Timeouts.ExecTimeout)
	}
	v.SetDefault("security.security_event.enabled", base.Security.SecurityEvent.Enabled)
	v.SetDefault("security.security_event.alert.trigger_policy", base.Security.SecurityEvent.Alert.TriggerPolicy)
	v.SetDefault("security.security_event.alert.sink", base.Security.SecurityEvent.Alert.Sink)
	v.SetDefault("security.security_event.alert.callback.require_registered", base.Security.SecurityEvent.Alert.Callback.RequireRegistered)
	v.SetDefault("security.security_event.delivery.mode", base.Security.SecurityEvent.Delivery.Mode)
	v.SetDefault("security.security_event.delivery.queue.size", base.Security.SecurityEvent.Delivery.Queue.Size)
	v.SetDefault("security.security_event.delivery.queue.overflow_policy", base.Security.SecurityEvent.Delivery.Queue.OverflowPolicy)
	v.SetDefault("security.security_event.delivery.timeout", base.Security.SecurityEvent.Delivery.Timeout)
	v.SetDefault("security.security_event.delivery.retry.max_attempts", base.Security.SecurityEvent.Delivery.Retry.MaxAttempts)
	v.SetDefault("security.security_event.delivery.retry.backoff_initial", base.Security.SecurityEvent.Delivery.Retry.BackoffInitial)
	v.SetDefault("security.security_event.delivery.retry.backoff_max", base.Security.SecurityEvent.Delivery.Retry.BackoffMax)
	v.SetDefault("security.security_event.delivery.circuit_breaker.failure_threshold", base.Security.SecurityEvent.Delivery.CircuitBreaker.FailureThreshold)
	v.SetDefault("security.security_event.delivery.circuit_breaker.open_window", base.Security.SecurityEvent.Delivery.CircuitBreaker.OpenWindow)
	v.SetDefault("security.security_event.delivery.circuit_breaker.half_open_probes", base.Security.SecurityEvent.Delivery.CircuitBreaker.HalfOpenProbes)
	v.SetDefault("security.security_event.severity.default", base.Security.SecurityEvent.Severity.Default)
	v.SetDefault("security.security_event.severity.by_policy_kind", base.Security.SecurityEvent.Severity.ByPolicyKind)
	v.SetDefault("security.security_event.severity.by_reason_code", base.Security.SecurityEvent.Severity.ByReasonCode)
}

func applyContextAssemblerSemanticAliasCompatibility(v *viper.Viper) {
	if v == nil {
		return
	}
	legacyStage2Key := "context_assembler.c" + "a2"
	legacyStage3Key := "context_assembler.c" + "a3"
	mergeSemanticContextAssemblerStage(v, "context_assembler.stage2_routing_and_disclosure", legacyStage2Key)
	mergeSemanticContextAssemblerStage(v, "context_assembler.pressure_compaction_and_swapback", legacyStage3Key)
}

func mergeSemanticContextAssemblerStage(v *viper.Viper, semanticKey string, legacyKey string) {
	semantic := v.GetStringMap(semanticKey)
	if len(semantic) == 0 {
		return
	}
	legacy := v.GetStringMap(legacyKey)
	hasConflict := hasConfigMergeConflict(legacy, semantic)
	v.Set(legacyKey, deepMergeStringAnyMap(legacy, semantic))
	if hasConflict {
		log.Printf(
			"[runtime/config] migration hint: semantic key %q and legacy alias %q both provided with conflicting values; semantic key takes precedence on overlapping fields",
			semanticKey,
			legacyKey,
		)
		return
	}
	log.Printf(
		"[runtime/config] migration hint: semantic key %q mapped through legacy alias %q during migration window compatibility",
		semanticKey,
		legacyKey,
	)
}

func hasConfigMergeConflict(base map[string]any, override map[string]any) bool {
	if len(base) == 0 || len(override) == 0 {
		return false
	}
	for key, overrideValue := range override {
		baseValue, ok := base[key]
		if !ok {
			continue
		}
		baseMap, baseIsMap := asStringAnyMap(baseValue)
		overrideMap, overrideIsMap := asStringAnyMap(overrideValue)
		switch {
		case baseIsMap && overrideIsMap:
			if hasConfigMergeConflict(baseMap, overrideMap) {
				return true
			}
		case baseIsMap != overrideIsMap:
			return true
		default:
			if !equalConfigScalar(baseValue, overrideValue) {
				return true
			}
		}
	}
	return false
}

func equalConfigScalar(left any, right any) bool {
	leftJSON, leftErr := json.Marshal(cloneConfigAny(left))
	rightJSON, rightErr := json.Marshal(cloneConfigAny(right))
	if leftErr == nil && rightErr == nil {
		return string(leftJSON) == string(rightJSON)
	}
	return fmt.Sprint(left) == fmt.Sprint(right)
}

func deepMergeStringAnyMap(base map[string]any, override map[string]any) map[string]any {
	if len(base) == 0 && len(override) == 0 {
		return map[string]any{}
	}
	out := make(map[string]any, len(base)+len(override))
	for key, value := range base {
		out[key] = cloneConfigAny(value)
	}
	for key, value := range override {
		overrideMap, overrideIsMap := asStringAnyMap(value)
		if overrideIsMap {
			baseMap, baseIsMap := asStringAnyMap(out[key])
			if baseIsMap {
				out[key] = deepMergeStringAnyMap(baseMap, overrideMap)
				continue
			}
		}
		out[key] = cloneConfigAny(value)
	}
	return out
}

func asStringAnyMap(raw any) (map[string]any, bool) {
	switch typed := raw.(type) {
	case map[string]any:
		return typed, true
	case map[any]any:
		out := make(map[string]any, len(typed))
		for key, value := range typed {
			name := strings.TrimSpace(fmt.Sprint(key))
			if name == "" {
				continue
			}
			out[name] = value
		}
		return out, true
	default:
		return nil, false
	}
}

func cloneConfigAny(raw any) any {
	switch typed := raw.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, value := range typed {
			out[key] = cloneConfigAny(value)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i := range typed {
			out[i] = cloneConfigAny(typed[i])
		}
		return out
	default:
		return typed
	}
}

func buildConfig(v *viper.Viper) (Config, error) {
	cfg := DefaultConfig()
	cfg.MCP.ActiveProfile = strings.TrimSpace(v.GetString("mcp.active_profile"))
	cfg.Concurrency.LocalMaxWorkers = v.GetInt("concurrency.local_max_workers")
	cfg.Concurrency.LocalQueueSize = v.GetInt("concurrency.local_queue_size")
	cfg.Concurrency.Backpressure = types.BackpressureMode(v.GetString("concurrency.backpressure"))
	cfg.Concurrency.CancelPropagationTimeout = v.GetDuration("concurrency.cancel_propagation_timeout")
	cfg.Concurrency.DropLowPriority.PriorityByTool = normalizePriorityMap(v.GetStringMapString("concurrency.drop_low_priority.priority_by_tool"))
	cfg.Concurrency.DropLowPriority.PriorityByKeyword = normalizePriorityMap(v.GetStringMapString("concurrency.drop_low_priority.priority_by_keyword"))
	cfg.Concurrency.DropLowPriority.DroppablePriorities = normalizeKeywords(v.GetStringSlice("concurrency.drop_low_priority.droppable_priorities"))
	cfg.Diagnostics.MaxCallRecords = v.GetInt("diagnostics.max_call_records")
	cfg.Diagnostics.MaxRunRecords = v.GetInt("diagnostics.max_run_records")
	cfg.Diagnostics.MaxReloadErrors = v.GetInt("diagnostics.max_reload_errors")
	cfg.Diagnostics.MaxSkillRecords = v.GetInt("diagnostics.max_skill_records")
	cardinalityEnabled, err := strictBoolConfigValue(v, "diagnostics.cardinality.enabled")
	if err != nil {
		return Config{}, err
	}
	cfg.Diagnostics.Cardinality.Enabled = cardinalityEnabled
	cfg.Diagnostics.Cardinality.MaxMapEntries = v.GetInt("diagnostics.cardinality.max_map_entries")
	cfg.Diagnostics.Cardinality.MaxListEntries = v.GetInt("diagnostics.cardinality.max_list_entries")
	cfg.Diagnostics.Cardinality.MaxStringBytes = v.GetInt("diagnostics.cardinality.max_string_bytes")
	cfg.Diagnostics.Cardinality.OverflowPolicy = strings.ToLower(strings.TrimSpace(v.GetString("diagnostics.cardinality.overflow_policy")))
	cfg.Diagnostics.TimelineTrend.Enabled = v.GetBool("diagnostics.timeline_trend.enabled")
	cfg.Diagnostics.TimelineTrend.LastNRuns = v.GetInt("diagnostics.timeline_trend.last_n_runs")
	cfg.Diagnostics.TimelineTrend.TimeWindow = v.GetDuration("diagnostics.timeline_trend.time_window")
	cfg.Diagnostics.ContextStage2ExternalTrend.Enabled = v.GetBool("diagnostics.context_stage2_external_trend.enabled")
	cfg.Diagnostics.ContextStage2ExternalTrend.Window = v.GetDuration("diagnostics.context_stage2_external_trend.window")
	cfg.Diagnostics.ContextStage2ExternalTrend.Thresholds.P95LatencyMs = v.GetInt64("diagnostics.context_stage2_external_trend.thresholds.p95_latency_ms")
	cfg.Diagnostics.ContextStage2ExternalTrend.Thresholds.ErrorRate = v.GetFloat64("diagnostics.context_stage2_external_trend.thresholds.error_rate")
	cfg.Diagnostics.ContextStage2ExternalTrend.Thresholds.HitRate = v.GetFloat64("diagnostics.context_stage2_external_trend.thresholds.hit_rate")
	reactEnabled, err := strictBoolConfigValue(v, "runtime.react.enabled")
	if err != nil {
		return Config{}, err
	}
	streamToolDispatchEnabled, err := strictBoolConfigValue(v, "runtime.react.stream_tool_dispatch_enabled")
	if err != nil {
		return Config{}, err
	}
	planNotebookEnabled, err := strictBoolConfigValue(v, "runtime.react.plan_notebook.enabled")
	if err != nil {
		return Config{}, err
	}
	planChangeHookEnabled, err := strictBoolConfigValue(v, "runtime.react.plan_change_hook.enabled")
	if err != nil {
		return Config{}, err
	}
	planNotebookMaxHistory, err := strictIntConfigValue(v, "runtime.react.plan_notebook.max_history")
	if err != nil {
		return Config{}, err
	}
	planChangeHookTimeoutMs, err := strictIntConfigValue(v, "runtime.react.plan_change_hook.timeout_ms")
	if err != nil {
		return Config{}, err
	}
	realtimeProtocolEnabled, err := strictBoolConfigValue(v, "runtime.realtime.protocol.enabled")
	if err != nil {
		return Config{}, err
	}
	realtimeInterruptResumeEnabled, err := strictBoolConfigValue(v, "runtime.realtime.interrupt_resume.enabled")
	if err != nil {
		return Config{}, err
	}
	realtimeMaxBufferedEvents, err := strictIntConfigValue(v, "runtime.realtime.protocol.max_buffered_events")
	if err != nil {
		return Config{}, err
	}
	realtimeResumeCursorTTLMS, err := strictIntConfigValue(v, "runtime.realtime.interrupt_resume.resume_cursor_ttl_ms")
	if err != nil {
		return Config{}, err
	}
	realtimeIdempotencyWindowMS, err := strictIntConfigValue(v, "runtime.realtime.interrupt_resume.idempotency_window_ms")
	if err != nil {
		return Config{}, err
	}
	coordinationRedisDB, err := strictIntConfigValue(v, "runtime.coordination.redis.db")
	if err != nil {
		return Config{}, err
	}
	coordinationRedisDialTimeoutMS, err := strictIntConfigValue(v, "runtime.coordination.redis.dial_timeout_ms")
	if err != nil {
		return Config{}, err
	}
	coordinationRedisOpTimeoutMS, err := strictIntConfigValue(v, "runtime.coordination.redis.op_timeout_ms")
	if err != nil {
		return Config{}, err
	}
	coordinationRedisLeaseTTLMS, err := strictIntConfigValue(v, "runtime.coordination.redis.lease_ttl_ms")
	if err != nil {
		return Config{}, err
	}
	coordinationRedisInflightTimeoutMS, err := strictIntConfigValue(v, "runtime.coordination.redis.inflight_timeout_ms")
	if err != nil {
		return Config{}, err
	}
	contextJITReferenceFirstEnabled, err := strictBoolConfigValue(v, "runtime.context.jit.reference_first.enabled")
	if err != nil {
		return Config{}, err
	}
	contextJITReferenceFirstMaxRefs, err := strictIntConfigValue(v, "runtime.context.jit.reference_first.max_refs")
	if err != nil {
		return Config{}, err
	}
	contextJITReferenceFirstMaxResolveTokens, err := strictIntConfigValue(v, "runtime.context.jit.reference_first.max_resolve_tokens")
	if err != nil {
		return Config{}, err
	}
	contextJITIsolateHandoffEnabled, err := strictBoolConfigValue(v, "runtime.context.jit.isolate_handoff.enabled")
	if err != nil {
		return Config{}, err
	}
	contextJITIsolateHandoffDefaultTTLMS, err := strictIntConfigValue(v, "runtime.context.jit.isolate_handoff.default_ttl_ms")
	if err != nil {
		return Config{}, err
	}
	contextJITIsolateHandoffMinConfidence, err := strictFloatConfigValue(v, "runtime.context.jit.isolate_handoff.min_confidence")
	if err != nil {
		return Config{}, err
	}
	contextJITEditGateEnabled, err := strictBoolConfigValue(v, "runtime.context.jit.edit_gate.enabled")
	if err != nil {
		return Config{}, err
	}
	contextJITEditGateClearAtLeastTokens, err := strictIntConfigValue(v, "runtime.context.jit.edit_gate.clear_at_least_tokens")
	if err != nil {
		return Config{}, err
	}
	contextJITEditGateMinGainRatio, err := strictFloatConfigValue(v, "runtime.context.jit.edit_gate.min_gain_ratio")
	if err != nil {
		return Config{}, err
	}
	contextJITCompaction, err := readRuntimeContextJITCompactionConfig(v)
	if err != nil {
		return Config{}, err
	}
	contextJITSwapBackEnabled, err := strictBoolConfigValue(v, "runtime.context.jit.swap_back.enabled")
	if err != nil {
		return Config{}, err
	}
	contextJITSwapBackMinRelevanceScore, err := strictFloatConfigValue(v, "runtime.context.jit.swap_back.min_relevance_score")
	if err != nil {
		return Config{}, err
	}
	contextJITSwapBackCandidateWindow, err := strictIntConfigValue(v, "runtime.context.jit.swap_back.candidate_window")
	if err != nil {
		return Config{}, err
	}
	contextJITLifecycleTieringEnabled, err := strictBoolConfigValue(v, "runtime.context.jit.lifecycle_tiering.enabled")
	if err != nil {
		return Config{}, err
	}
	contextJITLifecycleTieringHotTTLMS, err := strictIntConfigValue(v, "runtime.context.jit.lifecycle_tiering.hot_ttl_ms")
	if err != nil {
		return Config{}, err
	}
	contextJITLifecycleTieringWarmTTLMS, err := strictIntConfigValue(v, "runtime.context.jit.lifecycle_tiering.warm_ttl_ms")
	if err != nil {
		return Config{}, err
	}
	contextJITLifecycleTieringColdTTLMS, err := strictIntConfigValue(v, "runtime.context.jit.lifecycle_tiering.cold_ttl_ms")
	if err != nil {
		return Config{}, err
	}
	contextJITColdStoreRetentionMaxAgeMS, err := strictIntConfigValue(v, "runtime.context.jit.cold_store.retention.max_age_ms")
	if err != nil {
		return Config{}, err
	}
	contextJITColdStoreRetentionMaxRecords, err := strictIntConfigValue(v, "runtime.context.jit.cold_store.retention.max_records")
	if err != nil {
		return Config{}, err
	}
	contextJITColdStoreQuotaMaxBytes, err := strictIntConfigValue(v, "runtime.context.jit.cold_store.quota.max_bytes")
	if err != nil {
		return Config{}, err
	}
	contextJITColdStoreCleanupEnabled, err := strictBoolConfigValue(v, "runtime.context.jit.cold_store.cleanup.enabled")
	if err != nil {
		return Config{}, err
	}
	contextJITColdStoreCleanupBatchSize, err := strictIntConfigValue(v, "runtime.context.jit.cold_store.cleanup.batch_size")
	if err != nil {
		return Config{}, err
	}
	contextJITColdStoreCompactEnabled, err := strictBoolConfigValue(v, "runtime.context.jit.cold_store.compact.enabled")
	if err != nil {
		return Config{}, err
	}
	contextJITColdStoreCompactMinFragmentationRatio, err := strictFloatConfigValue(v, "runtime.context.jit.cold_store.compact.min_fragmentation_ratio")
	if err != nil {
		return Config{}, err
	}
	cfg.Runtime.React.Enabled = reactEnabled
	cfg.Runtime.React.MaxIterations = v.GetInt("runtime.react.max_iterations")
	cfg.Runtime.React.ToolCallLimit = v.GetInt("runtime.react.tool_call_limit")
	cfg.Runtime.React.StreamToolDispatchEnabled = streamToolDispatchEnabled
	cfg.Runtime.React.OnBudgetExhausted = strings.ToLower(strings.TrimSpace(v.GetString("runtime.react.on_budget_exhausted")))
	cfg.Runtime.React.PlanNotebook.Enabled = planNotebookEnabled
	cfg.Runtime.React.PlanNotebook.MaxHistory = planNotebookMaxHistory
	cfg.Runtime.React.PlanNotebook.OnRecoverConflict = strings.ToLower(strings.TrimSpace(v.GetString("runtime.react.plan_notebook.on_recover_conflict")))
	cfg.Runtime.React.PlanChangeHook.Enabled = planChangeHookEnabled
	cfg.Runtime.React.PlanChangeHook.FailMode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.react.plan_change_hook.fail_mode")))
	cfg.Runtime.React.PlanChangeHook.TimeoutMs = planChangeHookTimeoutMs
	cfg.Runtime.Realtime.Protocol.Enabled = realtimeProtocolEnabled
	cfg.Runtime.Realtime.Protocol.Version = strings.ToLower(strings.TrimSpace(v.GetString("runtime.realtime.protocol.version")))
	cfg.Runtime.Realtime.Protocol.MaxBufferedEvents = realtimeMaxBufferedEvents
	cfg.Runtime.Realtime.InterruptResume.Enabled = realtimeInterruptResumeEnabled
	cfg.Runtime.Realtime.InterruptResume.ResumeCursorTTLMS = realtimeResumeCursorTTLMS
	cfg.Runtime.Realtime.InterruptResume.IdempotencyWindowMS = realtimeIdempotencyWindowMS
	cfg.Runtime.Coordination.Backend = strings.ToLower(strings.TrimSpace(v.GetString("runtime.coordination.backend")))
	cfg.Runtime.Coordination.FileDir = strings.TrimSpace(v.GetString("runtime.coordination.file_dir"))
	cfg.Runtime.Coordination.Redis.Addr = strings.TrimSpace(v.GetString("runtime.coordination.redis.addr"))
	cfg.Runtime.Coordination.Redis.Username = strings.TrimSpace(v.GetString("runtime.coordination.redis.username"))
	cfg.Runtime.Coordination.Redis.Password = v.GetString("runtime.coordination.redis.password")
	cfg.Runtime.Coordination.Redis.DB = coordinationRedisDB
	cfg.Runtime.Coordination.Redis.DialTimeoutMS = coordinationRedisDialTimeoutMS
	cfg.Runtime.Coordination.Redis.OpTimeoutMS = coordinationRedisOpTimeoutMS
	cfg.Runtime.Coordination.Redis.KeyPrefix = strings.TrimSpace(v.GetString("runtime.coordination.redis.key_prefix"))
	cfg.Runtime.Coordination.Redis.LeaseTTLMS = coordinationRedisLeaseTTLMS
	cfg.Runtime.Coordination.Redis.InflightTimeoutMS = coordinationRedisInflightTimeoutMS
	cfg.Runtime.Coordination.MailboxBackend = strings.ToLower(strings.TrimSpace(v.GetString("runtime.coordination.mailbox_backend")))
	cfg.Runtime.Coordination.InstanceRegistry = strings.ToLower(strings.TrimSpace(v.GetString("runtime.coordination.instance_registry")))
	cfg.Runtime.Context.JIT.ReferenceFirst.Enabled = contextJITReferenceFirstEnabled
	cfg.Runtime.Context.JIT.ReferenceFirst.MaxRefs = contextJITReferenceFirstMaxRefs
	cfg.Runtime.Context.JIT.ReferenceFirst.MaxResolveTokens = contextJITReferenceFirstMaxResolveTokens
	cfg.Runtime.Context.JIT.IsolateHandoff.Enabled = contextJITIsolateHandoffEnabled
	cfg.Runtime.Context.JIT.IsolateHandoff.DefaultTTLMS = contextJITIsolateHandoffDefaultTTLMS
	cfg.Runtime.Context.JIT.IsolateHandoff.MinConfidence = contextJITIsolateHandoffMinConfidence
	cfg.Runtime.Context.JIT.EditGate.Enabled = contextJITEditGateEnabled
	cfg.Runtime.Context.JIT.EditGate.ClearAtLeastTokens = contextJITEditGateClearAtLeastTokens
	cfg.Runtime.Context.JIT.EditGate.MinGainRatio = contextJITEditGateMinGainRatio
	cfg.Runtime.Context.JIT.Compaction = contextJITCompaction
	cfg.Runtime.Context.JIT.SwapBack.Enabled = contextJITSwapBackEnabled
	cfg.Runtime.Context.JIT.SwapBack.MinRelevanceScore = contextJITSwapBackMinRelevanceScore
	cfg.Runtime.Context.JIT.SwapBack.RankingStrategy = strings.ToLower(strings.TrimSpace(v.GetString("runtime.context.jit.swap_back.ranking_strategy")))
	cfg.Runtime.Context.JIT.SwapBack.CandidateWindow = contextJITSwapBackCandidateWindow
	cfg.Runtime.Context.JIT.LifecycleTiering.Enabled = contextJITLifecycleTieringEnabled
	cfg.Runtime.Context.JIT.LifecycleTiering.HotTTLMS = contextJITLifecycleTieringHotTTLMS
	cfg.Runtime.Context.JIT.LifecycleTiering.WarmTTLMS = contextJITLifecycleTieringWarmTTLMS
	cfg.Runtime.Context.JIT.LifecycleTiering.ColdTTLMS = contextJITLifecycleTieringColdTTLMS
	cfg.Runtime.Context.JIT.ColdStore.Retention.MaxAgeMS = contextJITColdStoreRetentionMaxAgeMS
	cfg.Runtime.Context.JIT.ColdStore.Retention.MaxRecords = contextJITColdStoreRetentionMaxRecords
	cfg.Runtime.Context.JIT.ColdStore.Quota.MaxBytes = contextJITColdStoreQuotaMaxBytes
	cfg.Runtime.Context.JIT.ColdStore.Cleanup.Enabled = contextJITColdStoreCleanupEnabled
	cfg.Runtime.Context.JIT.ColdStore.Cleanup.BatchSize = contextJITColdStoreCleanupBatchSize
	cfg.Runtime.Context.JIT.ColdStore.Compact.Enabled = contextJITColdStoreCompactEnabled
	cfg.Runtime.Context.JIT.ColdStore.Compact.MinFragmentationRatio = contextJITColdStoreCompactMinFragmentationRatio
	readinessEnabled, err := strictBoolConfigValue(v, "runtime.readiness.enabled")
	if err != nil {
		return Config{}, err
	}
	readinessStrict, err := strictBoolConfigValue(v, "runtime.readiness.strict")
	if err != nil {
		return Config{}, err
	}
	remoteProbeEnabled, err := strictBoolConfigValue(v, "runtime.readiness.remote_probe_enabled")
	if err != nil {
		return Config{}, err
	}
	admissionEnabled, err := strictBoolConfigValue(v, "runtime.readiness.admission.enabled")
	if err != nil {
		return Config{}, err
	}
	cfg.Runtime.Readiness.Enabled = readinessEnabled
	cfg.Runtime.Readiness.Strict = readinessStrict
	cfg.Runtime.Readiness.RemoteProbeEnabled = remoteProbeEnabled
	cfg.Runtime.Readiness.Admission.Enabled = admissionEnabled
	cfg.Runtime.Readiness.Admission.Mode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.readiness.admission.mode")))
	cfg.Runtime.Readiness.Admission.BlockOn = strings.ToLower(strings.TrimSpace(v.GetString("runtime.readiness.admission.block_on")))
	cfg.Runtime.Readiness.Admission.DegradedPolicy = strings.ToLower(strings.TrimSpace(v.GetString("runtime.readiness.admission.degraded_policy")))
	cfg.Runtime.ProviderCatalog, err = buildProviderCatalogConfig(v, cfg.Runtime.ProviderCatalog)
	if err != nil {
		return Config{}, err
	}
	admissionDegradePolicyEnabled, err := strictBoolConfigValue(v, "runtime.admission.degrade_policy.enabled")
	if err != nil {
		return Config{}, err
	}
	stateSnapshotEnabled, err := strictBoolConfigValue(v, "runtime.state.snapshot.enabled")
	if err != nil {
		return Config{}, err
	}
	sessionStateEnabled, err := strictBoolConfigValue(v, "runtime.session.state.enabled")
	if err != nil {
		return Config{}, err
	}
	stateSnapshotCompatWindow, err := strictIntConfigValue(v, "runtime.state.snapshot.compat_window")
	if err != nil {
		return Config{}, err
	}
	snapshotEntropyRetentionMaxSnapshots, err := strictIntConfigValue(v, "runtime.state.snapshot.entropy.retention.max_snapshots")
	if err != nil {
		return Config{}, err
	}
	snapshotEntropyQuotaMaxBytes, err := strictIntConfigValue(v, "runtime.state.snapshot.entropy.quota.max_bytes")
	if err != nil {
		return Config{}, err
	}
	snapshotEntropyCleanupEnabled, err := strictBoolConfigValue(v, "runtime.state.snapshot.entropy.cleanup.enabled")
	if err != nil {
		return Config{}, err
	}
	snapshotEntropyCleanupBatchSize, err := strictIntConfigValue(v, "runtime.state.snapshot.entropy.cleanup.batch_size")
	if err != nil {
		return Config{}, err
	}
	hooksEnabled, err := strictBoolConfigValue(v, "runtime.hooks.enabled")
	if err != nil {
		return Config{}, err
	}
	toolMiddlewareEnabled, err := strictBoolConfigValue(v, "runtime.tool_middleware.enabled")
	if err != nil {
		return Config{}, err
	}
	skillPreprocessEnabled, err := strictBoolConfigValue(v, "runtime.skill.preprocess.enabled")
	if err != nil {
		return Config{}, err
	}
	cfg.Runtime.Admission.Budget.Cost.DegradeThreshold = v.GetFloat64("runtime.admission.budget.cost.degrade_threshold")
	cfg.Runtime.Admission.Budget.Cost.HardThreshold = v.GetFloat64("runtime.admission.budget.cost.hard_threshold")
	cfg.Runtime.Admission.Budget.Latency.DegradeThreshold = v.GetDuration("runtime.admission.budget.latency.degrade_threshold")
	cfg.Runtime.Admission.Budget.Latency.HardThreshold = v.GetDuration("runtime.admission.budget.latency.hard_threshold")
	cfg.Runtime.Admission.DegradePolicy.Enabled = admissionDegradePolicyEnabled
	cfg.Runtime.Admission.DegradePolicy.ActionOrder = normalizeOrderedKeywords(v.GetStringSlice("runtime.admission.degrade_policy.action_order"))
	cfg.Runtime.Admission.DegradePolicy.ConflictPolicy = strings.ToLower(strings.TrimSpace(v.GetString("runtime.admission.degrade_policy.conflict_policy")))
	cfg.Runtime.State.Snapshot.Enabled = stateSnapshotEnabled
	cfg.Runtime.State.Snapshot.RestoreMode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.state.snapshot.restore_mode")))
	cfg.Runtime.State.Snapshot.CompatWindow = stateSnapshotCompatWindow
	cfg.Runtime.State.Snapshot.SchemaVersion = strings.ToLower(strings.TrimSpace(v.GetString("runtime.state.snapshot.schema_version")))
	cfg.Runtime.State.Snapshot.Entropy.Retention.MaxSnapshots = snapshotEntropyRetentionMaxSnapshots
	cfg.Runtime.State.Snapshot.Entropy.Quota.MaxBytes = snapshotEntropyQuotaMaxBytes
	cfg.Runtime.State.Snapshot.Entropy.Cleanup.Enabled = snapshotEntropyCleanupEnabled
	cfg.Runtime.State.Snapshot.Entropy.Cleanup.BatchSize = snapshotEntropyCleanupBatchSize
	cfg.Runtime.Session.State.Enabled = sessionStateEnabled
	cfg.Runtime.Session.State.PartialRestorePolicy = strings.ToLower(strings.TrimSpace(v.GetString("runtime.session.state.partial_restore_policy")))
	cfg.Runtime.Hooks.Enabled = hooksEnabled
	cfg.Runtime.Hooks.Phases = normalizeRuntimeHookPhases(v.GetStringSlice("runtime.hooks.phases"))
	cfg.Runtime.Hooks.FailMode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.hooks.fail_mode")))
	cfg.Runtime.Hooks.Timeout = v.GetDuration("runtime.hooks.timeout")
	cfg.Runtime.ToolMiddleware.Enabled = toolMiddlewareEnabled
	cfg.Runtime.ToolMiddleware.Timeout = v.GetDuration("runtime.tool_middleware.timeout")
	cfg.Runtime.ToolMiddleware.FailMode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.tool_middleware.fail_mode")))
	cfg.Runtime.Skill.Discovery.Mode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.skill.discovery.mode")))
	cfg.Runtime.Skill.Discovery.Roots = normalizeRuntimeSkillDiscoveryRoots(v.GetStringSlice("runtime.skill.discovery.roots"))
	cfg.Runtime.Skill.Discovery.AncestorLayers = v.GetBool("runtime.skill.discovery.ancestor_layers")
	cfg.Runtime.Skill.Discovery.MaxLayerDepth = v.GetInt("runtime.skill.discovery.max_layer_depth")
	cfg.Runtime.Skill.Discovery.GlobalRoot = strings.TrimSpace(v.GetString("runtime.skill.discovery.global_root"))
	cfg.Runtime.Skill.Preprocess.Enabled = skillPreprocessEnabled
	cfg.Runtime.Skill.Preprocess.Phase = strings.ToLower(strings.TrimSpace(v.GetString("runtime.skill.preprocess.phase")))
	cfg.Runtime.Skill.Preprocess.FailMode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.skill.preprocess.fail_mode")))
	cfg.Runtime.Skill.BundleMapping.PromptMode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.skill.bundle_mapping.prompt_mode")))
	cfg.Runtime.Skill.BundleMapping.WhitelistMode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.skill.bundle_mapping.whitelist_mode")))
	cfg.Runtime.Skill.BundleMapping.ConflictPolicy = strings.ToLower(strings.TrimSpace(v.GetString("runtime.skill.bundle_mapping.conflict_policy")))
	arbitrationVersionEnabled, err := strictBoolConfigValue(v, "runtime.arbitration.version.enabled")
	if err != nil {
		return Config{}, err
	}
	cfg.Runtime.Arbitration.Version.Enabled = arbitrationVersionEnabled
	cfg.Runtime.Arbitration.Version.Default = strings.ToLower(strings.TrimSpace(v.GetString("runtime.arbitration.version.default")))
	cfg.Runtime.Arbitration.Version.CompatWindow = v.GetInt("runtime.arbitration.version.compat_window")
	cfg.Runtime.Arbitration.Version.OnUnsupported = strings.ToLower(strings.TrimSpace(v.GetString("runtime.arbitration.version.on_unsupported")))
	cfg.Runtime.Arbitration.Version.OnMismatch = strings.ToLower(strings.TrimSpace(v.GetString("runtime.arbitration.version.on_mismatch")))
	policyCfg, err := buildRuntimePolicyConfig(v)
	if err != nil {
		return Config{}, err
	}
	cfg.Runtime.Policy = policyCfg
	cfg.Runtime.OperationProfiles.DefaultProfile = strings.ToLower(strings.TrimSpace(v.GetString("runtime.operation_profiles.default_profile")))
	cfg.Runtime.OperationProfiles.Legacy.Timeout = v.GetDuration("runtime.operation_profiles.legacy.timeout")
	cfg.Runtime.OperationProfiles.Interactive.Timeout = v.GetDuration("runtime.operation_profiles.interactive.timeout")
	cfg.Runtime.OperationProfiles.Background.Timeout = v.GetDuration("runtime.operation_profiles.background.timeout")
	cfg.Runtime.OperationProfiles.Batch.Timeout = v.GetDuration("runtime.operation_profiles.batch.timeout")
	exportEnabled, err := strictBoolConfigValue(v, "runtime.observability.export.enabled")
	if err != nil {
		return Config{}, err
	}
	traceOTelEnabled, err := strictBoolConfigValue(v, "runtime.observability.tracing.otel.enabled")
	if err != nil {
		return Config{}, err
	}
	evalAgentEnabled, err := strictBoolConfigValue(v, "runtime.eval.agent.enabled")
	if err != nil {
		return Config{}, err
	}
	evalResumeEnabled, err := strictBoolConfigValue(v, "runtime.eval.execution.resume.enabled")
	if err != nil {
		return Config{}, err
	}
	evalExtensionEnabled, err := strictBoolConfigValue(v, "runtime.eval.extension.enabled")
	if err != nil {
		return Config{}, err
	}
	evalExtensionRequireApproval, err := strictBoolConfigValue(v, "runtime.eval.extension.require_approval")
	if err != nil {
		return Config{}, err
	}
	bundleEnabled, err := strictBoolConfigValue(v, "runtime.diagnostics.bundle.enabled")
	if err != nil {
		return Config{}, err
	}
	exportMaxBatchSize, err := strictIntConfigValue(v, "runtime.observability.export.max_batch_size")
	if err != nil {
		return Config{}, err
	}
	cfg.Runtime.Observability.Export.Enabled = exportEnabled
	cfg.Runtime.Observability.Export.Profile = strings.ToLower(strings.TrimSpace(v.GetString("runtime.observability.export.profile")))
	cfg.Runtime.Observability.Export.Endpoint = strings.TrimSpace(v.GetString("runtime.observability.export.endpoint"))
	cfg.Runtime.Observability.Export.QueueCapacity = v.GetInt("runtime.observability.export.queue_capacity")
	cfg.Runtime.Observability.Export.MaxBatchSize = exportMaxBatchSize
	cfg.Runtime.Observability.Export.MaxFlushLatency = v.GetDuration("runtime.observability.export.max_flush_latency")
	cfg.Runtime.Observability.Export.OnError = strings.ToLower(strings.TrimSpace(v.GetString("runtime.observability.export.on_error")))
	cfg.Runtime.Observability.Tracing.OTel.Enabled = traceOTelEnabled
	cfg.Runtime.Observability.Tracing.OTel.Protocol = strings.ToLower(strings.TrimSpace(v.GetString("runtime.observability.tracing.otel.protocol")))
	cfg.Runtime.Observability.Tracing.OTel.Endpoint = strings.TrimSpace(v.GetString("runtime.observability.tracing.otel.endpoint"))
	cfg.Runtime.Observability.Tracing.OTel.SampleRatio = v.GetFloat64("runtime.observability.tracing.otel.sample_ratio")
	cfg.Runtime.Observability.Tracing.OTel.ExportTimeout = v.GetDuration("runtime.observability.tracing.otel.export_timeout")
	cfg.Runtime.Observability.Tracing.OTel.SchemaVersion = strings.ToLower(strings.TrimSpace(v.GetString("runtime.observability.tracing.otel.schema_version")))
	cfg.Runtime.Observability.Tracing.OTel.OnError = strings.ToLower(strings.TrimSpace(v.GetString("runtime.observability.tracing.otel.on_error")))
	tracingResourceAttrs := normalizeStringMap(v.GetStringMapString("runtime.observability.tracing.otel.resource_attributes"))
	if len(tracingResourceAttrs) == 0 {
		resourceAttrRaw := strings.TrimSpace(v.GetString("runtime.observability.tracing.otel.resource_attributes"))
		if resourceAttrRaw != "" {
			parsedResourceAttrs, parseErr := parseDelimitedStringMap(resourceAttrRaw, "runtime.observability.tracing.otel.resource_attributes")
			if parseErr != nil {
				return Config{}, parseErr
			}
			tracingResourceAttrs = parsedResourceAttrs
		}
	}
	cfg.Runtime.Observability.Tracing.OTel.ResourceAttributes = tracingResourceAttrs
	cfg.Runtime.Eval.Agent.Enabled = evalAgentEnabled
	cfg.Runtime.Eval.Agent.SuiteID = strings.TrimSpace(v.GetString("runtime.eval.agent.suite_id"))
	cfg.Runtime.Eval.Agent.TaskSuccessThreshold = v.GetFloat64("runtime.eval.agent.task_success_threshold")
	cfg.Runtime.Eval.Agent.ToolCorrectnessThreshold = v.GetFloat64("runtime.eval.agent.tool_correctness_threshold")
	cfg.Runtime.Eval.Agent.DenyInterceptAccuracyThreshold = v.GetFloat64("runtime.eval.agent.deny_intercept_accuracy_threshold")
	cfg.Runtime.Eval.Agent.CostBudgetThreshold = v.GetFloat64("runtime.eval.agent.cost_budget_threshold")
	cfg.Runtime.Eval.Agent.LatencyBudgetThreshold = v.GetDuration("runtime.eval.agent.latency_budget_threshold")
	cfg.Runtime.Eval.Execution.Mode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.eval.execution.mode")))
	cfg.Runtime.Eval.Execution.Shard.Total = v.GetInt("runtime.eval.execution.shard.total")
	cfg.Runtime.Eval.Execution.Retry.MaxAttempts = v.GetInt("runtime.eval.execution.retry.max_attempts")
	cfg.Runtime.Eval.Execution.Resume.Enabled = evalResumeEnabled
	cfg.Runtime.Eval.Execution.Resume.MaxCount = v.GetInt("runtime.eval.execution.resume.max_count")
	cfg.Runtime.Eval.Execution.Aggregation = strings.ToLower(strings.TrimSpace(v.GetString("runtime.eval.execution.aggregation")))
	cfg.Runtime.Eval.Extension.Enabled, cfg.Runtime.Eval.Extension.RequireApproval = evalExtensionEnabled, evalExtensionRequireApproval
	cfg.Runtime.Eval.Extension.CorpusVersion = strings.ToLower(strings.TrimSpace(v.GetString("runtime.eval.extension.corpus_version")))
	cfg.Runtime.Hooks = normalizeRuntimeHooksConfig(cfg.Runtime.Hooks)
	cfg.Runtime.ToolMiddleware = normalizeRuntimeToolMiddlewareConfig(cfg.Runtime.ToolMiddleware)
	cfg.Runtime.Skill = normalizeRuntimeSkillConfig(cfg.Runtime.Skill)
	cfg.Runtime.Observability = normalizeRuntimeObservabilityConfig(cfg.Runtime.Observability)
	cfg.Runtime.Eval = normalizeRuntimeEvalConfig(cfg.Runtime.Eval)
	cfg.Runtime.Diagnostics.Bundle.Enabled = bundleEnabled
	cfg.Runtime.Diagnostics.Bundle.OutputDir = strings.TrimSpace(v.GetString("runtime.diagnostics.bundle.output_dir"))
	cfg.Runtime.Diagnostics.Bundle.MaxSizeMB = v.GetInt("runtime.diagnostics.bundle.max_size_mb")
	cfg.Runtime.Diagnostics.Bundle.IncludeSections = normalizeRuntimeDiagnosticsBundleSections(v.GetStringSlice("runtime.diagnostics.bundle.include_sections"))
	cfg.Runtime.Memory.Mode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.memory.mode")))
	cfg.Runtime.Memory.External.Provider = strings.ToLower(strings.TrimSpace(v.GetString("runtime.memory.external.provider")))
	cfg.Runtime.Memory.External.Profile = strings.ToLower(strings.TrimSpace(v.GetString("runtime.memory.external.profile")))
	cfg.Runtime.Memory.External.ContractVersion = strings.ToLower(strings.TrimSpace(v.GetString("runtime.memory.external.contract_version")))
	cfg.Runtime.Memory.Builtin.RootDir = strings.TrimSpace(v.GetString("runtime.memory.builtin.root_dir"))
	memoryCompactionEnabled, err := strictBoolConfigValue(v, "runtime.memory.builtin.compaction.enabled")
	if err != nil {
		return Config{}, err
	}
	cfg.Runtime.Memory.Builtin.Compaction.Enabled = memoryCompactionEnabled
	cfg.Runtime.Memory.Builtin.Compaction.MinOps = v.GetInt("runtime.memory.builtin.compaction.min_ops")
	cfg.Runtime.Memory.Builtin.Compaction.MaxWALBytes = v.GetInt64("runtime.memory.builtin.compaction.max_wal_bytes")
	cfg.Runtime.Memory.Builtin.Compaction.FsyncBatchSize = v.GetInt("runtime.memory.builtin.compaction.fsync_batch_size")
	cfg.Runtime.Memory.Fallback.Policy = strings.ToLower(strings.TrimSpace(v.GetString("runtime.memory.fallback.policy")))
	scopeAllowOverride, err := strictBoolConfigValue(v, "runtime.memory.scope.allow_override")
	if err != nil {
		return Config{}, err
	}
	ttlEnabled, err := strictBoolConfigValue(v, "runtime.memory.lifecycle.ttl_enabled")
	if err != nil {
		return Config{}, err
	}
	searchHybridEnabled, err := strictBoolConfigValue(v, "runtime.memory.search.hybrid.enabled")
	if err != nil {
		return Config{}, err
	}
	searchRerankEnabled, err := strictBoolConfigValue(v, "runtime.memory.search.rerank.enabled")
	if err != nil {
		return Config{}, err
	}
	searchTemporalDecayEnabled, err := strictBoolConfigValue(v, "runtime.memory.search.temporal_decay.enabled")
	if err != nil {
		return Config{}, err
	}
	cfg.Runtime.Memory.Scope.Default = strings.ToLower(strings.TrimSpace(v.GetString("runtime.memory.scope.default")))
	cfg.Runtime.Memory.Scope.Allowed = normalizeKeywords(v.GetStringSlice("runtime.memory.scope.allowed"))
	cfg.Runtime.Memory.Scope.AllowOverride = scopeAllowOverride
	cfg.Runtime.Memory.Scope.GlobalNamespace = strings.TrimSpace(v.GetString("runtime.memory.scope.global_namespace"))
	cfg.Runtime.Memory.WriteMode.Mode = strings.ToLower(strings.TrimSpace(v.GetString("runtime.memory.write_mode")))
	cfg.Runtime.Memory.WriteMode.AutomaticWindow = v.GetDuration("runtime.memory.write_mode.automatic_window")
	cfg.Runtime.Memory.WriteMode.AgenticWindow = v.GetDuration("runtime.memory.write_mode.agentic_window")
	cfg.Runtime.Memory.WriteMode.IdempotencyWindow = v.GetDuration("runtime.memory.write_mode.idempotency_window")
	cfg.Runtime.Memory.InjectionBudget.MaxRecords = v.GetInt("runtime.memory.injection_budget.max_records")
	cfg.Runtime.Memory.InjectionBudget.MaxBytes = v.GetInt("runtime.memory.injection_budget.max_bytes")
	cfg.Runtime.Memory.InjectionBudget.TruncatePolicy = strings.ToLower(strings.TrimSpace(v.GetString("runtime.memory.injection_budget.truncate_policy")))
	cfg.Runtime.Memory.Lifecycle.RetentionDays = v.GetInt("runtime.memory.lifecycle.retention_days")
	cfg.Runtime.Memory.Lifecycle.TTLEnabled = ttlEnabled
	cfg.Runtime.Memory.Lifecycle.TTL = v.GetDuration("runtime.memory.lifecycle.ttl")
	cfg.Runtime.Memory.Lifecycle.ForgetScopeAllow = normalizeKeywords(v.GetStringSlice("runtime.memory.lifecycle.forget_scope_allow"))
	cfg.Runtime.Memory.Search.Hybrid.Enabled = searchHybridEnabled
	cfg.Runtime.Memory.Search.Hybrid.KeywordWeight = v.GetFloat64("runtime.memory.search.hybrid.keyword_weight")
	cfg.Runtime.Memory.Search.Hybrid.VectorWeight = v.GetFloat64("runtime.memory.search.hybrid.vector_weight")
	cfg.Runtime.Memory.Search.Rerank.Enabled = searchRerankEnabled
	cfg.Runtime.Memory.Search.Rerank.MaxCandidates = v.GetInt("runtime.memory.search.rerank.max_candidates")
	cfg.Runtime.Memory.Search.TemporalDecay.Enabled = searchTemporalDecayEnabled
	cfg.Runtime.Memory.Search.TemporalDecay.HalfLife = v.GetDuration("runtime.memory.search.temporal_decay.half_life")
	cfg.Runtime.Memory.Search.TemporalDecay.MaxBoostRate = v.GetFloat64("runtime.memory.search.temporal_decay.max_boost_rate")
	cfg.Runtime.Memory.Search.IndexUpdatePolicy = strings.ToLower(strings.TrimSpace(v.GetString("runtime.memory.search.index_update_policy")))
	cfg.Runtime.Memory.Search.DriftRecoveryPolicy = strings.ToLower(strings.TrimSpace(v.GetString("runtime.memory.search.drift_recovery_policy")))
	adapterHealthEnabled, err := strictBoolConfigValue(v, "adapter.health.enabled")
	if err != nil {
		return Config{}, err
	}
	adapterHealthStrict, err := strictBoolConfigValue(v, "adapter.health.strict")
	if err != nil {
		return Config{}, err
	}
	adapterHealthBackoffEnabled, err := strictBoolConfigValue(v, "adapter.health.backoff.enabled")
	if err != nil {
		return Config{}, err
	}
	adapterHealthCircuitEnabled, err := strictBoolConfigValue(v, "adapter.health.circuit.enabled")
	if err != nil {
		return Config{}, err
	}
	adapterAllowlistEnabled, err := strictBoolConfigValue(v, "adapter.allowlist.enabled")
	if err != nil {
		return Config{}, err
	}
	cfg.Adapter.Health.Enabled = adapterHealthEnabled
	cfg.Adapter.Health.Strict = adapterHealthStrict
	cfg.Adapter.Health.ProbeTimeout = v.GetDuration("adapter.health.probe_timeout")
	cfg.Adapter.Health.CacheTTL = v.GetDuration("adapter.health.cache_ttl")
	cfg.Adapter.Health.Backoff.Enabled = adapterHealthBackoffEnabled
	cfg.Adapter.Health.Backoff.Initial = v.GetDuration("adapter.health.backoff.initial")
	cfg.Adapter.Health.Backoff.Max = v.GetDuration("adapter.health.backoff.max")
	cfg.Adapter.Health.Backoff.Multiplier = v.GetFloat64("adapter.health.backoff.multiplier")
	cfg.Adapter.Health.Backoff.JitterRatio = v.GetFloat64("adapter.health.backoff.jitter_ratio")
	cfg.Adapter.Health.Circuit.Enabled = adapterHealthCircuitEnabled
	cfg.Adapter.Health.Circuit.FailureThreshold = v.GetInt("adapter.health.circuit.failure_threshold")
	cfg.Adapter.Health.Circuit.OpenDuration = v.GetDuration("adapter.health.circuit.open_duration")
	cfg.Adapter.Health.Circuit.HalfOpenMaxProbe = v.GetInt("adapter.health.circuit.half_open_max_probe")
	cfg.Adapter.Health.Circuit.HalfOpenSuccessThreshold = v.GetInt("adapter.health.circuit.half_open_success_threshold")
	cfg.Adapter.Allowlist.Enabled = adapterAllowlistEnabled
	cfg.Adapter.Allowlist.EnforcementMode = strings.ToLower(strings.TrimSpace(v.GetString("adapter.allowlist.enforcement_mode")))
	cfg.Adapter.Allowlist.Entries = normalizeAdapterAllowlistEntries(v.Get("adapter.allowlist.entries"))
	cfg.Adapter.Allowlist.OnUnknownSignature = strings.ToLower(strings.TrimSpace(v.GetString("adapter.allowlist.on_unknown_signature")))
	cfg.Reload.Enabled = v.GetBool("reload.enabled")
	cfg.Reload.Debounce = v.GetDuration("reload.debounce")
	cfg.ProviderFallback.Enabled = v.GetBool("provider_fallback.enabled")
	cfg.ProviderFallback.Providers = normalizeProviders(v.GetStringSlice("provider_fallback.providers"))
	cfg.ProviderFallback.DiscoveryTimeout = v.GetDuration("provider_fallback.discovery_timeout")
	cfg.ProviderFallback.DiscoveryCacheTTL = v.GetDuration("provider_fallback.discovery_cache_ttl")
	cfg.Composer.Collab.Enabled = v.GetBool("composer.collab.enabled")
	cfg.Composer.Collab.DefaultAggregation = strings.ToLower(strings.TrimSpace(v.GetString("composer.collab.default_aggregation")))
	cfg.Composer.Collab.FailurePolicy = strings.ToLower(strings.TrimSpace(v.GetString("composer.collab.failure_policy")))
	cfg.Composer.Collab.Retry.Enabled = v.GetBool("composer.collab.retry.enabled")
	cfg.Composer.Collab.Retry.MaxAttempts = v.GetInt("composer.collab.retry.max_attempts")
	cfg.Composer.Collab.Retry.BackoffInitial = v.GetDuration("composer.collab.retry.backoff_initial")
	cfg.Composer.Collab.Retry.BackoffMax = v.GetDuration("composer.collab.retry.backoff_max")
	cfg.Composer.Collab.Retry.Multiplier = v.GetFloat64("composer.collab.retry.multiplier")
	cfg.Composer.Collab.Retry.JitterRatio = v.GetFloat64("composer.collab.retry.jitter_ratio")
	cfg.Composer.Collab.Retry.RetryOn = strings.ToLower(strings.TrimSpace(v.GetString("composer.collab.retry.retry_on")))
	cfg.Teams.Enabled = v.GetBool("teams.enabled")
	cfg.Teams.DefaultStrategy = strings.ToLower(strings.TrimSpace(v.GetString("teams.default_strategy")))
	cfg.Teams.TaskTimeout = v.GetDuration("teams.task_timeout")
	cfg.Teams.Parallel.MaxWorkers = v.GetInt("teams.parallel.max_workers")
	cfg.Teams.Vote.TieBreak = strings.ToLower(strings.TrimSpace(v.GetString("teams.vote.tie_break")))
	cfg.Teams.Remote.Enabled = v.GetBool("teams.remote.enabled")
	cfg.Teams.Remote.RequirePeerID = v.GetBool("teams.remote.require_peer_id")
	cfg.Workflow.Enabled = v.GetBool("workflow.enabled")
	cfg.Workflow.PlannerValidationMode = strings.ToLower(strings.TrimSpace(v.GetString("workflow.planner_validation_mode")))
	cfg.Workflow.DefaultStepTimeout = v.GetDuration("workflow.default_step_timeout")
	cfg.Workflow.CheckpointBackend = strings.ToLower(strings.TrimSpace(v.GetString("workflow.checkpoint_backend")))
	cfg.Workflow.CheckpointPath = strings.TrimSpace(v.GetString("workflow.checkpoint_path"))
	cfg.Workflow.GraphComposability.Enabled = v.GetBool("workflow.graph_composability.enabled")
	cfg.Workflow.Remote.Enabled = v.GetBool("workflow.remote.enabled")
	cfg.Workflow.Remote.RequirePeerID = v.GetBool("workflow.remote.require_peer_id")
	cfg.Workflow.Remote.DefaultRetryMaxAttempts = v.GetInt("workflow.remote.default_retry_max_attempts")
	cfg.A2A.Enabled = v.GetBool("a2a.enabled")
	cfg.A2A.ClientTimeout = v.GetDuration("a2a.client_timeout")
	cfg.A2A.Delivery.Mode = strings.ToLower(strings.TrimSpace(v.GetString("a2a.delivery.mode")))
	cfg.A2A.Delivery.FallbackMode = strings.ToLower(strings.TrimSpace(v.GetString("a2a.delivery.fallback_mode")))
	cfg.A2A.Delivery.CallbackRetry.MaxAttempts = v.GetInt("a2a.delivery.callback_retry.max_attempts")
	cfg.A2A.Delivery.CallbackRetry.Backoff = v.GetDuration("a2a.delivery.callback_retry.backoff")
	cfg.A2A.Delivery.SSEReconnect.MaxAttempts = v.GetInt("a2a.delivery.sse_reconnect.max_attempts")
	cfg.A2A.Delivery.SSEReconnect.Backoff = v.GetDuration("a2a.delivery.sse_reconnect.backoff")
	cfg.A2A.Card.VersionPolicy.Mode = strings.ToLower(strings.TrimSpace(v.GetString("a2a.card.version_policy.mode")))
	cfg.A2A.Card.VersionPolicy.MinSupportedMinor = v.GetInt("a2a.card.version_policy.min_supported_minor")
	cfg.A2A.CapabilityDiscovery.Enabled = v.GetBool("a2a.capability_discovery.enabled")
	cfg.A2A.CapabilityDiscovery.RequireAll = v.GetBool("a2a.capability_discovery.require_all")
	cfg.A2A.CapabilityDiscovery.MaxCandidates = v.GetInt("a2a.capability_discovery.max_candidates")
	cfg.A2A.AsyncReporting.Enabled = v.GetBool("a2a.async_reporting.enabled")
	cfg.A2A.AsyncReporting.Sink = strings.ToLower(strings.TrimSpace(v.GetString("a2a.async_reporting.sink")))
	cfg.A2A.AsyncReporting.Retry.MaxAttempts = v.GetInt("a2a.async_reporting.retry.max_attempts")
	cfg.A2A.AsyncReporting.Retry.BackoffInitial = v.GetDuration("a2a.async_reporting.retry.backoff_initial")
	cfg.A2A.AsyncReporting.Retry.BackoffMax = v.GetDuration("a2a.async_reporting.retry.backoff_max")
	cfg.Mailbox.Enabled = v.GetBool("mailbox.enabled")
	cfg.Mailbox.Backend = strings.ToLower(strings.TrimSpace(v.GetString("mailbox.backend")))
	cfg.Mailbox.Path = strings.TrimSpace(v.GetString("mailbox.path"))
	cfg.Mailbox.Persistence.Debounce = v.GetDuration("mailbox.persistence.debounce")
	cfg.Mailbox.Persistence.BatchSize = v.GetInt("mailbox.persistence.batch_size")
	cfg.Mailbox.Retry.MaxAttempts = v.GetInt("mailbox.retry.max_attempts")
	cfg.Mailbox.Retry.BackoffInitial = v.GetDuration("mailbox.retry.backoff_initial")
	cfg.Mailbox.Retry.BackoffMax = v.GetDuration("mailbox.retry.backoff_max")
	cfg.Mailbox.Retry.JitterRatio = v.GetFloat64("mailbox.retry.jitter_ratio")
	cfg.Mailbox.TTL = v.GetDuration("mailbox.ttl")
	cfg.Mailbox.DLQ.Enabled = v.GetBool("mailbox.dlq.enabled")
	cfg.Mailbox.Query.PageSizeDefault = v.GetInt("mailbox.query.page_size_default")
	cfg.Mailbox.Query.PageSizeMax = v.GetInt("mailbox.query.page_size_max")
	cfg.Mailbox.Worker.Enabled = v.GetBool("mailbox.worker.enabled")
	cfg.Mailbox.Worker.PollInterval = v.GetDuration("mailbox.worker.poll_interval")
	cfg.Mailbox.Worker.HandlerErrorPolicy = strings.ToLower(strings.TrimSpace(v.GetString("mailbox.worker.handler_error_policy")))
	cfg.Mailbox.Worker.InflightTimeout = v.GetDuration("mailbox.worker.inflight_timeout")
	cfg.Mailbox.Worker.HeartbeatInterval = v.GetDuration("mailbox.worker.heartbeat_interval")
	cfg.Mailbox.Worker.ReclaimOnConsume = v.GetBool("mailbox.worker.reclaim_on_consume")
	cfg.Mailbox.Worker.PanicPolicy = strings.ToLower(strings.TrimSpace(v.GetString("mailbox.worker.panic_policy")))
	cfg.Scheduler.Enabled = v.GetBool("scheduler.enabled")
	cfg.Scheduler.Backend = strings.ToLower(strings.TrimSpace(v.GetString("scheduler.backend")))
	cfg.Scheduler.Path = strings.TrimSpace(v.GetString("scheduler.path"))
	cfg.Scheduler.Persistence.Debounce = v.GetDuration("scheduler.persistence.debounce")
	cfg.Scheduler.Persistence.BatchSize = v.GetInt("scheduler.persistence.batch_size")
	cfg.Scheduler.LeaseTimeout = v.GetDuration("scheduler.lease_timeout")
	cfg.Scheduler.HeartbeatInterval = v.GetDuration("scheduler.heartbeat_interval")
	cfg.Scheduler.QueueLimit = v.GetInt("scheduler.queue_limit")
	cfg.Scheduler.RetryMaxAttempts = v.GetInt("scheduler.retry_max_attempts")
	cfg.Scheduler.QoS.Mode = strings.ToLower(strings.TrimSpace(v.GetString("scheduler.qos.mode")))
	cfg.Scheduler.QoS.Fairness.MaxConsecutiveClaimsPerPriority = v.GetInt("scheduler.qos.fairness.max_consecutive_claims_per_priority")
	cfg.Scheduler.TaskBoard.Control.Enabled = v.GetBool("scheduler.task_board.control.enabled")
	cfg.Scheduler.TaskBoard.Control.MaxManualRetryPerTask = v.GetInt("scheduler.task_board.control.max_manual_retry_per_task")
	cfg.Scheduler.AsyncAwait.ReportTimeout = v.GetDuration("scheduler.async_await.report_timeout")
	cfg.Scheduler.AsyncAwait.LateReportPolicy = strings.ToLower(strings.TrimSpace(v.GetString("scheduler.async_await.late_report_policy")))
	cfg.Scheduler.AsyncAwait.TimeoutTerminal = strings.ToLower(strings.TrimSpace(v.GetString("scheduler.async_await.timeout_terminal")))
	cfg.Scheduler.AsyncAwait.Reconcile.Enabled = v.GetBool("scheduler.async_await.reconcile.enabled")
	cfg.Scheduler.AsyncAwait.Reconcile.Interval = v.GetDuration("scheduler.async_await.reconcile.interval")
	cfg.Scheduler.AsyncAwait.Reconcile.BatchSize = v.GetInt("scheduler.async_await.reconcile.batch_size")
	cfg.Scheduler.AsyncAwait.Reconcile.JitterRatio = v.GetFloat64("scheduler.async_await.reconcile.jitter_ratio")
	cfg.Scheduler.AsyncAwait.Reconcile.NotFoundPolicy = strings.ToLower(strings.TrimSpace(v.GetString("scheduler.async_await.reconcile.not_found_policy")))
	cfg.Scheduler.DLQ.Enabled = v.GetBool("scheduler.dlq.enabled")
	cfg.Scheduler.Retry.Backoff.Enabled = v.GetBool("scheduler.retry.backoff.enabled")
	cfg.Scheduler.Retry.Backoff.Initial = v.GetDuration("scheduler.retry.backoff.initial")
	cfg.Scheduler.Retry.Backoff.Max = v.GetDuration("scheduler.retry.backoff.max")
	cfg.Scheduler.Retry.Backoff.Multiplier = v.GetFloat64("scheduler.retry.backoff.multiplier")
	cfg.Scheduler.Retry.Backoff.JitterRatio = v.GetFloat64("scheduler.retry.backoff.jitter_ratio")
	cfg.Recovery.Enabled = v.GetBool("recovery.enabled")
	cfg.Recovery.Backend = strings.ToLower(strings.TrimSpace(v.GetString("recovery.backend")))
	cfg.Recovery.Path = strings.TrimSpace(v.GetString("recovery.path"))
	cfg.Recovery.Persistence.Debounce = v.GetDuration("recovery.persistence.debounce")
	cfg.Recovery.Persistence.BatchSize = v.GetInt("recovery.persistence.batch_size")
	cfg.Recovery.ConflictPolicy = strings.ToLower(strings.TrimSpace(v.GetString("recovery.conflict_policy")))
	cfg.Recovery.ResumeBoundary = strings.ToLower(strings.TrimSpace(v.GetString("recovery.resume_boundary")))
	cfg.Recovery.InflightPolicy = strings.ToLower(strings.TrimSpace(v.GetString("recovery.inflight_policy")))
	cfg.Recovery.TimeoutReentryPolicy = strings.ToLower(strings.TrimSpace(v.GetString("recovery.timeout_reentry_policy")))
	cfg.Recovery.TimeoutReentryMaxPerTask = v.GetInt("recovery.timeout_reentry_max_per_task")
	cfg.Subagent.MaxDepth = v.GetInt("subagent.max_depth")
	cfg.Subagent.MaxActiveChildren = v.GetInt("subagent.max_active_children")
	cfg.Subagent.ChildTimeoutBudget = v.GetDuration("subagent.child_timeout_budget")
	cfg.Skill.TriggerScoring.Strategy = strings.ToLower(strings.TrimSpace(v.GetString("skill.trigger_scoring.strategy")))
	cfg.Skill.TriggerScoring.ConfidenceThreshold = v.GetFloat64("skill.trigger_scoring.confidence_threshold")
	cfg.Skill.TriggerScoring.TieBreak = strings.ToLower(strings.TrimSpace(v.GetString("skill.trigger_scoring.tie_break")))
	cfg.Skill.TriggerScoring.SuppressLowConfidence = v.GetBool("skill.trigger_scoring.suppress_low_confidence")
	if weights := normalizeFloatMap(v.GetStringMap("skill.trigger_scoring.keyword_weights")); len(weights) > 0 {
		cfg.Skill.TriggerScoring.KeywordWeights = weights
	}
	cfg.Skill.TriggerScoring.Lexical.TokenizerMode = strings.ToLower(strings.TrimSpace(v.GetString("skill.trigger_scoring.lexical.tokenizer_mode")))
	cfg.Skill.TriggerScoring.MaxSemanticCandidates = v.GetInt("skill.trigger_scoring.max_semantic_candidates")
	cfg.Skill.TriggerScoring.Budget.Mode = strings.ToLower(strings.TrimSpace(v.GetString("skill.trigger_scoring.budget.mode")))
	cfg.Skill.TriggerScoring.Budget.Adaptive.MinK = v.GetInt("skill.trigger_scoring.budget.adaptive.min_k")
	cfg.Skill.TriggerScoring.Budget.Adaptive.MaxK = v.GetInt("skill.trigger_scoring.budget.adaptive.max_k")
	cfg.Skill.TriggerScoring.Budget.Adaptive.MinScoreMargin = v.GetFloat64("skill.trigger_scoring.budget.adaptive.min_score_margin")
	cfg.Skill.TriggerScoring.Embedding.Enabled = v.GetBool("skill.trigger_scoring.embedding.enabled")
	cfg.Skill.TriggerScoring.Embedding.Provider = strings.ToLower(strings.TrimSpace(v.GetString("skill.trigger_scoring.embedding.provider")))
	cfg.Skill.TriggerScoring.Embedding.Model = strings.TrimSpace(v.GetString("skill.trigger_scoring.embedding.model"))
	cfg.Skill.TriggerScoring.Embedding.Timeout = v.GetDuration("skill.trigger_scoring.embedding.timeout")
	cfg.Skill.TriggerScoring.Embedding.SimilarityMetric = strings.ToLower(strings.TrimSpace(v.GetString("skill.trigger_scoring.embedding.similarity_metric")))
	cfg.Skill.TriggerScoring.Embedding.LexicalWeight = v.GetFloat64("skill.trigger_scoring.embedding.lexical_weight")
	cfg.Skill.TriggerScoring.Embedding.EmbeddingWeight = v.GetFloat64("skill.trigger_scoring.embedding.embedding_weight")
	cfg.ActionGate.Enabled = v.GetBool("action_gate.enabled")
	cfg.ActionGate.Policy = strings.ToLower(strings.TrimSpace(v.GetString("action_gate.policy")))
	cfg.ActionGate.Timeout = v.GetDuration("action_gate.timeout")
	cfg.ActionGate.ToolNames = normalizeKeywords(v.GetStringSlice("action_gate.tool_names"))
	cfg.ActionGate.Keywords = normalizeKeywords(v.GetStringSlice("action_gate.keywords"))
	cfg.ActionGate.DecisionByTool = normalizeStringToPolicyMap(v.GetStringMapString("action_gate.decision_by_tool"))
	cfg.ActionGate.DecisionByWord = normalizeStringToPolicyMap(v.GetStringMapString("action_gate.decision_by_keyword"))
	cfg.ActionGate.ParameterRules = normalizeActionGateParameterRules(v.Get("action_gate.parameter_rules"))
	cfg.Clarification.Enabled = v.GetBool("clarification.enabled")
	cfg.Clarification.Timeout = v.GetDuration("clarification.timeout")
	cfg.Clarification.TimeoutPolicy = strings.ToLower(strings.TrimSpace(v.GetString("clarification.timeout_policy")))
	cfg.ContextAssembler.Enabled = v.GetBool("context_assembler.enabled")
	cfg.ContextAssembler.PreCompaction.Enabled = v.GetBool("context_assembler.pre_compaction.enabled")
	cfg.ContextAssembler.PreCompaction.ToolResultMaxRunes = v.GetInt("context_assembler.pre_compaction.tool_result_max_runes")
	cfg.ContextAssembler.PreCompaction.ToolResultHeadRunes = v.GetInt("context_assembler.pre_compaction.tool_result_head_runes")
	cfg.ContextAssembler.PreCompaction.KeepRecentToolResults = v.GetInt("context_assembler.pre_compaction.keep_recent_tool_results")
	cfg.ContextAssembler.JournalPath = strings.TrimSpace(v.GetString("context_assembler.journal_path"))
	cfg.ContextAssembler.PrefixVersion = strings.TrimSpace(v.GetString("context_assembler.prefix_version"))
	cfg.ContextAssembler.Storage.Backend = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.storage.backend")))
	cfg.ContextAssembler.Storage.File.ReuseHandle = v.GetBool("context_assembler.storage.file.reuse_handle")
	cfg.ContextAssembler.Storage.File.BatchFlushSize = v.GetInt("context_assembler.storage.file.batch_flush_size")
	cfg.ContextAssembler.Cache.RunFinishedCleanup = v.GetBool("context_assembler.cache.run_finished_cleanup")
	cfg.ContextAssembler.Cache.PrefixCacheTTL = v.GetDuration("context_assembler.cache.prefix_cache_ttl")
	cfg.ContextAssembler.Cache.PrefixCacheMaxSize = v.GetInt("context_assembler.cache.prefix_cache_max_size")
	cfg.ContextAssembler.Cache.CA3StateTTL = v.GetDuration("context_assembler.cache.ca3_state_ttl")
	cfg.ContextAssembler.Cache.CA3StateMaxSize = v.GetInt("context_assembler.cache.ca3_state_max_size")
	cfg.ContextAssembler.Guard.FailFast = v.GetBool("context_assembler.guard.fail_fast")
	cfg.ContextAssembler.CA2.Enabled = v.GetBool("context_assembler.ca2.enabled")
	cfg.ContextAssembler.CA2.RoutingMode = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca2.routing_mode")))
	cfg.ContextAssembler.CA2.Agentic.DecisionTimeout = v.GetDuration("context_assembler.ca2.agentic.decision_timeout")
	cfg.ContextAssembler.CA2.Agentic.FailurePolicy = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca2.agentic.failure_policy")))
	cfg.ContextAssembler.CA2.StagePolicy.Stage1 = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca2.stage_policy.stage1")))
	cfg.ContextAssembler.CA2.StagePolicy.Stage2 = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca2.stage_policy.stage2")))
	cfg.ContextAssembler.CA2.Timeout.Stage1 = v.GetDuration("context_assembler.ca2.timeout.stage1")
	cfg.ContextAssembler.CA2.Timeout.Stage2 = v.GetDuration("context_assembler.ca2.timeout.stage2")
	cfg.ContextAssembler.CA2.Stage2.Provider = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.provider")))
	cfg.ContextAssembler.CA2.Stage2.FilePath = strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.file_path"))
	cfg.ContextAssembler.CA2.Stage2.External = buildStage2ExternalConfig(v, cfg.ContextAssembler.CA2.Stage2.External)
	cfg.ContextAssembler.CA2.Routing.MinInputChars = v.GetInt("context_assembler.ca2.routing.min_input_chars")
	cfg.ContextAssembler.CA2.Routing.TriggerKeywords = normalizeKeywords(v.GetStringSlice("context_assembler.ca2.routing.trigger_keywords"))
	cfg.ContextAssembler.CA2.Routing.RequireSystemGuard = v.GetBool("context_assembler.ca2.routing.require_system_guard")
	cfg.ContextAssembler.CA2.TailRecap.Enabled = v.GetBool("context_assembler.ca2.tail_recap.enabled")
	cfg.ContextAssembler.CA2.TailRecap.MaxItems = v.GetInt("context_assembler.ca2.tail_recap.max_items")
	cfg.ContextAssembler.CA2.TailRecap.MaxFieldChars = v.GetInt("context_assembler.ca2.tail_recap.max_field_chars")
	cfg.ContextAssembler.CA3.Enabled = v.GetBool("context_assembler.ca3.enabled")
	cfg.ContextAssembler.CA3.MaxContextTokens = v.GetInt("context_assembler.ca3.max_context_tokens")
	cfg.ContextAssembler.CA3.GoldilocksMinPercent = v.GetInt("context_assembler.ca3.goldilocks_min_percent")
	cfg.ContextAssembler.CA3.GoldilocksMaxPercent = v.GetInt("context_assembler.ca3.goldilocks_max_percent")
	cfg.ContextAssembler.CA3.PercentThresholds = buildCA3Thresholds(v, "context_assembler.ca3.percent_thresholds")
	cfg.ContextAssembler.CA3.AbsoluteThresholds = buildCA3Thresholds(v, "context_assembler.ca3.absolute_thresholds")
	cfg.ContextAssembler.CA3.Stage1.PercentThresholds = buildCA3Thresholds(v, "context_assembler.ca3.stage1.percent_thresholds")
	cfg.ContextAssembler.CA3.Stage1.AbsoluteThresholds = buildCA3Thresholds(v, "context_assembler.ca3.stage1.absolute_thresholds")
	cfg.ContextAssembler.CA3.Stage2.PercentThresholds = buildCA3Thresholds(v, "context_assembler.ca3.stage2.percent_thresholds")
	cfg.ContextAssembler.CA3.Stage2.AbsoluteThresholds = buildCA3Thresholds(v, "context_assembler.ca3.stage2.absolute_thresholds")
	cfg.ContextAssembler.CA3.Stage2Pass.SkipNoDelta = v.GetBool("context_assembler.ca3.stage2_pass.skip_no_delta")
	cfg.ContextAssembler.CA3.Protection.CriticalKeywords = normalizeKeywords(v.GetStringSlice("context_assembler.ca3.protection.critical_keywords"))
	cfg.ContextAssembler.CA3.Protection.ImmutableKeywords = normalizeKeywords(v.GetStringSlice("context_assembler.ca3.protection.immutable_keywords"))
	cfg.ContextAssembler.CA3.Squash.Enabled = v.GetBool("context_assembler.ca3.squash.enabled")
	cfg.ContextAssembler.CA3.Squash.MaxContentRunes = v.GetInt("context_assembler.ca3.squash.max_content_runes")
	cfg.ContextAssembler.CA3.Prune.Enabled = v.GetBool("context_assembler.ca3.prune.enabled")
	cfg.ContextAssembler.CA3.Prune.TargetPercent = v.GetInt("context_assembler.ca3.prune.target_percent")
	cfg.ContextAssembler.CA3.Prune.KeywordPriority = normalizeKeywords(v.GetStringSlice("context_assembler.ca3.prune.keyword_priority"))
	cfg.ContextAssembler.CA3.Emergency.RejectLowPriority = v.GetBool("context_assembler.ca3.emergency.reject_low_priority")
	cfg.ContextAssembler.CA3.Emergency.HighPriorityTokens = normalizeKeywords(v.GetStringSlice("context_assembler.ca3.emergency.high_priority_tokens"))
	cfg.ContextAssembler.CA3.Spill.Enabled = v.GetBool("context_assembler.ca3.spill.enabled")
	cfg.ContextAssembler.CA3.Spill.Backend = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca3.spill.backend")))
	cfg.ContextAssembler.CA3.Spill.Path = strings.TrimSpace(v.GetString("context_assembler.ca3.spill.path"))
	cfg.ContextAssembler.CA3.Spill.SwapBackLimit = v.GetInt("context_assembler.ca3.spill.swap_back_limit")
	cfg.ContextAssembler.CA3.Spill.File.ReuseHandle = v.GetBool("context_assembler.ca3.spill.file.reuse_handle")
	cfg.ContextAssembler.CA3.Spill.File.BatchFlushSize = v.GetInt("context_assembler.ca3.spill.file.batch_flush_size")
	cfg.ContextAssembler.CA3.Tokenizer.Mode = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca3.tokenizer.mode")))
	cfg.ContextAssembler.CA3.Tokenizer.Provider = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca3.tokenizer.provider")))
	cfg.ContextAssembler.CA3.Tokenizer.Model = strings.TrimSpace(v.GetString("context_assembler.ca3.tokenizer.model"))
	cfg.ContextAssembler.CA3.Tokenizer.SmallDeltaTokens = v.GetInt("context_assembler.ca3.tokenizer.small_delta_tokens")
	cfg.ContextAssembler.CA3.Tokenizer.SDKRefreshInterval = v.GetDuration("context_assembler.ca3.tokenizer.sdk_refresh_interval")
	cfg.ContextAssembler.CA3.Compaction.Mode = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.mode")))
	cfg.ContextAssembler.CA3.Compaction.SemanticTimeout = v.GetDuration("context_assembler.ca3.compaction.semantic_timeout")
	cfg.ContextAssembler.CA3.Compaction.Quality.Threshold = v.GetFloat64("context_assembler.ca3.compaction.quality.threshold")
	cfg.ContextAssembler.CA3.Compaction.Quality.Weights.Coverage = v.GetFloat64("context_assembler.ca3.compaction.quality.weights.coverage")
	cfg.ContextAssembler.CA3.Compaction.Quality.Weights.Compression = v.GetFloat64("context_assembler.ca3.compaction.quality.weights.compression")
	cfg.ContextAssembler.CA3.Compaction.Quality.Weights.Validity = v.GetFloat64("context_assembler.ca3.compaction.quality.weights.validity")
	cfg.ContextAssembler.CA3.Compaction.SemanticTemplate.Prompt = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.semantic_template.prompt"))
	cfg.ContextAssembler.CA3.Compaction.SemanticTemplate.AllowedPlaceholders = normalizeKeywords(v.GetStringSlice("context_assembler.ca3.compaction.semantic_template.allowed_placeholders"))
	cfg.ContextAssembler.CA3.Compaction.Embedding.Enabled = v.GetBool("context_assembler.ca3.compaction.embedding.enabled")
	cfg.ContextAssembler.CA3.Compaction.Embedding.Selector = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.selector"))
	cfg.ContextAssembler.CA3.Compaction.Embedding.Provider = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.provider")))
	cfg.ContextAssembler.CA3.Compaction.Embedding.Model = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.model"))
	cfg.ContextAssembler.CA3.Compaction.Embedding.Timeout = v.GetDuration("context_assembler.ca3.compaction.embedding.timeout")
	cfg.ContextAssembler.CA3.Compaction.Embedding.SimilarityMetric = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.similarity_metric")))
	cfg.ContextAssembler.CA3.Compaction.Embedding.RuleWeight = v.GetFloat64("context_assembler.ca3.compaction.embedding.rule_weight")
	cfg.ContextAssembler.CA3.Compaction.Embedding.EmbeddingWeight = v.GetFloat64("context_assembler.ca3.compaction.embedding.embedding_weight")
	cfg.ContextAssembler.CA3.Compaction.Embedding.Auth.APIKey = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.auth.api_key"))
	cfg.ContextAssembler.CA3.Compaction.Embedding.Auth.BaseURL = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.auth.base_url"))
	cfg.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.OpenAI.APIKey = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.provider_auth.openai.api_key"))
	cfg.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.OpenAI.BaseURL = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.provider_auth.openai.base_url"))
	cfg.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.Gemini.APIKey = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.provider_auth.gemini.api_key"))
	cfg.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.Gemini.BaseURL = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.provider_auth.gemini.base_url"))
	cfg.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.Anthropic.APIKey = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.provider_auth.anthropic.api_key"))
	cfg.ContextAssembler.CA3.Compaction.Embedding.ProviderAuth.Anthropic.BaseURL = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.embedding.provider_auth.anthropic.base_url"))
	cfg.ContextAssembler.CA3.Compaction.Reranker.Enabled = v.GetBool("context_assembler.ca3.compaction.reranker.enabled")
	cfg.ContextAssembler.CA3.Compaction.Reranker.Timeout = v.GetDuration("context_assembler.ca3.compaction.reranker.timeout")
	cfg.ContextAssembler.CA3.Compaction.Reranker.MaxRetries = v.GetInt("context_assembler.ca3.compaction.reranker.max_retries")
	cfg.ContextAssembler.CA3.Compaction.Reranker.ThresholdProfiles = normalizeFloatMap(v.GetStringMap("context_assembler.ca3.compaction.reranker.threshold_profiles"))
	cfg.ContextAssembler.CA3.Compaction.Reranker.Governance.Mode = strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.reranker.governance.mode")))
	cfg.ContextAssembler.CA3.Compaction.Reranker.Governance.ProfileVersion = strings.TrimSpace(v.GetString("context_assembler.ca3.compaction.reranker.governance.profile_version"))
	cfg.ContextAssembler.CA3.Compaction.Reranker.Governance.RolloutProviderModels = normalizeKeywords(v.GetStringSlice("context_assembler.ca3.compaction.reranker.governance.rollout_provider_models"))
	cfg.ContextAssembler.CA3.Compaction.Evidence.Keywords = normalizeKeywords(v.GetStringSlice("context_assembler.ca3.compaction.evidence.keywords"))
	cfg.ContextAssembler.CA3.Compaction.Evidence.RecentWindow = v.GetInt("context_assembler.ca3.compaction.evidence.recent_window")
	cfg.Security.Scan.Mode = strings.ToLower(strings.TrimSpace(v.GetString("security.scan.mode")))
	cfg.Security.Scan.GovulncheckEnable = v.GetBool("security.scan.govulncheck_enabled")
	cfg.Security.Redaction.Enabled = v.GetBool("security.redaction.enabled")
	cfg.Security.Redaction.Strategy = strings.ToLower(strings.TrimSpace(v.GetString("security.redaction.strategy")))
	cfg.Security.Redaction.Keywords = normalizeKeywords(v.GetStringSlice("security.redaction.keywords"))
	cfg.Security.ToolGovernance.Enabled = v.GetBool("security.tool_governance.enabled")
	cfg.Security.ToolGovernance.RecoverableDenial.Enabled = v.GetBool("security.tool_governance.recoverable_denial.enabled")
	cfg.Security.ToolGovernance.Mode = strings.ToLower(strings.TrimSpace(v.GetString("security.tool_governance.mode")))
	cfg.Security.ToolGovernance.Permission.Default = strings.ToLower(strings.TrimSpace(v.GetString("security.tool_governance.permission.default")))
	cfg.Security.ToolGovernance.Permission.DenyAction = strings.ToLower(strings.TrimSpace(v.GetString("security.tool_governance.permission.deny_action")))
	cfg.Security.ToolGovernance.Permission.ByTool = normalizeNamespaceToolPolicyMap(v.GetStringMapString("security.tool_governance.permission.by_tool"))
	cfg.Security.ToolGovernance.RateLimit.Enabled = v.GetBool("security.tool_governance.rate_limit.enabled")
	cfg.Security.ToolGovernance.RateLimit.Scope = strings.ToLower(strings.TrimSpace(v.GetString("security.tool_governance.rate_limit.scope")))
	cfg.Security.ToolGovernance.RateLimit.Window = v.GetDuration("security.tool_governance.rate_limit.window")
	cfg.Security.ToolGovernance.RateLimit.Limit = v.GetInt("security.tool_governance.rate_limit.limit")
	cfg.Security.ToolGovernance.RateLimit.ByToolLimit = normalizeNamespaceToolIntMap(v.GetStringMap("security.tool_governance.rate_limit.by_tool_limit"))
	cfg.Security.ToolGovernance.RateLimit.ExceedAction = strings.ToLower(strings.TrimSpace(v.GetString("security.tool_governance.rate_limit.exceed_action")))
	cfg.Security.ModelIOFiltering.Enabled = v.GetBool("security.model_io_filtering.enabled")
	cfg.Security.ModelIOFiltering.RequireRegisteredFilter = v.GetBool("security.model_io_filtering.require_registered_filter")
	cfg.Security.ModelIOFiltering.Input.Enabled = v.GetBool("security.model_io_filtering.input.enabled")
	cfg.Security.ModelIOFiltering.Input.BlockAction = strings.ToLower(strings.TrimSpace(v.GetString("security.model_io_filtering.input.block_action")))
	cfg.Security.ModelIOFiltering.Output.Enabled = v.GetBool("security.model_io_filtering.output.enabled")
	cfg.Security.ModelIOFiltering.Output.BlockAction = strings.ToLower(strings.TrimSpace(v.GetString("security.model_io_filtering.output.block_action")))
	cfg.Security.Sandbox.Enabled = v.GetBool("security.sandbox.enabled")
	cfg.Security.Sandbox.Mode = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.mode")))
	cfg.Security.Sandbox.Required = v.GetBool("security.sandbox.required")
	cfg.Security.Sandbox.Policy.DefaultAction = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.policy.default_action")))
	cfg.Security.Sandbox.Policy.ByTool = normalizeNamespaceToolPolicyMap(v.GetStringMapString("security.sandbox.policy.by_tool"))
	cfg.Security.Sandbox.Policy.Profile = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.policy.profile")))
	cfg.Security.Sandbox.Policy.ProfileByTool = normalizeNamespaceToolPolicyMap(v.GetStringMapString("security.sandbox.policy.profile_by_tool"))
	cfg.Security.Sandbox.Policy.FallbackAction = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.policy.fallback_action")))
	cfg.Security.Sandbox.Policy.FallbackActionByTool = normalizeNamespaceToolPolicyMap(v.GetStringMapString("security.sandbox.policy.fallback_action_by_tool"))
	cfg.Security.Sandbox.Executor.Backend = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.executor.backend")))
	cfg.Security.Sandbox.Executor.SessionMode = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.executor.session_mode")))
	cfg.Security.Sandbox.Executor.RequiredCapabilities = normalizeKeywords(v.GetStringSlice("security.sandbox.executor.required_capabilities"))
	cfg.Security.Sandbox.Executor.ExternalBackend = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.executor.external_backend")))
	cfg.Security.Sandbox.Executor.ExternalBaseURL = strings.TrimSpace(v.GetString("security.sandbox.executor.external_base_url"))
	cfg.Security.Sandbox.Rollout.Phase = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.rollout.phase")))
	cfg.Security.Sandbox.Rollout.TrafficRatio = v.GetFloat64("security.sandbox.rollout.traffic_ratio")
	cfg.Security.Sandbox.Rollout.HealthWindow = v.GetDuration("security.sandbox.rollout.health_window")
	cfg.Security.Sandbox.Rollout.ErrorBudget = v.GetFloat64("security.sandbox.rollout.error_budget")
	cfg.Security.Sandbox.Rollout.FreezeOnBreach = v.GetBool("security.sandbox.rollout.freeze_on_breach")
	cfg.Security.Sandbox.Rollout.Cooldown = v.GetDuration("security.sandbox.rollout.cooldown")
	cfg.Security.Sandbox.Rollout.ManualUnfreezeToken = strings.TrimSpace(v.GetString("security.sandbox.rollout.manual_unfreeze_token"))
	cfg.Security.Sandbox.Capacity.MaxInflight = v.GetInt("security.sandbox.capacity.max_inflight")
	cfg.Security.Sandbox.Capacity.MaxQueue = v.GetInt("security.sandbox.capacity.max_queue")
	cfg.Security.Sandbox.Capacity.ThrottleThreshold = v.GetInt("security.sandbox.capacity.throttle_threshold")
	cfg.Security.Sandbox.Capacity.DenyThreshold = v.GetInt("security.sandbox.capacity.deny_threshold")
	cfg.Security.Sandbox.Capacity.DegradedPolicy = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.capacity.degraded_policy")))
	sandboxEgressEnabled, err := strictBoolConfigValue(v, "security.sandbox.egress.enabled")
	if err != nil {
		return Config{}, err
	}
	cfg.Security.Sandbox.Egress.Enabled = sandboxEgressEnabled
	cfg.Security.Sandbox.Egress.DefaultAction = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.egress.default_action")))
	cfg.Security.Sandbox.Egress.ByTool = normalizeNamespaceToolPolicyMap(v.GetStringMapString("security.sandbox.egress.by_tool"))
	cfg.Security.Sandbox.Egress.Allowlist = normalizeSandboxEgressAllowlist(v.Get("security.sandbox.egress.allowlist"))
	cfg.Security.Sandbox.Egress.OnViolation = strings.ToLower(strings.TrimSpace(v.GetString("security.sandbox.egress.on_violation")))
	cfg.Security.SecurityEvent.Enabled = v.GetBool("security.security_event.enabled")
	cfg.Security.SecurityEvent.Alert.TriggerPolicy = strings.ToLower(strings.TrimSpace(v.GetString("security.security_event.alert.trigger_policy")))
	cfg.Security.SecurityEvent.Alert.Sink = strings.ToLower(strings.TrimSpace(v.GetString("security.security_event.alert.sink")))
	cfg.Security.SecurityEvent.Alert.Callback.RequireRegistered = v.GetBool("security.security_event.alert.callback.require_registered")
	cfg.Security.SecurityEvent.Delivery.Mode = strings.ToLower(strings.TrimSpace(v.GetString("security.security_event.delivery.mode")))
	cfg.Security.SecurityEvent.Delivery.Queue.Size = v.GetInt("security.security_event.delivery.queue.size")
	cfg.Security.SecurityEvent.Delivery.Queue.OverflowPolicy = strings.ToLower(strings.TrimSpace(v.GetString("security.security_event.delivery.queue.overflow_policy")))
	cfg.Security.SecurityEvent.Delivery.Timeout = v.GetDuration("security.security_event.delivery.timeout")
	cfg.Security.SecurityEvent.Delivery.Retry.MaxAttempts = v.GetInt("security.security_event.delivery.retry.max_attempts")
	cfg.Security.SecurityEvent.Delivery.Retry.BackoffInitial = v.GetDuration("security.security_event.delivery.retry.backoff_initial")
	cfg.Security.SecurityEvent.Delivery.Retry.BackoffMax = v.GetDuration("security.security_event.delivery.retry.backoff_max")
	cfg.Security.SecurityEvent.Delivery.CircuitBreaker.FailureThreshold = v.GetInt("security.security_event.delivery.circuit_breaker.failure_threshold")
	cfg.Security.SecurityEvent.Delivery.CircuitBreaker.OpenWindow = v.GetDuration("security.security_event.delivery.circuit_breaker.open_window")
	cfg.Security.SecurityEvent.Delivery.CircuitBreaker.HalfOpenProbes = v.GetInt("security.security_event.delivery.circuit_breaker.half_open_probes")
	cfg.Security.SecurityEvent.Severity.Default = strings.ToLower(strings.TrimSpace(v.GetString("security.security_event.severity.default")))
	cfg.Security.SecurityEvent.Severity.ByPolicyKind = normalizeStringToPolicyMap(v.GetStringMapString("security.security_event.severity.by_policy_kind"))
	cfg.Security.SecurityEvent.Severity.ByReasonCode = normalizeStringToPolicyMap(v.GetStringMapString("security.security_event.severity.by_reason_code"))

	sandboxProfiles := map[string]SecuritySandboxProfileConfig{}
	for name, profile := range cfg.Security.Sandbox.Profiles {
		normalizedName := strings.ToLower(strings.TrimSpace(name))
		if normalizedName == "" {
			continue
		}
		sandboxProfiles[normalizedName] = profile
	}
	for name := range v.GetStringMap("security.sandbox.profiles") {
		normalizedName := strings.ToLower(strings.TrimSpace(name))
		if normalizedName == "" {
			continue
		}
		profile := sandboxProfiles[normalizedName]
		prefix := "security.sandbox.profiles." + normalizedName + "."
		profile.Network.Mode = strings.ToLower(strings.TrimSpace(v.GetString(prefix + "network.mode")))
		profile.Network.EgressAllowlist = normalizeKeywords(v.GetStringSlice(prefix + "network.egress_allowlist"))
		profile.Filesystem.ReadonlyRoot = v.GetBool(prefix + "filesystem.readonly_root")
		profile.Mounts = normalizeSandboxMounts(v.Get(prefix + "mounts"))
		profile.ResourceLimits.CPUMilli = v.GetInt64(prefix + "resource_limits.cpu_milli")
		profile.ResourceLimits.MemoryBytes = v.GetInt64(prefix + "resource_limits.memory_bytes")
		profile.ResourceLimits.PIDLimit = v.GetInt(prefix + "resource_limits.pid_limit")
		profile.Timeouts.LaunchTimeout = v.GetDuration(prefix + "timeouts.launch_timeout")
		profile.Timeouts.ExecTimeout = v.GetDuration(prefix + "timeouts.exec_timeout")
		sandboxProfiles[normalizedName] = profile
	}
	cfg.Security.Sandbox.Profiles = sandboxProfiles

	names := map[string]struct{}{}
	for name := range cfg.MCP.Profiles {
		names[name] = struct{}{}
	}
	for name := range v.GetStringMap("mcp.profiles") {
		names[name] = struct{}{}
	}
	for name := range names {
		p := cfg.MCP.Profiles[name]
		prefix := "mcp.profiles." + name + "."
		if v.IsSet(prefix + "call_timeout") {
			p.CallTimeout = v.GetDuration(prefix + "call_timeout")
		}
		if v.IsSet(prefix + "retry") {
			p.Retry = v.GetInt(prefix + "retry")
		}
		if v.IsSet(prefix + "backoff") {
			p.Backoff = v.GetDuration(prefix + "backoff")
		}
		if v.IsSet(prefix + "queue_size") {
			p.QueueSize = v.GetInt(prefix + "queue_size")
		}
		if v.IsSet(prefix + "backpressure") {
			p.Backpressure = types.BackpressureMode(v.GetString(prefix + "backpressure"))
		}
		if v.IsSet(prefix + "read_pool_size") {
			p.ReadPoolSize = v.GetInt(prefix + "read_pool_size")
		}
		if v.IsSet(prefix + "write_pool_size") {
			p.WritePoolSize = v.GetInt(prefix + "write_pool_size")
		}
		cfg.MCP.Profiles[name] = p
	}
	return cfg, nil
}

func buildProviderCatalogConfig(v *viper.Viper, base RuntimeProviderCatalogConfig) (RuntimeProviderCatalogConfig, error) {
	out := base
	out.Enabled = v.GetBool("runtime.provider_catalog.enabled")
	out.Version = strings.TrimSpace(v.GetString("runtime.provider_catalog.version"))
	out.Strict = v.GetBool("runtime.provider_catalog.strict")
	raw := v.Get("runtime.provider_catalog.descriptors")
	if raw != nil {
		encoded, err := json.Marshal(raw)
		if err != nil {
			return RuntimeProviderCatalogConfig{}, fmt.Errorf("runtime.provider_catalog.descriptors: %w", err)
		}
		var descriptors []modelcatalog.Descriptor
		if err := json.Unmarshal(encoded, &descriptors); err != nil {
			return RuntimeProviderCatalogConfig{}, fmt.Errorf("runtime.provider_catalog.descriptors: %w", err)
		}
		out.Descriptors = descriptors
	}
	if !out.Enabled {
		return out, nil
	}
	if _, err := modelcatalog.New(modelcatalog.Input{Version: out.Version, Descriptors: out.Descriptors}); err != nil {
		return RuntimeProviderCatalogConfig{}, err
	}
	return out, nil
}

func strictBoolConfigValue(v *viper.Viper, key string) (bool, error) {
	raw := v.Get(key)
	if raw == nil {
		return v.GetBool(key), nil
	}
	switch value := raw.(type) {
	case bool:
		return value, nil
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return false, fmt.Errorf("%s must be a boolean, got %q", key, value)
		}
		return parsed, nil
	default:
		parsed, err := strconv.ParseBool(strings.TrimSpace(fmt.Sprint(raw)))
		if err != nil {
			return false, fmt.Errorf("%s must be a boolean, got %v", key, raw)
		}
		return parsed, nil
	}
}

func buildStage2ExternalConfig(v *viper.Viper, base ContextAssemblerCA2ExternalConfig) ContextAssemblerCA2ExternalConfig {
	profile := strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.profile")))
	if profile == "" {
		profile = strings.ToLower(strings.TrimSpace(base.Profile))
	}
	out := applyStage2ExternalProfile(ContextAssemblerCA2ExternalConfig{Profile: profile})
	explicitOverride := false
	if endpoint := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.endpoint")); endpoint != "" {
		out.Endpoint = endpoint
		explicitOverride = true
	}
	if method := strings.ToUpper(strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.method"))); method != "" {
		out.Method = method
		explicitOverride = true
	}
	if token := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.auth.bearer_token")); token != "" {
		out.Auth.BearerToken = token
		explicitOverride = true
	}
	if header := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.auth.header_name")); header != "" {
		out.Auth.HeaderName = header
		explicitOverride = true
	}
	if headers := normalizeStringMap(v.GetStringMapString("context_assembler.ca2.stage2.external.headers")); len(headers) > 0 {
		out.Headers = headers
		explicitOverride = true
	}
	if mode := strings.ToLower(strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.request.mode"))); mode != "" {
		out.Mapping.Request.Mode = mode
		explicitOverride = true
	}
	if methodName := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.request.method_name")); methodName != "" {
		out.Mapping.Request.MethodName = methodName
		explicitOverride = true
	}
	if version := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.request.jsonrpc_version")); version != "" {
		out.Mapping.Request.JSONRPCVersion = version
		explicitOverride = true
	}
	if queryField := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.request.query_field")); queryField != "" {
		out.Mapping.Request.QueryField = queryField
		explicitOverride = true
	}
	if sessionField := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.request.session_id_field")); sessionField != "" {
		out.Mapping.Request.SessionIDField = sessionField
		explicitOverride = true
	}
	if runField := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.request.run_id_field")); runField != "" {
		out.Mapping.Request.RunIDField = runField
		explicitOverride = true
	}
	if maxField := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.request.max_items_field")); maxField != "" {
		out.Mapping.Request.MaxItemsField = maxField
		explicitOverride = true
	}
	if chunksField := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.response.chunks_field")); chunksField != "" {
		out.Mapping.Response.ChunksField = chunksField
		explicitOverride = true
	}
	if sourceField := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.response.source_field")); sourceField != "" {
		out.Mapping.Response.SourceField = sourceField
		explicitOverride = true
	}
	if reasonField := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.response.reason_field")); reasonField != "" {
		out.Mapping.Response.ReasonField = reasonField
		explicitOverride = true
	}
	if errorField := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.response.error_field")); errorField != "" {
		out.Mapping.Response.ErrorField = errorField
		explicitOverride = true
	}
	if messageField := strings.TrimSpace(v.GetString("context_assembler.ca2.stage2.external.mapping.response.error_message_field")); messageField != "" {
		out.Mapping.Response.ErrorMessageField = messageField
		explicitOverride = true
	}
	out.Hints.Enabled = v.GetBool("context_assembler.ca2.stage2.external.hints.enabled")
	out.Hints.Capabilities = normalizeHintCapabilities(v.GetStringSlice("context_assembler.ca2.stage2.external.hints.capabilities"))
	out.TemplateResolutionSource = resolveStage2TemplateResolutionSource(out.Profile, explicitOverride)
	return out
}

func buildCA3Thresholds(v *viper.Viper, prefix string) ContextAssemblerCA3Thresholds {
	return ContextAssemblerCA3Thresholds{
		Safe:      v.GetInt(prefix + ".safe"),
		Comfort:   v.GetInt(prefix + ".comfort"),
		Warning:   v.GetInt(prefix + ".warning"),
		Danger:    v.GetInt(prefix + ".danger"),
		Emergency: v.GetInt(prefix + ".emergency"),
	}
}

func normalizeProviders(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, provider := range in {
		chunks := strings.Split(provider, ",")
		for _, chunk := range chunks {
			name := strings.ToLower(strings.TrimSpace(chunk))
			if name == "" {
				continue
			}
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			out = append(out, name)
		}
	}
	return out
}

func normalizeKeywords(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, v := range in {
		chunks := strings.Split(v, ",")
		for _, chunk := range chunks {
			item := strings.ToLower(strings.TrimSpace(chunk))
			if item == "" {
				continue
			}
			if _, ok := seen[item]; ok {
				continue
			}
			seen[item] = struct{}{}
			out = append(out, item)
		}
	}
	return out
}

func normalizeOrderedKeywords(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, value := range in {
		chunks := strings.Split(value, ",")
		for _, chunk := range chunks {
			item := strings.ToLower(strings.TrimSpace(chunk))
			if item == "" {
				continue
			}
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func normalizeStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		out[key] = strings.TrimSpace(v)
	}
	return out
}

func parseDelimitedStringMap(raw string, field string) (map[string]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return map[string]string{}, nil
	}
	out := map[string]string{}
	pairs := strings.Split(trimmed, ",")
	for i := range pairs {
		segment := strings.TrimSpace(pairs[i])
		if segment == "" {
			continue
		}
		key, value, ok := strings.Cut(segment, "=")
		if !ok {
			return nil, fmt.Errorf("%s[%d] must be formatted as key=value, got %q", field, i, segment)
		}
		k := strings.TrimSpace(key)
		v := strings.TrimSpace(value)
		if k == "" || v == "" {
			return nil, fmt.Errorf("%s[%d] must contain non-empty key and value, got %q", field, i, segment)
		}
		out[k] = v
	}
	return out, nil
}

func normalizeStringToPolicyMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for rawKey, rawValue := range in {
		key := strings.ToLower(strings.TrimSpace(rawKey))
		if key == "" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(rawValue))
		if value == "" {
			continue
		}
		out[key] = value
	}
	return out
}

func normalizeNamespaceToolPolicyMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for rawKey, rawValue := range in {
		key := strings.ToLower(strings.TrimSpace(rawKey))
		value := strings.ToLower(strings.TrimSpace(rawValue))
		if key == "" || value == "" {
			continue
		}
		out[key] = value
	}
	return out
}

func normalizeSandboxMounts(raw any) []SecuritySandboxMountConfig {
	if raw == nil {
		return nil
	}
	decode := func(src any) []SecuritySandboxMountConfig {
		b, err := json.Marshal(src)
		if err != nil {
			return nil
		}
		out := make([]SecuritySandboxMountConfig, 0)
		if err := json.Unmarshal(b, &out); err != nil {
			return nil
		}
		for i := range out {
			out[i].Source = strings.TrimSpace(out[i].Source)
			out[i].Target = strings.TrimSpace(out[i].Target)
		}
		return out
	}
	switch tv := raw.(type) {
	case string:
		trimmed := strings.TrimSpace(tv)
		if trimmed == "" {
			return nil
		}
		return decode(json.RawMessage(trimmed))
	default:
		return decode(raw)
	}
}

func normalizeSandboxEgressAllowlist(raw any) []string {
	normalize := func(in []string) []string {
		if len(in) == 0 {
			return []string{}
		}
		out := make([]string, 0, len(in))
		seen := map[string]struct{}{}
		for _, value := range in {
			pattern := strings.ToLower(strings.TrimSpace(value))
			if pattern == "" {
				continue
			}
			if _, exists := seen[pattern]; exists {
				continue
			}
			seen[pattern] = struct{}{}
			out = append(out, pattern)
		}
		if len(out) == 0 {
			return []string{}
		}
		return out
	}
	decode := func(src any) ([]string, bool) {
		b, err := json.Marshal(src)
		if err != nil {
			return nil, false
		}
		out := make([]string, 0)
		if err := json.Unmarshal(b, &out); err != nil {
			return nil, false
		}
		return out, true
	}
	if raw == nil {
		return []string{}
	}
	switch tv := raw.(type) {
	case string:
		trimmed := strings.TrimSpace(tv)
		if trimmed == "" {
			return []string{}
		}
		return normalize(strings.Split(trimmed, ","))
	default:
		decoded, ok := decode(raw)
		if !ok {
			return []string{fmt.Sprint(raw)}
		}
		return normalize(decoded)
	}
}

func normalizeAdapterAllowlistEntries(raw any) []AdapterAllowlistEntry {
	normalize := func(entries []AdapterAllowlistEntry) []AdapterAllowlistEntry {
		if len(entries) == 0 {
			return []AdapterAllowlistEntry{}
		}
		out := make([]AdapterAllowlistEntry, 0, len(entries))
		for i := range entries {
			entry := entries[i]
			entry.AdapterID = strings.ToLower(strings.TrimSpace(entry.AdapterID))
			entry.Publisher = strings.ToLower(strings.TrimSpace(entry.Publisher))
			entry.Version = strings.TrimSpace(entry.Version)
			entry.SignatureStatus = strings.ToLower(strings.TrimSpace(entry.SignatureStatus))
			out = append(out, entry)
		}
		return out
	}
	decode := func(src any) ([]AdapterAllowlistEntry, bool) {
		b, err := json.Marshal(src)
		if err != nil {
			return nil, false
		}
		out := make([]AdapterAllowlistEntry, 0)
		if err := json.Unmarshal(b, &out); err != nil {
			return nil, false
		}
		return out, true
	}
	if raw == nil {
		return []AdapterAllowlistEntry{}
	}
	switch tv := raw.(type) {
	case string:
		trimmed := strings.TrimSpace(tv)
		if trimmed == "" {
			return []AdapterAllowlistEntry{}
		}
		decoded, ok := decode(json.RawMessage(trimmed))
		if !ok {
			return []AdapterAllowlistEntry{{}}
		}
		return normalize(decoded)
	default:
		decoded, ok := decode(raw)
		if !ok {
			return []AdapterAllowlistEntry{{}}
		}
		return normalize(decoded)
	}
}

func ResolveSandboxAction(cfg SecuritySandboxConfig, namespaceTool string) string {
	return resolveSandboxActionPolicy(cfg, namespaceTool)
}

func ResolveSandboxFallbackAction(cfg SecuritySandboxConfig, namespaceTool string) string {
	return resolveSandboxFallbackPolicy(cfg, namespaceTool)
}

func ResolveSandboxProfile(cfg SecuritySandboxConfig, namespaceTool string) string {
	return resolveSandboxProfile(cfg, namespaceTool)
}

func IsHighRiskSandboxSelector(selector string) bool {
	return isHighRiskSandboxSelector(selector)
}

// SecuritySandboxExternalBackendCanonical maps an opt-in external runtime to
// the canonical sandbox backend it must be configured with. The mapping lives
// in config (not in adapter) so validation and adapter wiring cannot drift.
var SecuritySandboxExternalBackendCanonical = map[string]string{
	SecuritySandboxExternalBackendE2B:                     SecuritySandboxBackendOCIRuntime,
	SecuritySandboxExternalBackendOpenSandbox:             SecuritySandboxBackendOCIRuntime,
	SecuritySandboxExternalBackendAnthropicSandboxRuntime: SecuritySandboxBackendOCIRuntime,
}

// ResolveSandboxExternalBackend returns the configured external runtime
// selector and the canonical backend it maps to. ok is false when the external
// adapter is disabled (empty selector).
func ResolveSandboxExternalBackend(cfg SecuritySandboxConfig) (external string, canonical string, ok bool) {
	external = strings.ToLower(strings.TrimSpace(cfg.Executor.ExternalBackend))
	if external == "" {
		return "", "", false
	}
	if external == SecuritySandboxExternalBackendLocal {
		return external, cfg.Executor.Backend, true
	}
	return external, SecuritySandboxExternalBackendCanonical[external], true
}

func validateSandboxExternalBackend(executor SecuritySandboxExecutorConfig) error {
	external := strings.ToLower(strings.TrimSpace(executor.ExternalBackend))
	if external == "" {
		return nil
	}
	if external == SecuritySandboxExternalBackendLocal {
		// The local backend is an onboarding/offline-conformance adapter: it
		// runs commands on the host process tree and is selectable with any
		// canonical backend so operators can exercise the wiring without a
		// remote runtime. It never claims real isolation.
		return nil
	}
	canonical, ok := SecuritySandboxExternalBackendCanonical[external]
	if !ok {
		return fmt.Errorf("security.sandbox.executor.external_backend %q is not a registered external runtime", external)
	}
	if canonical != executor.Backend {
		return fmt.Errorf("security.sandbox.executor.external_backend %q requires backend %q, got %q", external, canonical, executor.Backend)
	}
	return nil
}

func normalizeNamespaceToolIntMap(in map[string]any) map[string]int {
	if len(in) == 0 {
		return map[string]int{}
	}
	out := make(map[string]int, len(in))
	for rawKey, rawValue := range in {
		key := strings.ToLower(strings.TrimSpace(rawKey))
		if key == "" {
			continue
		}
		switch tv := rawValue.(type) {
		case int:
			out[key] = tv
		case int64:
			out[key] = int(tv)
		case int32:
			out[key] = int(tv)
		case float64:
			out[key] = int(tv)
		case float32:
			out[key] = int(tv)
		case string:
			var parsed int
			if _, err := fmt.Sscanf(strings.TrimSpace(tv), "%d", &parsed); err == nil {
				out[key] = parsed
			}
		}
	}
	return out
}

func normalizePriorityMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for rawKey, rawValue := range in {
		key := strings.ToLower(strings.TrimSpace(rawKey))
		value := strings.ToLower(strings.TrimSpace(rawValue))
		if key == "" || value == "" {
			continue
		}
		out[key] = value
	}
	return out
}

func normalizeFloatMap(in map[string]any) map[string]float64 {
	if len(in) == 0 {
		return map[string]float64{}
	}
	out := make(map[string]float64, len(in))
	for rawKey, rawValue := range in {
		key := strings.ToLower(strings.TrimSpace(rawKey))
		if key == "" {
			continue
		}
		switch tv := rawValue.(type) {
		case float64:
			out[key] = tv
		case float32:
			out[key] = float64(tv)
		case int:
			out[key] = float64(tv)
		case int64:
			out[key] = float64(tv)
		case int32:
			out[key] = float64(tv)
		case uint:
			out[key] = float64(tv)
		case uint64:
			out[key] = float64(tv)
		case uint32:
			out[key] = float64(tv)
		case string:
			var parsed float64
			if _, err := fmt.Sscanf(strings.TrimSpace(tv), "%f", &parsed); err == nil {
				out[key] = parsed
			}
		}
	}
	return out
}

func normalizeActionGateParameterRules(raw any) []types.ActionGateParameterRule {
	if raw == nil {
		return nil
	}
	decode := func(src any) []types.ActionGateParameterRule {
		b, err := json.Marshal(src)
		if err != nil {
			return nil
		}
		out := make([]types.ActionGateParameterRule, 0)
		if err := json.Unmarshal(b, &out); err != nil {
			return nil
		}
		for i := range out {
			out[i].ID = strings.TrimSpace(out[i].ID)
			out[i].ToolNames = normalizeKeywords(out[i].ToolNames)
			out[i].Action = types.ActionGateDecision(strings.ToLower(strings.TrimSpace(string(out[i].Action))))
			normalizeActionGateCondition(&out[i].Condition)
		}
		return out
	}
	switch tv := raw.(type) {
	case string:
		trimmed := strings.TrimSpace(tv)
		if trimmed == "" {
			return nil
		}
		out := decode(json.RawMessage(trimmed))
		if len(out) > 0 {
			return out
		}
		return nil
	default:
		return decode(raw)
	}
}

func normalizeActionGateCondition(c *types.ActionGateRuleCondition) {
	if c == nil {
		return
	}
	c.Path = strings.TrimSpace(c.Path)
	c.Operator = types.ActionGateRuleOperator(strings.ToLower(strings.TrimSpace(string(c.Operator))))
	for i := range c.All {
		normalizeActionGateCondition(&c.All[i])
	}
	for i := range c.Any {
		normalizeActionGateCondition(&c.Any[i])
	}
}

func toMap(cfg Config) (map[string]any, error) {
	b, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("marshal runtime config: %w", err)
	}
	out := map[string]any{}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("unmarshal runtime config map: %w", err)
	}
	return out, nil
}

func ResolveMCPPolicyWithConfig(cfg Config, profile string, override *types.MCPRuntimePolicy) (types.MCPRuntimePolicy, error) {
	name := strings.TrimSpace(profile)
	if name == "" {
		name = cfg.MCP.ActiveProfile
	}
	base, ok := cfg.MCP.Profiles[name]
	if !ok {
		return types.MCPRuntimePolicy{}, fmt.Errorf("profile %q not configured", name)
	}
	return applyPolicyOverride(base, override), nil
}

func applyPolicyOverride(base types.MCPRuntimePolicy, override *types.MCPRuntimePolicy) types.MCPRuntimePolicy {
	if override == nil {
		return base
	}
	if override.CallTimeout > 0 {
		base.CallTimeout = override.CallTimeout
	}
	if override.Retry >= 0 {
		base.Retry = override.Retry
	}
	if override.Backoff > 0 {
		base.Backoff = override.Backoff
	}
	if override.QueueSize > 0 {
		base.QueueSize = override.QueueSize
	}
	if override.Backpressure != "" {
		base.Backpressure = override.Backpressure
	}
	if override.ReadPoolSize > 0 {
		base.ReadPoolSize = override.ReadPoolSize
	}
	if override.WritePoolSize > 0 {
		base.WritePoolSize = override.WritePoolSize
	}
	return base
}

func defaultPolicyFor(profile string) types.MCPRuntimePolicy {
	switch profile {
	case ProfileDev:
		return types.MCPRuntimePolicy{
			CallTimeout:   5 * time.Second,
			Retry:         0,
			Backoff:       20 * time.Millisecond,
			QueueSize:     16,
			Backpressure:  types.BackpressureBlock,
			ReadPoolSize:  2,
			WritePoolSize: 1,
		}
	case ProfileHighThroughput:
		return types.MCPRuntimePolicy{
			CallTimeout:   8 * time.Second,
			Retry:         1,
			Backoff:       20 * time.Millisecond,
			QueueSize:     128,
			Backpressure:  types.BackpressureReject,
			ReadPoolSize:  16,
			WritePoolSize: 2,
		}
	case ProfileHighReliab:
		return types.MCPRuntimePolicy{
			CallTimeout:   15 * time.Second,
			Retry:         3,
			Backoff:       80 * time.Millisecond,
			QueueSize:     64,
			Backpressure:  types.BackpressureBlock,
			ReadPoolSize:  8,
			WritePoolSize: 1,
		}
	default:
		return types.DefaultMCPRuntimePolicy()
	}
}
