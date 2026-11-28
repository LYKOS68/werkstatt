// Package capabilities contains reusable, dependency-free Go mechanisms.
//
// The types in this file are reference building blocks for systems that need
// explicit dispatch, bounded event history, consistent state publication and
// deterministic rectangle operations.
package capabilities

import (
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

// ErrUnknownKind is returned when a dispatcher has no handler for a message kind.
var ErrUnknownKind = errors.New("unknown message kind")

// Handler processes one message value. Handlers should not mutate the registry.
type Handler[M any] func(M) error

// Dispatcher routes messages through an explicit handler table.
type Dispatcher[K comparable, M any] struct {
	mu       sync.RWMutex
	handlers map[K]Handler[M]
}

// NewDispatcher creates an empty dispatcher.
func NewDispatcher[K comparable, M any]() *Dispatcher[K, M] {
	return &Dispatcher[K, M]{handlers: make(map[K]Handler[M])}
}

// Register associates kind with handler. Register during setup, before concurrent dispatch.
func (d *Dispatcher[K, M]) Register(kind K, handler Handler[M]) error {
	if handler == nil {
		return errors.New("nil handler")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.handlers == nil {
		d.handlers = make(map[K]Handler[M])
	}
	d.handlers[kind] = handler
	return nil
}

// Dispatch invokes the handler registered for kind.
func (d *Dispatcher[K, M]) Dispatch(kind K, msg M) error {
	d.mu.RLock()
	handler := d.handlers[kind]
	d.mu.RUnlock()
	if handler == nil {
		return ErrUnknownKind
	}
	return handler(msg)
}

// EventRing is a bounded, concurrency-safe history of the latest events.
type EventRing[T any] struct {
	mu    sync.Mutex
	items []T
	next  int
	count int
}

// NewEventRing creates a ring with a fixed positive capacity.
func NewEventRing[T any](capacity int) *EventRing[T] {
	if capacity < 1 {
		panic("event ring capacity must be positive")
	}
	return &EventRing[T]{items: make([]T, capacity)}
}

// Add appends an event, overwriting the oldest event when the ring is full.
func (r *EventRing[T]) Add(value T) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[r.next] = value
	r.next = (r.next + 1) % len(r.items)
	if r.count < len(r.items) {
		r.count++
	}
}

// Snapshot returns events from oldest to newest without exposing the backing array.
func (r *EventRing[T]) Snapshot() []T {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]T, r.count)
	start := (r.next - r.count + len(r.items)) % len(r.items)
	for i := range out {
		out[i] = r.items[(start+i)%len(r.items)]
	}
	return out
}

// Len returns the number of retained events.
func (r *EventRing[T]) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.count
}

// SnapshotCell publishes immutable snapshots atomically.
// Callers must treat published values as immutable after Store.
type SnapshotCell[T any] struct {
	value atomic.Pointer[T]
}

// Store atomically publishes a pointer to a fully constructed snapshot.
func (c *SnapshotCell[T]) Store(snapshot *T) {
	c.value.Store(snapshot)
}

// Load returns the currently published immutable snapshot, or nil before first Store.
func (c *SnapshotCell[T]) Load() *T {
	return c.value.Load()
}

// Update serializes read-modify-publish operations and publishes a new snapshot.
// The callback must return a fresh value and must not retain mutable aliases to it.
type SnapshotStore[T any] struct {
	mu    sync.Mutex
	value atomic.Pointer[T]
}

// NewSnapshotStore initializes a store with its first value.
func NewSnapshotStore[T any](initial *T) *SnapshotStore[T] {
	if initial == nil {
		panic("initial snapshot must not be nil")
	}
	s := &SnapshotStore[T]{}
	s.value.Store(initial)
	return s
}

// Load returns the current immutable snapshot pointer.
func (s *SnapshotStore[T]) Load() *T {
	return s.value.Load()
}

