package envx

import (
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"strings"
	"sync"
	"time"
)

// Load reads configuration into a new T using defaults, .env, custom providers,
// and environment variables. It returns *Error when one field fails and
// *MultiError when multiple fields fail. Provider and option errors are returned
// directly as wrapped sentinel errors.
func Load[T any](opts ...Option) (*T, error) {
	_, cfg, err := loadInternal[T](opts...)
	return cfg, err
}

func loadInternal[T any](opts ...Option) (map[string]any, *T, error) {
	o := prepareOptions[T](opts)
	if o.optionErr != nil {
		return nil, nil, o.optionErr
	}

	fieldKeys := make(map[string]bool)
	if t, err := resolveStructType[T](); err == nil {
		plan, err := planFor(t)
		if err != nil {
			return nil, nil, err
		}
		collectFieldKeys(plan, o.prefix, fieldKeys)
	}

	values := make(map[string]any)
	for _, p := range o.providers {
		v, err := p.Values()
		if err != nil {
			return nil, nil, fmt.Errorf("%w: provider %T: %w", ErrProvider, p, err)
		}
		pa, ok := p.(prefixAware)
		if o.prefix != "" && (!ok || !pa.PrefixAware()) {
			v = applyPrefix(v, o.prefix)
		}
		v, err = normalizeProviderValues(p, v, fieldKeys)
		if err != nil {
			return nil, nil, err
		}
		for k, val := range v {
			values[k] = val
		}
	}

	var cfg T
	if err := parse(&cfg, values, o.prefix, o.logger); err != nil {
		return nil, nil, err
	}

	if err := runOptionValidator(o.validator, &cfg); err != nil {
		return nil, nil, err
	}

	if err := runTypeValidator(&cfg); err != nil {
		return nil, nil, err
	}

	return values, &cfg, nil
}

func prepareOptions[T any](opts []Option) *options {
	o := defaultOptions()
	o.configType = reflect.TypeOf((*T)(nil))
	for _, opt := range opts {
		opt(o)
	}
	finalizeOptions[T](o)
	return o
}

func finalizeOptions[T any](o *options) {
	if o.logger == nil {
		o.logger = noopLogger{}
	}

	customProviders := o.providers
	baseProviders := []Provider{
		DefaultsWithPrefix[T](o.prefix),
		FileOptional(".env"),
	}
	if o.precedence == PrecedenceCustomWins {
		o.providers = append(baseProviders, Env())
		o.providers = append(o.providers, customProviders...)
		return
	}

	o.providers = append(baseProviders, customProviders...)
	o.providers = append(o.providers, Env())
}

func (l *Loader[T]) reloadConfig(o *options) {
	l.reloadMu.Lock()
	defer l.reloadMu.Unlock()

	_, newConfig, err := loadInternal[T](l.opts...)
	if err != nil {
		l.logReloadError(o, "reload failed", err)
		return
	}

	l.mu.Lock()
	oldConfig := l.config
	if reflect.DeepEqual(oldConfig, newConfig) {
		l.mu.Unlock()
		return
	}
	l.config = newConfig
	l.version++
	l.mu.Unlock()

	l.triggerOnReload(o, deepCopy(oldConfig), deepCopy(newConfig))
}

func (l *Loader[T]) logReloadError(o *options, msg string, err error) {
	o.logger.Printf("envx: %s: %v\n", msg, err)
	if o.onReloadError != nil {
		o.onReloadError(err)
	}
}

func (l *Loader[T]) triggerOnReload(o *options, oldConfig, newConfig *T) {
	if l.onReload == nil {
		return
	}

	defer func() {
		if r := recover(); r != nil {
			err := fmt.Errorf("envx: reload callback panic: %v", r)
			if o.logger != nil {
				o.logger.Printf("%v\n", err)
			}
			if o.onReloadError != nil {
				o.onReloadError(err)
			}
		}
	}()

	l.onReload(oldConfig, newConfig)
}

func runOptionValidator[T any](validator func(any) error, cfg *T) error {
	if validator == nil {
		return nil
	}
	return wrapValidationError(validator(cfg))
}

func runTypeValidator[T any](cfg *T) error {
	v, ok := any(cfg).(Validator)
	if !ok {
		return nil
	}
	return wrapValidationError(v.Validate())
}

func wrapValidationError(err error) error {
	if err == nil {
		return nil
	}
	return &Error{Field: "config", Err: fmt.Errorf("%w: %w", ErrValidation, err)}
}

// MustLoad is like Load but panics when loading fails.
func MustLoad[T any](opts ...Option) *T {
	cfg, err := Load[T](opts...)
	if err != nil {
		panic(err)
	}
	return cfg
}

