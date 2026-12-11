// Package game runs trusted, statically registered rules inside a room owner.
package game

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"slices"
	"time"

	"ryevo/internal/bot"
)

const (
	MaxPlayers       = 12
	MaxSettingsBytes = 2 << 10
	MaxActionBytes   = 4 << 10
	MaxViewBytes     = 48 << 10
)

var (
	ErrInput    = errors.New("invalid game input")
	ErrRejected = errors.New("action rejected by game rules")
	ErrStale    = errors.New("game action is out of date")
	ErrPhase    = errors.New("game action is unavailable in this phase")
	ErrSeat     = errors.New("game action requires a connected participant")
)

// IntegerOption describes a public setting the shared lobby form can edit.
type IntegerOption struct {
	Key     string          `json:"key"`
	Label   string          `json:"label"`
	Min     int             `json:"min"`
	Max     int             `json:"max"`
	Default int             `json:"default"`
	Choices []IntegerChoice `json:"choices,omitempty"`
}

type IntegerChoice struct {
	Value int    `json:"value"`
	Label string `json:"label"`
}

type TextOption struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	MaxBytes int    `json:"maxBytes"`
}

type Availability string

const (
	Available  Availability = "available"
	ComingSoon Availability = "coming_soon"
	Disabled   Availability = "disabled"
)

type Definition struct {
	Availability          Availability     `json:"availability"`
	TextOption            *TextOption      `json:"textOption,omitempty"`
	MinHumanPlayers       int              `json:"minHumanPlayers,omitempty"`
	AllowHostRoundSkip    bool             `json:"-"`
	Key                   string           `json:"key"`
	Name                  string           `json:"name"`
	MinPlayers            int              `json:"minPlayers"`
	MaxPlayers            int              `json:"maxPlayers"`
	ViewVersion           int              `json:"viewVersion,omitempty"`
	Options               []IntegerOption  `json:"options,omitempty"`
	ComputerDifficulties  []bot.Difficulty `json:"computerDifficulties,omitempty"`
	AllowActiveSpectating bool             `json:"-"`
	ProgressInterval      time.Duration    `json:"-"`
	MinimumComputerDelay  time.Duration    `json:"-"`
}

