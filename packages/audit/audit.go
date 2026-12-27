// Package audit stores structured activity records on an existing database pool.
package audit

const (
	OutcomeOK     = "ok"
	OutcomeDenied = "denied"
	OutcomeFailed = "failed"

	ActorUser   = "user"
	ActorAdmin  = "admin"
	ActorSystem = "system"
	ActorAPIKey = "api_key"
	ActorAgent  = "agent"
)

// Entry captures display names at the time of the event, even for deleted targets.
type Entry struct {
	ID         int64          `json:"id"`
	OccurredAt string         `json:"occurredAt"`
	ActorType  string         `json:"actorType"`
	ActorID    string         `json:"actorId"`
	ActorName  string         `json:"actorName"`
	Action     string         `json:"action"`
	TargetType string         `json:"targetType"`
	TargetID   string         `json:"targetId"`
	TargetName string         `json:"targetName"`
	Outcome    string         `json:"outcome"`
	RequestID  string         `json:"requestId"`
	IP         string         `json:"ip"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// Filter combines nonempty fields with AND. BeforeID is an exclusive cursor.
type Filter struct {
	ActorType, ActorID, Action, TargetType, TargetID, Outcome string
	BeforeID                                                  int64
	Limit                                                     int
}
