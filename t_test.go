package slogger

import "testing"

func TestT(t *testing.T) {
	logger := NewLogger("slogger")

	logger.InfoFl("TEST")
}
