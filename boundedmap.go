package mimicry

import (
	"cmp"
	"slices"
	"sync"
	"sync/atomic"
)

// maxBoundedOrigins bounds the per-origin records a Transport and its default
// client hint store keep for its life: network client hints, Accept-Language
// q values and client hint opt-ins. A browser keeps these for a session, so
// the cap is generous (~4096 origins, under 1 MB each at the measured sizes)
// and the least recently used entries go after the expired ones (decisions
// 0040 and 0074).
const maxBoundedOrigins = 4096

// boundedLowWater is the size a bounded map is trimmed to, leaving room for
// inserts before the next sweep.
const boundedLowWater = maxBoundedOrigins * 3 / 4

// boundedMap is a concurrent map bounded to maxBoundedOrigins entries. Reads
// and writes of an existing key take no lock beyond the entry's atomic
// recency; a sweep on an insert past the cap keeps the most recently used
// entries.
type boundedMap[K comparable, V any] struct {
	m        sync.Map // K -> *boundedEntry[V]
	seq      atomic.Uint64
	count    atomic.Int64
	sweeping atomic.Bool
}

// boundedEntry is one value and its last-use sequence number.
type boundedEntry[V any] struct {
	value V
	last  atomic.Uint64
}

// load returns key's value and records its use.
func (b *boundedMap[K, V]) load(key K) (V, bool) {
	if v, ok := b.m.Load(key); ok {
		e, ok := v.(*boundedEntry[V])
		if !ok {
			var zero V

			return zero, false
		}

		e.last.Store(b.seq.Add(1))

		return e.value, true
	}

	var zero V

	return zero, false
}

// loadOrStore returns key's value, recording a use, or stores value and
// returns it, sweeping once the map is past its cap.
func (b *boundedMap[K, V]) loadOrStore(key K, value V) (V, bool) {
	if v, ok := b.load(key); ok {
		return v, true
	}

	e := &boundedEntry[V]{
		value: value,
	}

	e.last.Store(b.seq.Add(1))

	actual, loaded := b.m.LoadOrStore(key, e)
	if loaded {
		ae, ok := actual.(*boundedEntry[V])
		if !ok {
			return value, false
		}

		ae.last.Store(b.seq.Add(1))

		return ae.value, true
	}

	if b.count.Add(1) >= maxBoundedOrigins {
		b.sweep()
	}

	return value, false
}

// sweep drops the least recently used entries down to boundedLowWater. It
// never drops an entry whose last-use value changed since it looked, and
// only one sweep runs at a time.
func (b *boundedMap[K, V]) sweep() {
	if !b.sweeping.CompareAndSwap(false, true) {
		return
	}

	defer b.sweeping.Store(false)

	type item struct {
		key   any
		last  uint64
		entry *boundedEntry[V]
	}

	items := make([]item, 0, maxBoundedOrigins)

	b.m.Range(func(key, value any) bool {
		e, ok := value.(*boundedEntry[V])
		if !ok {
			return true
		}

		items = append(items, item{
			key:   key,
			last:  e.last.Load(),
			entry: e,
		})

		return true
	})

	if len(items) <= maxBoundedOrigins {
		return
	}

	slices.SortFunc(items, func(a, b item) int {
		return cmp.Compare(a.last, b.last)
	})

	for _, it := range items[:len(items)-boundedLowWater] {
		if it.entry.last.Load() != it.last {
			continue
		}

		if b.m.CompareAndDelete(it.key, it.entry) {
			b.count.Add(-1)
		}
	}
}
