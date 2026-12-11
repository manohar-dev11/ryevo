package lobby

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"sync"
	"sync/atomic"
	"time"
)

const Subprotocol = "ryevo.v1.json"
const MaxMessageBytes = 16 << 10

const (
	CloseSession  = 4401
	CloseRoom     = 4404
	CloseReplaced = 4409
	CloseRetry    = 1013
)

type Fault struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable,omitempty"`
}

func (e *Fault) Error() string { return e.Message }

var (
	ErrUnavailable = &Fault{Code: "ROOM_UNAVAILABLE", Message: "This room or invitation is unavailable."}
	ErrFull        = &Fault{Code: "ROOM_FULL", Message: "There is no available place for that role."}
	ErrBusy        = &Fault{Code: "ROOM_BUSY", Message: "The room is busy. Try again shortly.", Retryable: true}
	ErrInvalid     = &Fault{Code: "INVALID_INPUT", Message: "The request is invalid."}
	ErrForbidden   = &Fault{Code: "FORBIDDEN", Message: "This action is unavailable to your room role."}
	ErrStale       = &Fault{Code: "STALE_STATE", Message: "The room changed. Review the latest state and try again.", Retryable: true}
	ErrConflict    = &Fault{Code: "REQUEST_ID_CONFLICT", Message: "This request ID has already been used."}
	ErrSession     = &Fault{Code: "SESSION_EXPIRED", Message: "Your guest session has expired."}
	ErrLimit       = &Fault{Code: "ROOM_LIMIT", Message: "The server has reached its room capacity.", Retryable: true}
	ErrPhase       = &Fault{Code: "INVALID_PHASE", Message: "This action is unavailable in the current phase."}
	ErrNoGame      = &Fault{Code: "GAME_UNAVAILABLE", Message: "Choose an available game to create, configure, or start a match."}
	ErrRoster      = &Fault{Code: "ROSTER_NOT_READY", Message: "A match needs enough connected players, and every player must be ready."}
	ErrMatch       = &Fault{Code: "MATCH_MISMATCH", Message: "This command belongs to a different match."}
	ErrStaleAction = &Fault{Code: "STALE_ACTION", Message: "Play has moved on. Review the latest match state.", Retryable: true}
	ErrAction      = &Fault{Code: "ACTION_REJECTED", Message: "The game rules reject this action."}
)

type Command struct {
	Version   int             `json:"v"`
	Type      string          `json:"type"`
	RequestID string          `json:"requestId"`
	Stream    string          `json:"streamId,omitempty"`
	Revision  uint64          `json:"revision,omitempty"`
	Payload   json.RawMessage `json:"payload"`
}

type Frame struct {
	Version   int        `json:"v"`
	Type      string     `json:"type"`
	RequestID string     `json:"requestId,omitempty"`
	Stream    string     `json:"streamId,omitempty"`
	Revision  uint64     `json:"revision,omitempty"`
	Time      *time.Time `json:"serverTime,omitempty"`
	Room      *Snapshot  `json:"room,omitempty"`
	Error     *Fault     `json:"error,omitempty"`
	Duplicate bool       `json:"duplicate,omitempty"`
}

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func ValidRequestID(id string) bool { return requestIDPattern.MatchString(id) }

func DecodeJSON(reader io.Reader, value any) error {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return ErrInvalid
	}
	return nil
}

func ParseCommand(data []byte) (Command, error) {
	var cmd Command
	if err := DecodeJSON(bytes.NewReader(data), &cmd); err != nil {
		return Command{}, ErrInvalid
	}
	if !ValidRequestID(cmd.RequestID) {
		return Command{}, ErrInvalid
	}
	if cmd.Version != 1 {
		return cmd, &Fault{Code: "UNSUPPORTED_VERSION", Message: "This client does not speak protocol v1."}
	}
	if len(cmd.Type) > 40 || len(cmd.Stream) > 64 {
		return Command{}, ErrInvalid
	}
	return cmd, nil
}

func payload[T any](cmd Command) (T, error) {
	var value T
	var pointer *T
	if err := DecodeJSON(bytes.NewReader(cmd.Payload), &pointer); err != nil || pointer == nil {
		return value, ErrInvalid
	}
	return *pointer, nil
}

type Termination struct {
	Code   int
	Reason string
}

// Peer is a mailbox between the owner and the transport. It does not hold a socket.
type Peer struct {
	messages    chan Frame
	done        chan struct{}
	once        sync.Once
	termination Termination
	owner       atomic.Pointer[room]
}

func NewPeer() *Peer                   { return &Peer{messages: make(chan Frame, 8), done: make(chan struct{})} }
func (p *Peer) Messages() <-chan Frame { return p.messages }
func (p *Peer) Done() <-chan struct{}  { return p.done }

func (p *Peer) Stop(code int, reason string) {
	p.once.Do(func() {
		p.termination = Termination{Code: code, Reason: reason}
		close(p.done)
		if owner := p.owner.Load(); owner != nil {
			owner.notify()
		}
	})
}

func (p *Peer) Termination() Termination { <-p.done; return p.termination }

func (p *Peer) stopped() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

func (p *Peer) Offer(frame Frame) {
	if p.stopped() {
		return
	}
	select {
	case p.messages <- frame:
	default:
		p.Stop(CloseRetry, "Connection fell behind")
	}
}

func (p *Peer) Reject(id string, err error) {
	var fault *Fault
	if !errors.As(err, &fault) {
		fault = ErrBusy
	}
	p.Offer(Frame{Version: 1, Type: "error", RequestID: id, Error: fault})
}
