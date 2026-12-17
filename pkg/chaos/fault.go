package chaos

import "time"

type FaultSpec struct {
	Enabled      bool
	ErrorPercent int
	AbortStatus  int
	DelayPercent int
	FixedDelay   time.Duration
}

type FaultDecision struct {
	InjectAbort bool
	StatusCode  int
	InjectDelay time.Duration
}