type Participant struct {
	MemberID  string `json:"memberId"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
	Forfeited bool   `json:"forfeited"`
	Computer  bool   `json:"computer,omitempty"`
}

// Context is a point-in-time copy. Member IDs are stable for the life of a match.
type Context struct {
	Now      time.Time
	WindowID uint64
	Players  []Participant
}

type Setup struct {
	Context
	Seed      uint64
	Rematch   bool
	GameIndex uint64 // Zero-based match start index for this game in the room.
}

type TimerKind string

const (
	Countdown    TimerKind = "countdown"
	Turn         TimerKind = "turn"
	Round        TimerKind = "round"
	Reveal       TimerKind = "reveal"
	Intermission TimerKind = "intermission"
	MatchLimit   TimerKind = "match"
)

// Window is an action barrier. An untimed window has a zero deadline.
type Window struct {
	Kind     TimerKind
	Deadline time.Time
	Actions  bool
}

type EventKind string

const (
	Timeout      EventKind = "timeout"
	HostSkipped  EventKind = "host_skipped"
	Connected    EventKind = "connected"
	Disconnected EventKind = "disconnected"
	Departed     EventKind = "departed"
)

type Event struct {
	Kind   EventKind
	Timer  TimerKind   // Timeout only.
	Player Participant // Presence events only.
}

type Opening[S any] struct {
	State    S
	Window   Window
	Duration time.Duration // Optional hard limit from the beginning of play.
}

// A nil Window preserves the current barrier. Set a Window to revoke all intents
// from the preceding barrier, including when the new phase has no timer or actions.
type Step[S any] struct {
	State  S
	Window *Window
	Finish *Finish
}

// Module uses concrete types for settings, private state, intents and both views.
// Calls are sequential. Projections, scoring and validation must be read-only.
// Rules must do bounded work and use the supplied time, with no background work.
type Module[C, S, A, P, V any] interface {
	Definition() Definition
	Settings(C) (C, error)
	Start(Setup, C) (Opening[S], error)
	ValidateAction(Context, S, Participant, A) error
	ApplyAction(Context, S, Participant, A) Step[S]
	OnEvent(Context, S, Event) Step[S]
	PlayerView(Context, S, Participant) P
	SpectatorView(Context, S) V
	Results(S) Scores
	Cleanup(S)
}

type Registration struct {
	definition Definition
	configure  func(json.RawMessage) (json.RawMessage, error)
	start      func(Setup, json.RawMessage) (running, Window, time.Duration, error)
}

func Register[C, S, A, P, V any](module Module[C, S, A, P, V]) Registration {
	return register(module, nil, nil)
}

func register[C, S, A, P, V any](module Module[C, S, A, P, V], difficulties []bot.Difficulty,
	planner func(C) computerPlanner[S],
) Registration {
	definition := module.Definition()
	definition.Availability = Available
	definition.ComputerDifficulties = slices.Clone(difficulties)
	return Registration{
		definition: definition,
		configure: func(raw json.RawMessage) (json.RawMessage, error) {
			var input C
			if len(raw) != 0 && decodeObject(raw, MaxSettingsBytes, &input) != nil {
				return nil, ErrInput
			}
			settings, err := module.Settings(input)
			if err != nil {
				return nil, ErrInput
			}
			return encodeObject(settings, MaxSettingsBytes)
		},
		start: func(setup Setup, settings json.RawMessage) (running, Window, time.Duration, error) {
			var config C
			if err := decodeObject(settings, MaxSettingsBytes, &config); err != nil {
				return nil, Window{}, 0, err
			}
			opening, err := module.Start(setup, config)
			if err != nil {
				return nil, Window{}, 0, err
			}
			instance := &instance[C, S, A, P, V]{module: module, state: opening.State}
			if planner != nil {
				instance.computer = planner(config)
			}
			return instance, opening.Window, opening.Duration, nil
		},
	}
}

// CatalogOnly adds discovery metadata without a playable rules entry.
func CatalogOnly(key, name string, minPlayers, maxPlayers int, status Availability) Registration {
	return Registration{definition: Definition{Key: key, Name: name, MinPlayers: minPlayers, MaxPlayers: maxPlayers, Availability: status}}
}

func (r *Registration) Playable() bool {
	return r != nil && r.definition.Availability == Available && r.start != nil
}

type Registry struct {
	entries map[string]*Registration
	order   []string
}

var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
var optionPattern = regexp.MustCompile(`^[a-z][a-zA-Z0-9_]{0,31}$`)

func NewRegistry(entries ...Registration) (*Registry, error) {
	registry := &Registry{entries: make(map[string]*Registration, len(entries))}
	for _, entry := range entries {
		d := entry.definition
		if !keyPattern.MatchString(d.Key) || d.Name == "" || len(d.Name) > 80 ||
			d.MinPlayers < 1 || d.MaxPlayers < d.MinPlayers || d.MaxPlayers > MaxPlayers ||
			len(d.Options) > 16 || registry.entries[d.Key] != nil {
			return nil, errors.New("invalid or duplicate game registration")
		}
		if !entry.Playable() {
			if entry.start != nil || (d.Availability != ComingSoon && d.Availability != Disabled) {
				return nil, errors.New("invalid game availability")
			}
			registry.entries[d.Key] = &entry
			registry.order = append(registry.order, d.Key)
			continue
		}
		if d.ViewVersion < 1 {
			return nil, errors.New("invalid view version")
		}
		var levels []bot.Difficulty
		for _, difficulty := range d.ComputerDifficulties {
			if !difficulty.Valid() || slices.Contains(levels, difficulty) {
				return nil, errors.New("invalid computer difficulty")
			}
			levels = append(levels, difficulty)
		}
		defaults, err := entry.Settings(nil)
		if err != nil {
			return nil, errors.New("invalid default game settings")
		}
		var values map[string]json.RawMessage
		_ = json.Unmarshal(defaults, &values)
		seen := make(map[string]bool, len(d.Options))
		for _, option := range d.Options {
			var declared *int
			if !optionPattern.MatchString(option.Key) || option.Label == "" || len(option.Label) > 80 || seen[option.Key] ||
				option.Default < option.Min || option.Default > option.Max ||
				json.Unmarshal(values[option.Key], &declared) != nil || declared == nil || *declared != option.Default {
				return nil, errors.New("invalid game option")
			}
			seen[option.Key] = true
			if !option.validChoices() {
				return nil, errors.New("invalid game option choices")
			}
		}
		if o := d.TextOption; o != nil {
			if !optionPattern.MatchString(o.Key) || seen[o.Key] || o.Label == "" || len(o.Label) > 80 || o.MaxBytes < 1 || o.MaxBytes > MaxSettingsBytes {
				return nil, errors.New("invalid text game option")
			}
			entry.definition.TextOption = new(*o)
		}
		if d.MinHumanPlayers < 0 || d.MinHumanPlayers > d.MinPlayers {
			return nil, errors.New("invalid human player minimum")
		}
		entry.definition.Options = cloneOptions(d.Options)
		registry.entries[d.Key] = &entry
		registry.order = append(registry.order, d.Key)
	}
	return registry, nil
}

func MustRegistry(entries ...Registration) *Registry {
	registry, err := NewRegistry(entries...)
	if err != nil {
		panic(err)
	}
	return registry
}

func (r *Registry) Lookup(key string) *Registration {
	if r == nil {
		return nil
	}
	return r.entries[key]
}

func (r *Registry) Definitions() []Definition {
	if r == nil {
		return nil
	}
	definitions := make([]Definition, 0, len(r.order))
	for _, key := range r.order {
		definitions = append(definitions, r.entries[key].Definition())
	}
	return definitions
}

func (r *Registration) Definition() Definition {
	value := r.definition
	value.Options = cloneOptions(value.Options)
	if value.TextOption != nil {
		value.TextOption = new(*value.TextOption)
	}
	value.ComputerDifficulties = slices.Clone(value.ComputerDifficulties)
	return value
}

func (o IntegerOption) validChoices() bool {
	if len(o.Choices) == 0 {
		return true
	}
	if len(o.Choices) > 16 {
		return false
	}
	seen := make(map[int]bool, len(o.Choices))
	for _, choice := range o.Choices {
		if choice.Value < o.Min || choice.Value > o.Max || choice.Label == "" || len(choice.Label) > 80 || seen[choice.Value] {
			return false
		}
		seen[choice.Value] = true
	}
	return seen[o.Default]
}

func cloneOptions(options []IntegerOption) []IntegerOption {
	result := slices.Clone(options)
	for i := range result {
		result[i].Choices = slices.Clone(result[i].Choices)
	}
	return result
}

// Settings returns normalized, public configuration. Private setup belongs in Start.
func (r *Registration) Settings(raw json.RawMessage) (json.RawMessage, error) {
	if !r.Playable() {
		return nil, ErrInput
	}
	return r.configure(raw)
}

func decodeObject(raw json.RawMessage, limit int, out any) error {
	body := bytes.TrimSpace(raw)
	if len(raw) > limit || len(body) == 0 || body[0] != '{' {
		return ErrInput
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil || !errors.Is(decoder.Decode(new(any)), io.EOF) {
		return ErrInput
	}
	return nil
}

func encodeObject(value any, limit int) (json.RawMessage, error) {
	data, err := json.Marshal(value)
	if err != nil || len(data) == 0 || len(data) > limit || data[0] != '{' {
		return nil, ErrInput
	}
	return data, nil
}

type transition struct {
	window *Window
	finish *Finish
}

// running erases only the registry boundary. The instance retains typed state.
type running interface {
	act(Context, Participant, json.RawMessage) (transition, error)
	event(Context, Event) transition
	view(Context, *Participant) (json.RawMessage, error)
	results() Scores
	cleanup()
	prepareComputer(Context, Participant, bot.Difficulty, uint64) (bot.Plan, bool)
}

type instance[C, S, A, P, V any] struct {
	module   Module[C, S, A, P, V]
	state    S
	computer computerPlanner[S]
}

func (i *instance[C, S, A, P, V]) act(ctx Context, player Participant, raw json.RawMessage) (transition, error) {
	var action A
	if err := decodeObject(raw, MaxActionBytes, &action); err != nil {
		return transition{}, err
	}
	if err := i.module.ValidateAction(ctx, i.state, player, action); err != nil {
		return transition{}, ErrRejected
	}
	step := i.module.ApplyAction(ctx, i.state, player, action)
	i.state = step.State
	return transition{step.Window, step.Finish}, nil
}

func (i *instance[C, S, A, P, V]) event(ctx Context, event Event) transition {
	step := i.module.OnEvent(ctx, i.state, event)
	i.state = step.State
	return transition{step.Window, step.Finish}
}

func (i *instance[C, S, A, P, V]) view(ctx Context, player *Participant) (json.RawMessage, error) {
	if player != nil {
		return encodeObject(i.module.PlayerView(ctx, i.state, *player), MaxViewBytes)
	}
	return encodeObject(i.module.SpectatorView(ctx, i.state), MaxViewBytes)
}

func (i *instance[C, S, A, P, V]) results() Scores { return i.module.Results(i.state) }
func (i *instance[C, S, A, P, V]) cleanup()        { i.module.Cleanup(i.state) }
