package oncall

import (
	"runtime"
	"strings"
)

// captureStacktrace captures the current goroutine's call stack, skipping
// the specified number of frames (to exclude SDK internals).
func captureStacktrace(skip int) *Stacktrace {
	const maxFrames = 50
	pcs := make([]uintptr, maxFrames)
	n := runtime.Callers(skip+1, pcs)
	if n == 0 {
		return nil
	}

	pcs = pcs[:n]
	callersFrames := runtime.CallersFrames(pcs)

	var frames []StackFrame
	for {
		frame, more := callersFrames.Next()

		// Skip runtime internals
		if strings.HasPrefix(frame.Function, "runtime.") {
			if !more {
				break
			}
			continue
		}

		// Skip SDK internals
		if strings.Contains(frame.Function, "oncallteams/error-tracking-go") {
			if !more {
				break
			}
			continue
		}

		sf := StackFrame{
			Filename: frame.File,
			Function: frame.Function,
			Lineno:   frame.Line,
		}

		frames = append(frames, sf)

		if !more {
			break
		}
	}

	if len(frames) == 0 {
		return nil
	}

	return &Stacktrace{Frames: frames}
}

// captureStacktraceFromPanic captures a stack trace suitable for panic recovery.
// It skips additional frames to account for the deferred recovery call.
func captureStacktraceFromPanic() *Stacktrace {
	return captureStacktrace(4)
}
