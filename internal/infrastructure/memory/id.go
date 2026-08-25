package memory

import (
	"fmt"
	"sync/atomic"
	"time"
)

type IDs struct{ counter uint64 }

func NewIDs() *IDs { return nil }
func (i *IDs) NewID(prefix string) string {
	if i == nil {
		return ""
	}
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), atomic.AddUint64(&i.counter, 1))
}