// Update builds and atomically publishes the next snapshot.
func (s *SnapshotStore[T]) Update(build func(current *T) *T) {
	if build == nil {
		panic("snapshot builder must not be nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := build(s.value.Load())
	if next == nil {
		panic("snapshot builder returned nil")
	}
	s.value.Store(next)
}

// Point is an integer coordinate in a 2D plane.
type Point struct {
	X int
	Y int
}

// Rect uses half-open bounds: [Left, Right) × [Top, Bottom).
type Rect struct {
	Left   int
	Top    int
	Right  int
	Bottom int
}

// Valid reports whether the rectangle has positive width and height.
func (r Rect) Valid() bool {
	return r.Left < r.Right && r.Top < r.Bottom
}

// Contains reports whether p lies inside the half-open rectangle.
func (r Rect) Contains(p Point) bool {
	return r.Valid() && p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom
}

// Intersects reports whether r and other share a non-empty area.
func (r Rect) Intersects(other Rect) bool {
	return r.Valid() && other.Valid() &&
		r.Left < other.Right && other.Left < r.Right &&
		r.Top < other.Bottom && other.Top < r.Bottom
}

// Intersection returns the shared area and false when it is empty.
func (r Rect) Intersection(other Rect) (Rect, bool) {
	out := Rect{
		Left:   max(r.Left, other.Left),
		Top:    max(r.Top, other.Top),
		Right:  min(r.Right, other.Right),
		Bottom: min(r.Bottom, other.Bottom),
	}
	if !out.Valid() {
		return Rect{}, false
	}
	return out, true
}

// Clamp moves a valid rectangle inside bounds while preserving its size when possible.
// If the rectangle is larger than bounds on an axis, it is pinned to bounds on that axis.
func (r Rect) Clamp(bounds Rect) (Rect, bool) {
	if !r.Valid() || !bounds.Valid() {
		return Rect{}, false
	}
	width, height := r.Right-r.Left, r.Bottom-r.Top
	if width >= bounds.Right-bounds.Left {
		r.Left, r.Right = bounds.Left, bounds.Right
	} else {
		if r.Left < bounds.Left {
			r.Left = bounds.Left
		}
		if r.Right > bounds.Right {
			r.Left = bounds.Right - width
		}
		r.Right = r.Left + width
	}
	if height >= bounds.Bottom-bounds.Top {
		r.Top, r.Bottom = bounds.Top, bounds.Bottom
	} else {
		if r.Top < bounds.Top {
			r.Top = bounds.Top
		}
		if r.Bottom > bounds.Bottom {
			r.Top = bounds.Bottom - height
		}
		r.Bottom = r.Top + height
	}
	return r, true
}


// BuildInfo is the reproducible metadata attached to one build or pipeline run.
type BuildInfo struct {
	Version string
	Commit  string
	Go      string
	BuiltAt string
}

// Logger is the minimal structured logging contract used by pipeline components.
type Logger interface {
	Log(level, component, event, message string, fields map[string]any)
}

// LogRecord is one structured event. Field names are stable machine-readable keys.
type LogRecord struct {
	Time      string         `json:"time"`
	Level     string         `json:"level"`
	RunID     string         `json:"run_id"`
	Component string         `json:"component"`
	Event     string         `json:"event"`
	Message   string         `json:"message"`
	Fields    map[string]any `json:"fields,omitempty"`
}

// JSONLogger writes one JSON record per line to a concurrency-safe writer.
type JSONLogger struct {
	mu    sync.Mutex
	w     interface{ Write([]byte) (int, error) }
	runID string
}

// NewJSONLogger creates a JSON-lines logger. The writer is typically os.Stdout or a file.
func NewJSONLogger(w interface{ Write([]byte) (int, error) }) *JSONLogger {
	return NewJSONLoggerWithRunID(w, "")
}

// NewJSONLoggerWithRunID creates a JSON-lines logger with a stable pipeline run identifier.
func NewJSONLoggerWithRunID(w interface{ Write([]byte) (int, error) }, runID string) *JSONLogger {
	if w == nil {
		panic("logger writer must not be nil")
	}
	return &JSONLogger{w: w, runID: runID}
}

// Log serializes each event into one JSON line; write errors are intentionally returned by LogErr.
func (l *JSONLogger) Log(level, component, event, message string, fields map[string]any) {
	// LogErr is available when callers need to handle serialization or writer failures.
	_ = l.LogErr(level, component, event, message, fields)
}

// LogErr writes one event and returns encoding or writer failures.
func (l *JSONLogger) LogErr(level, component, event, message string, fields map[string]any) error {
	if l == nil || l.w == nil {
		return errors.New("logger is not initialized")
	}
	record := LogRecord{
		Time:      time.Now().UTC().Format(time.RFC3339Nano),
		RunID:     l.runID,
		Level:     level,
		Component: component,
		Event:     event,
		Message:   message,
		Fields:    fields,
	}
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	l.mu.Lock()
	defer l.mu.Unlock()
	_, err = l.w.Write(data)
	return err
}
