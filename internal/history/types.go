package history

import (
	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/timing"
)

// Protocol identifies which executor a history entry must be replayed with.
type Protocol string

const (
	ProtocolHTTP       Protocol = "HTTP"
	ProtocolGRPC       Protocol = "gRPC"
	ProtocolServiceBus Protocol = "ASB"
	// ProtocolServiceBusPeek is a non-destructive read of a queue or subscription.
	ProtocolServiceBusPeek Protocol = "ASB-PEEK"
	ProtocolAMQP           Protocol = "AMQP"
	ProtocolBash           Protocol = "BASH"
)

// Entry is one recorded request execution. Snapshot holds the fully resolved
// request (method, URL/target, headers, body) and the response it produced.
type Entry struct {
	ItemID          string                `json:"item_id"`
	ItemName        string                `json:"item_name"`
	Protocol        Protocol              `json:"protocol"`
	EnvironmentName string                `json:"environment_name,omitempty"`
	Error           string                `json:"error,omitempty"`
	Snapshot        postman.SavedResponse `json:"snapshot"`
	// Replayed marks an entry recorded by re-sending an earlier entry unchanged.
	Replayed       bool   `json:"replayed,omitempty"`
	CollectionName string `json:"collection_name,omitempty"`
	// Tests counts the test results of the scripts that ran; nil when none ran.
	Tests  *TestSummary   `json:"tests,omitempty"`
	Timing []timing.Phase `json:"timing,omitempty"`
	// Pinned entries are never dropped to keep the history within MaxEntries.
	Pinned bool `json:"pinned,omitempty"`
	// Workflow names the workflow whose step sent the request; empty when sent directly.
	Workflow string `json:"workflow,omitempty"`
}

// TestSummary counts an execution's passed and failed script tests.
type TestSummary struct {
	Passed int `json:"passed"`
	Failed int `json:"failed"`
}
