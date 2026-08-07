package services

import "testing"

func TestParserRunLockKeyIsStableAndParserSpecific(t *testing.T) {
	t.Parallel()

	first := parserRunLockKey("AGC")
	second := parserRunLockKey("AGC")
	other := parserRunLockKey("OTHER")

	if first != second {
		t.Fatalf("parserRunLockKey() is not stable: %d != %d", first, second)
	}
	if first == other {
		t.Fatalf("different parsers have the same lock key: %d", first)
	}
}
