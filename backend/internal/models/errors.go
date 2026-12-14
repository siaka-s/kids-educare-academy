package models

import "errors"

// Errors shared by the repository (which returns them) and the services
// (which react to them), so neither layer depends on the other.
var (
	// ErrNotFound means the requested row does not exist.
	ErrNotFound = errors.New("not found")
	// ErrUsernameTaken means an admin account already uses this username.
	ErrUsernameTaken = errors.New("username already taken")
	// ErrNotSignedIn means a request has no valid admin session
	// (no cookie, unknown token or expired session).
	ErrNotSignedIn = errors.New("not signed in")
)
