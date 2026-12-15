package patch_var_struct_field_ptr

import (
	"sync"
	"testing"
)

var cache struct {
	mu sync.Mutex
}

func TestAnonymousStructMutex(t *testing.T) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
}
