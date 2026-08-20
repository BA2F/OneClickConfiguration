package domain

import "time"

type System struct {
	OS         string `json:"os"`
	Distro     string `json:"distro,omitempty"`
	Version    string `json:"version,omitempty"`
	Codename   string `json:"codename,omitempty"`
	Arch       string `json:"arch"`
	Timezone   string `json:"timezone,omitempty"`
	Desktop    string `json:"desktop,omitempty"`
	Session    string `json:"session,omitempty"`
	Filesystem string `json:"filesystem,omitempty"`
	TargetUser string `json:"target_user"`
	TargetHome string `json:"target_home"`
}

func (s System) PlatformKey() string {
	if s.OS == "darwin" {
		return "macos"
	}
	if s.Distro != "" {
		return s.Distro
	}
	return s.OS
}

type Module struct {
	Schema          int               `json:"schema"`
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Description     string            `json:"description"`
	Category        string            `json:"category"`
	Risk            string            `json:"risk"`
	Privilege       string            `json:"privilege"`
	FailurePolicy   string            `json:"failure_policy,omitempty"`
	DefaultSelected bool              `json:"default_selected"`
	SelectionGroup  string            `json:"selection_group,omitempty"`
	Order           int               `json:"order,omitempty"`
	Finalize        bool              `json:"finalize,omitempty"`
	Interactive     bool              `json:"interactive,omitempty"`
	ExperimentalOn  []string          `json:"experimental_on,omitempty"`
	Platforms       []string          `json:"platforms"`
	Requires        []string          `json:"requires,omitempty"`
	Provides        []string          `json:"provides,omitempty"`
	Conflicts       []string          `json:"conflicts,omitempty"`
	Assets          []string          `json:"assets,omitempty"`
	Adapters        map[string]string `json:"adapters"`
	TimeoutSeconds  int               `json:"timeout_seconds,omitempty"`
	Dir             string            `json:"-"`
}

func (m Module) Supports(platform string) bool {
	for _, value := range m.Platforms {
		if value == platform || (value == "linux" && platform != "macos") || (value == "darwin" && platform == "macos") {
			return true
		}
	}
	return false
}

func (m Module) Experimental(platform string) bool {
	for _, value := range m.ExperimentalOn {
		if value == platform {
			return true
		}
	}
	return false
}

func (m Module) Adapter(platform string) (string, bool) {
	if value, ok := m.Adapters[platform]; ok {
		return value, true
	}
	if platform == "macos" {
		value, ok := m.Adapters["darwin"]
		return value, ok
	}
	value, ok := m.Adapters["linux"]
	return value, ok
}

type PlanItem struct {
	Module       Module `json:"module"`
	Adapter      string `json:"adapter"`
	Experimental bool   `json:"experimental"`
}

type Plan struct {
	CreatedAt time.Time  `json:"created_at"`
	System    System     `json:"system"`
	Selected  []string   `json:"selected"`
	Items     []PlanItem `json:"items"`
	Warnings  []string   `json:"warnings,omitempty"`
}

func (p Plan) NeedsPrivilege() bool {
	for _, item := range p.Items {
		if item.Module.Privilege == "system" || item.Module.Privilege == "mixed" {
			return true
		}
	}
	return false
}

type Status string

const (
	StatusPending             Status = "pending"
	StatusRunning             Status = "running"
	StatusSuccess             Status = "success"
	StatusSuccessWithWarnings Status = "success_with_warnings"
	StatusSkippedUnsupported  Status = "skipped_unsupported"
	StatusBlockedDependency   Status = "blocked_by_dependency"
	StatusFailedRecoverable   Status = "failed_recoverable"
	StatusFailedFatal         Status = "failed_fatal"
	StatusWaitingRelogin      Status = "waiting_for_relogin"
	StatusWaitingReboot       Status = "waiting_for_reboot"
	StatusRolledBack          Status = "rolled_back"
)

type ModuleState struct {
	ID             string    `json:"id"`
	Status         Status    `json:"status"`
	Phase          string    `json:"phase,omitempty"`
	Changed        bool      `json:"changed,omitempty"`
	Summary        string    `json:"summary,omitempty"`
	Error          string    `json:"error,omitempty"`
	ExitCode       int       `json:"exit_code,omitempty"`
	DurationMillis int64     `json:"duration_millis,omitempty"`
	Warnings       []string  `json:"warnings,omitempty"`
	NeedsRelogin   bool      `json:"needs_relogin,omitempty"`
	NeedsReboot    bool      `json:"needs_reboot,omitempty"`
	LogPath        string    `json:"log_path,omitempty"`
	StartedAt      time.Time `json:"started_at,omitempty"`
	EndedAt        time.Time `json:"ended_at,omitempty"`
}

type PhaseResult struct {
	Status       Status   `json:"status,omitempty"`
	Changed      *bool    `json:"changed,omitempty"`
	Summary      string   `json:"summary,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
	NeedsRelogin bool     `json:"needs_relogin,omitempty"`
	NeedsReboot  bool     `json:"needs_reboot,omitempty"`
}

type RunState struct {
	RunID     string                 `json:"run_id"`
	StartedAt time.Time              `json:"started_at"`
	UpdatedAt time.Time              `json:"updated_at"`
	Completed bool                   `json:"completed"`
	Modules   map[string]ModuleState `json:"modules"`
}
