// Package stepper is the debugger: it steps through a stored procedure
// or an EXECUTE BLOCK.
// Firebird has no debug API, so the stepper walks the statement tree of
// package psql itself and has the server run every statement and expression,
// word for word, inside an EXECUTE BLOCK that gets the variables and gives
// them back. All of it goes in one transaction.
//
// It goes into the procedures and functions a program calls, those of packages
// too, if told so; otherwise the server runs them as a whole.
//
// What it cannot do as the server does, it does not do: it stops there and
// says why.
package stepper
