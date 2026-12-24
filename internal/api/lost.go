package api

import "github.com/demen1n/ember-studio/internal/fb"

// lostError replaces the text of a lost connection, a socket error with
// addresses in it, by one for the user. The log takes the cause.
type lostError struct{ err error }

func (e *lostError) Error() string {
	return "Соединение с сервером потеряно"
}
func (e *lostError) Unwrap() error { return e.err }

// userErr returns err as the user should read it.
func userErr(err error) error {
	if err != nil && fb.ConnLost(err) {
		return &lostError{err}
	}
	return err
}
