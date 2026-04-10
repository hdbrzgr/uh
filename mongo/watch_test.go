package mongo

import (
	"testing"
)

func TestChangeEvent_TypeDefinitions(t *testing.T) {
	_ = ChangeEvent[testUser]{}
	_ = WatchOptions{}
	_ = UpdateDescription{}
}
