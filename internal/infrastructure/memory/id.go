package memory

import (
	"fmt"
	"sync/atomic"
	"time"
)

type IDs struct{ counter uint64 }

func NewIDs() *IDs { return &IDs{} }
func (i *IDs) NewID(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), atomic.AddUint64(&i.counter, 1))
}
