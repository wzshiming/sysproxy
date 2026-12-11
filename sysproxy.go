package sysproxy

import (
	"errors"
	"time"
)

// ErrUnsupported is returned by every function on an operating system this
// package does not support.
var ErrUnsupported = errors.New("sysproxy: unsupported operating system")

// CommandTimeout is how long a tool of the system, such as gsettings,
// networksetup or reg, may run before it is stopped and the function that
// ran it fails. Zero means no limit.
var CommandTimeout = 30 * time.Second
