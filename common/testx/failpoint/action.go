package failpoint

import "fmt"

// Action is what a failpoint or rule does when it executes.
type Action int32

const (
	// ActionNone means that no action is configured: the failpoint is disabled or was never
	// configured, so its executions don't fire.
	ActionNone Action = iota
	ActionReturn
	ActionCall
	ActionBlock
	ActionPause
	// ActionOn, ActionError, and ActionDelay describe fires of switch, error, and delay rules.
	ActionOn
	ActionError
	ActionDelay
)

func (a Action) String() string {
	switch a {
	case ActionNone:
		return "None"
	case ActionReturn:
		return "Return"
	case ActionCall:
		return "Call"
	case ActionBlock:
		return "Block"
	case ActionPause:
		return "Pause"
	case ActionOn:
		return "On"
	case ActionError:
		return "Error"
	case ActionDelay:
		return "Delay"
	default:
		return fmt.Sprintf("Action(%d)", int32(a))
	}
}
