package application

// StageError identifies the failed initialization stage without exposing
// the underlying error text. Adapters may inspect Err using errors.As.
type StageError struct {
	Stage string
	Err   error
}

func (e *StageError) Error() string { return "database initialization stage failed" }
func (e *StageError) Unwrap() error { return e.Err }
