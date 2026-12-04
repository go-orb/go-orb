package log

import "testing"

func TestStringToSlogLevelInvalidDefaultNoInfiniteRecursion(t *testing.T) {
	orig := DefaultLevel

	t.Cleanup(func() { DefaultLevel = orig })

	DefaultLevel = "NOT_A_LEVEL"

	if got := stringToSlogLevel("ALSO_INVALID"); got != LevelInfo {
		t.Fatalf("got %v, want %v", got, LevelInfo)
	}
}
