package application

import (
	"errors"
	"strings"
	"testing"
)

func TestStageErrorDoesNotExposeWrappedError(t *testing.T) {
	underlying := errors.New("secret password value")
	err := &StageError{Stage: "bootstrap_roles", Err: underlying}
	if !errors.Is(err, underlying) {
		t.Fatal("cause must remain inspectable")
	}
	if strings.Contains(err.Error(), "secret") {
		t.Fatal("error text must not contain cause")
	}
}
