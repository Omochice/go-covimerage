package parser

import "time"

// Line is one row of an execution table.
// Count and both times are zero when the line did not run or the profile gives no value.
type Line struct {
	Number    int // Position in the table, starting at 1
	Count     int // Number of executions
	TotalTime time.Duration
	SelfTime  time.Duration // Time without the functions and scripts it called
	Source    string        // Source text without surrounding whitespace
}

// Function is a FUNCTION section of a profile.
type Function struct {
	Name      string // Name as printed in the profile, including the trailing "()"
	Defined   string // Path of the script that defines the function, empty when the profile does not tell
	StartLine int    // Line of the function statement in Defined, 0 when the profile does not tell
	Count     int    // Number of calls
	TotalTime time.Duration
	SelfTime  time.Duration // Time without the functions and scripts it called
	// Lines holds the body in order.
	// Vim joins continuation lines into one, so StartLine + Number is not always the line in the script.
	Lines []Line
}

// Script is a SCRIPT section of a profile.
type Script struct {
	Path  string
	Lines []Line // Every line of the script in order
}

// Profile is the parsed output of the :profile command.
type Profile struct {
	Scripts   map[string]*Script // Scripts by path
	Functions []*Function        // Functions in the order of the profile
}
