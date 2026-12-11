package sysproxy

import "errors"

// ErrUnsupported is returned by every function on an operating system this
// package does not support.
var ErrUnsupported = errors.New("sysproxy: unsupported operating system")