// Loader loads T, keeps the current value, and can watch a file for changes.
type Loader[T any] struct {
	opts       []Option
	config     *T
	version    int64
	stop       chan struct{}
	watchWG    sync.WaitGroup
	mu         sync.RWMutex
	reloadMu   sync.Mutex
	isWatching bool
	onReload   func(any, any)
}

type prefixAware interface {
	PrefixAware() bool
}

// NewLoader creates a Loader that applies opts on every load and reload.
func NewLoader[T any](opts ...Option) *Loader[T] {
	l := &Loader[T]{opts: opts}
	o := prepareOptions[T](opts)
	l.onReload = o.onReload
	return l
}

// Load loads the configuration and stores it as the current value.
func (l *Loader[T]) Load() (*T, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.loadLocked()
}

func (l *Loader[T]) loadLocked() (*T, error) {
	_, cfg, err := loadInternal[T](l.opts...)
	if err != nil {
		return nil, err
	}

	l.config = cfg
	l.version++

	return cfg, nil
}

// Get returns an independent copy of the current configuration. Exported
// fields are deep-copied. Unexported struct fields are copied by value, so
// reference values inside them (slices, maps, pointers) remain shared.
func (l *Loader[T]) Get() *T {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return deepCopy(l.config)
}

// Version returns the number of times the stored configuration was updated:
// successful Load calls, the initial load performed by StartWatching, and
// reloads that changed the configuration.
func (l *Loader[T]) Version() int64 {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.version
}

// StartWatching starts polling the path from WithWatch until StopWatching is called.
// It returns ErrWatchNotConfigured without WithWatch and ErrInvalidOption for bad
// options. Calling StartWatching twice is a no-op. If no configuration is loaded
// yet, StartWatching loads it synchronously and returns any load error. Watched
// file read errors are reported through the logger and WithOnReloadError while
// the last good configuration is kept.
func (l *Loader[T]) StartWatching() error {
	l.mu.RLock()
	watching := l.isWatching
	l.mu.RUnlock()
	if watching {
		return nil
	}

	o := prepareOptions[T](l.opts)
	if o.optionErr != nil {
		if o.logger != nil {
			o.logger.Printf("%v\n", o.optionErr)
		}
		return o.optionErr
	}

	if err := validateWatchOptions(o); err != nil {
		if o.logger != nil {
			o.logger.Printf("%v\n", err)
		}
		return err
	}

	if err := l.ensureConfigLoaded(o); err != nil {
		return err
	}

	// Read the initial watched file before taking the lock so Get and Version
	// are not blocked by file I/O.
	watcher := newWatchLoop(l, o, os.ReadFile)

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.isWatching {
		return nil
	}

	l.stop = make(chan struct{})
	l.watchWG = sync.WaitGroup{}
	l.watchWG.Add(1)
	l.isWatching = true

	go watcher.run(l.stop, &l.watchWG)

	return nil
}

func validateWatchOptions(o *options) error {
	if o.watchErr != nil {
		return fmt.Errorf("%w: %w", ErrInvalidOption, o.watchErr)
	}
	if o.watchPath == "" {
		return fmt.Errorf("%w: use WithWatch", ErrWatchNotConfigured)
	}
	if o.watchEvery <= 0 {
		return fmt.Errorf("%w: watch interval must be greater than zero", ErrInvalidOption)
	}
	return nil
}

type readFileFunc func(string) ([]byte, error)

type watchLoop[T any] struct {
	loader   *Loader[T]
	opts     *options
	path     string
	interval time.Duration
	readFile readFileFunc

	lastHash   [sha256.Size]byte
	haveHash   bool
	missing    bool
	initialErr error
}

func newWatchLoop[T any](loader *Loader[T], opts *options, readFile readFileFunc) watchLoop[T] {
	if readFile == nil {
		readFile = os.ReadFile
	}
	w := watchLoop[T]{
		loader:   loader,
		opts:     opts,
		path:     opts.watchPath,
		interval: opts.watchEvery,
		readFile: readFile,
	}

	// Take the initial signature synchronously so edits made right after
	// StartWatching returns are not missed.
	if data, err := w.readFile(w.path); err == nil {
		w.lastHash = sha256.Sum256(data)
		w.haveHash = true
	} else {
		w.missing = true
		w.initialErr = err
	}
	return w
}

func (w watchLoop[T]) run(stop <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()

	if w.initialErr != nil {
		w.reportReadError(w.initialErr)
	}

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			data, err := w.readFile(w.path)
			if err != nil {
				if !w.missing {
					w.missing = true
					w.reportReadError(err)
				}
				continue
			}

			sum := sha256.Sum256(data)
			w.missing = false
			if w.haveHash && sum == w.lastHash {
				continue
			}

			w.lastHash = sum
			w.haveHash = true
			w.loader.reloadConfig(w.opts)
		}
	}
}

func (w watchLoop[T]) reportReadError(err error) {
	wrapped := fmt.Errorf("envx: watch %s: %w", w.path, err)
	if w.opts.logger != nil {
		w.opts.logger.Printf("%v\n", wrapped)
	}
	if w.opts.onReloadError != nil {
		w.opts.onReloadError(wrapped)
	}
}

func (l *Loader[T]) ensureConfigLoaded(o *options) error {
	l.mu.RLock()
	loaded := l.config != nil
	l.mu.RUnlock()
	if loaded {
		return nil
	}

	_, cfg, err := loadInternal[T](l.opts...)
	if err != nil {
		l.logReloadError(o, "watch load failed", err)
		return err
	}

	l.mu.Lock()
	if l.config == nil {
		l.config = cfg
		l.version++
	}
	l.mu.Unlock()
	return nil
}

// StopWatching stops the watcher and waits for it to exit.
func (l *Loader[T]) StopWatching() {
	l.mu.Lock()
	if !l.isWatching {
		l.mu.Unlock()
		return
	}

	stop := l.stop
	wg := &l.watchWG

	l.stop = nil
	l.isWatching = false
	l.mu.Unlock()

	if stop != nil {
		close(stop)
	}

	wg.Wait()
}

type keyValidationSkipper interface {
	skipKeyValidation() bool
}

type unknownLowercaseIgnorer interface {
	ignoreUnknownLowercaseKeys() bool
}

// collectFieldKeys maps each leaf config key to whether it came from an
// explicit name tag.
func collectFieldKeys(plan *structPlan, prefix string, out map[string]bool) {
	for _, fp := range plan.fields {
		switch fp.kind {
		case planNested, planNestedPointer:
			collectFieldKeys(fp.plan, prefix, out)
		default:
			key := withPrefix(prefix, fp.key)
			explicit := fp.tag.Name != ""
			if prev, ok := out[key]; ok {
				out[key] = prev || explicit
			} else {
				out[key] = explicit
			}
		}
	}
}

// normalizeProviderValues validates provider keys.
//
// A field without a name tag requires a SCREAMING_SNAKE_CASE key. Lowercase
// keys for auto-named fields fail with ErrInvalidKey. A field with a name tag
// matches that name exactly, whatever its case. Unrelated lowercase keys are
// ignored for Env and rejected for other providers.
func normalizeProviderValues(p Provider, values map[string]any, fieldKeys map[string]bool) (map[string]any, error) {
	if s, ok := p.(keyValidationSkipper); ok && s.skipKeyValidation() {
		return values, nil
	}
	ignoreUnknown := false
	if e, ok := p.(unknownLowercaseIgnorer); ok && e.ignoreUnknownLowercaseKeys() {
		ignoreUnknown = true
	}

	out := make(map[string]any, len(values))
	for k, v := range values {
		if explicit, ok := fieldKeys[k]; ok && explicit {
			out[k] = v
			continue
		}
		if isScreamingSnake(k) {
			out[k] = v
			continue
		}
		_, known := fieldKeys[strings.ToUpper(k)]
		if ignoreUnknown && !known {
			continue
		}
		if ignoreUnknown {
			explicit, _ := fieldKeys[strings.ToUpper(k)]
			if explicit {
				continue
			}
		}
		return nil, &Error{Field: k, Err: fmt.Errorf("%w: key %q must be SCREAMING_SNAKE_CASE", ErrInvalidKey, k)}
	}
	return out, nil
}

func applyPrefix(values map[string]any, prefix string) map[string]any {
	if prefix == "" {
		return values
	}
	p := prefix + "_"
	prefixed := make(map[string]any, len(values))

	// Preserve explicitly prefixed keys first. Compare case-insensitively so
	// a lowercase prefixed key is not prefixed twice.
	for k, v := range values {
		if strings.HasPrefix(strings.ToUpper(k), p) {
			prefixed[k] = v
		}
	}

	// Prefix only non-prefixed keys, without overriding explicit ones.
	for k, v := range values {
		if strings.HasPrefix(strings.ToUpper(k), p) {
			continue
		}
		target := p + k
		if _, exists := prefixed[target]; exists {
			continue
		}
		prefixed[target] = v
	}
	return prefixed
}
