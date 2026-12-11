package flex

import (
	"fmt"
	"strings"
	"time"
)

// Headless makes the connection register as its own GUI client (a station).
// The radio ties slices to a GUI client: a non-GUI client such as SmartSDR
// DAX or SliceTCI in its normal mode can only bind to a station that some GUI
// program opened. In headless mode SliceTCI is that station. It owns its
// slices, and no SmartSDR, Maestro or other GUI client must run.
//
// Set it with SetHeadless before Connect. A change applies from the next
// session, because a connection cannot change its client type.
type Headless struct {
	Enabled bool
	Station string // station name other clients see
	// ClientID is the UUID the radio gave in an earlier session. Sending it
	// again makes the radio see the same station. Empty: a new station.
	ClientID string
	// Profile is a global profile to load after registration, for example
	// one saved in SmartSDR that opens the slices. Empty: none.
	Profile string
	FreqHz  int64 // frequency of a slice that SliceTCI creates

	// WantSlices returns the slice letters the channels use. It is called
	// with no lock held.
	WantSlices func() []string
	// OnClientID receives the UUID the radio assigned, to keep for the next
	// session. It is called on the connection reader and must not block.
	OnClientID func(id string)
}

// headlessState is the per-session progress of headless mode.
type headlessState struct {
	registered   bool // "client gui" accepted: we are the bound station
	sliceSubDone bool // "sub slice all" answered: the slice list is complete
	profileDone  bool // no profile, or its load answered
	creating     bool // a "slice create" is in flight
	ownAtCreate  int  // our slices when the create went out
	createGen    int  // numbers each create, so a late timer does not clear a newer one
	created      int  // slices created this session
	gaveUp       bool // creation failed or did not give the letters; stop for this session
}

// maxSliceCreates bounds slice creation per session. A radio that hands out
// letters in an unexpected order must not get an endless stream of creates.
const maxSliceCreates = 8

// profileSettle is how long the slices of a loaded profile may take to
// show up after the radio answered the load. Slices still missing then are
// created.
var profileSettle = 2 * time.Second

// sliceCreateTimeout is how long an accepted "slice create" may wait for the
// new slice's status before the next create can go out.
const sliceCreateTimeout = 5 * time.Second

// SetHeadless sets the headless configuration for the next session.
func (r *Radio) SetHeadless(h Headless) {
	r.mu.Lock()
	r.hl = h
	r.mu.Unlock()
}

// HeadlessEnabled reports whether headless mode is configured.
func (r *Radio) HeadlessEnabled() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.hl.Enabled
}

// resetHeadlessLocked starts a session's headless state. createGen keeps
// counting across sessions, so a timer from the last session matches nothing.
func (r *Radio) resetHeadlessLocked() {
	r.hlState = headlessState{createGen: r.hlState.createGen}
}

// registerGUI turns this connection into a GUI client. It must be the first
// command of a session, before the subscriptions.
func (r *Radio) registerGUI() {
	r.mu.Lock()
	id := r.hl.ClientID
	r.mu.Unlock()
	cmd := "client gui"
	if id != "" {
		cmd += " " + id
	}
	r.Command(cmd, func(code uint32, msg string) {
		if code != 0 {
			if id != "" {
				r.log.Warn("the radio refused the saved station id %s; registering as a new station", id)
				r.mu.Lock()
				r.hl.ClientID = ""
				r.mu.Unlock()
				r.registerGUI()
				return
			}
			r.log.Error("the radio refused to register SliceTCI as a GUI station (0x%08X %s). It allows only a few GUI clients: close one, or turn off headless mode.", code, msg)
			return
		}
		r.onRegistered(strings.TrimSpace(msg))
	})
}

func (r *Radio) onRegistered(uuid string) {
	r.mu.Lock()
	if !r.connected {
		r.mu.Unlock()
		return
	}
	r.boundHandle, r.boundName = r.myHandle, r.hl.Station
	r.hlState.registered = true
	if uuid != "" {
		r.hl.ClientID = uuid
	}
	station, profile, onID := r.hl.Station, r.hl.Profile, r.hl.OnClientID
	r.hlState.profileDone = profile == ""
	r.mu.Unlock()

	r.log.Info("registered as GUI station \"%s\" (headless, client id %s)", station, uuid)
	if uuid != "" && onID != nil {
		onID(uuid)
	}
	r.Command("client program SliceTCI", nil)
	r.Command("client station "+strings.ReplaceAll(station, " ", "\x7f"), nil)
	if profile != "" {
		r.Command("profile global load "+profile, func(code uint32, msg string) {
			settle := profileSettle
			if code != 0 {
				r.log.Error("cannot load global profile \"%s\" (0x%08X %s); SliceTCI opens the slices itself", profile, code, msg)
				settle = 0
			} else {
				r.log.Info("loaded global profile \"%s\"", profile)
			}
			epoch := r.Epoch()
			time.AfterFunc(settle, func() {
				r.mu.Lock()
				same := r.Epoch() == epoch && r.hlState.registered // still this session
				if same {
					r.hlState.profileDone = true
				}
				r.mu.Unlock()
				if same {
					r.ensureSlices()
				}
			})
		})
	}
	r.ensureSlices()
	r.notify()
}

// onSliceListComplete records that the radio sent all slices it has.
func (r *Radio) onSliceListComplete(code uint32, _ string) {
	if code != 0 {
		return
	}
	r.mu.Lock()
	r.hlState.sliceSubDone = true
	r.mu.Unlock()
	r.ensureSlices()
}

// onSliceStatus ends a pending create once the new slice shows up, and then
// looks for the next missing slice.
func (r *Radio) onSliceStatus() {
	r.mu.Lock()
	if !r.hl.Enabled || !r.hlState.creating || r.ownSliceCountLocked() <= r.hlState.ownAtCreate {
		r.mu.Unlock()
		return
	}
	r.hlState.creating = false
	r.mu.Unlock()
	r.ensureSlices()
}

// EnsureSlices creates the slices the channels need and the radio does not
// have yet. It does something only in headless mode, and is safe to call at
// any time, for example after the channels changed.
func (r *Radio) EnsureSlices() { r.ensureSlices() }

func (r *Radio) ensureSlices() {
	r.mu.Lock()
	want := r.hl.WantSlices
	ready := r.headlessReadyLocked()
	r.mu.Unlock()
	if !ready || want == nil {
		return
	}
	letters := want()

	r.mu.Lock()
	if !r.headlessReadyLocked() {
		r.mu.Unlock()
		return
	}
	missing := r.missingSlicesLocked(letters)
	if len(missing) == 0 {
		r.mu.Unlock()
		return
	}
	if r.hlState.created >= maxSliceCreates {
		r.hlState.gaveUp = true
		r.mu.Unlock()
		r.log.Warn("created %d slices, but Slice %s is still missing; use slice letters from A up, or set a headless profile", maxSliceCreates, strings.Join(missing, ", "))
		return
	}
	r.hlState.creating = true
	r.hlState.ownAtCreate = r.ownSliceCountLocked()
	r.hlState.created++
	r.hlState.createGen++
	gen := r.hlState.createGen
	freq := r.hl.FreqHz
	r.mu.Unlock()

	r.log.Info("opening a slice at %.6f MHz (Slice %s is missing)", float64(freq)/1e6, strings.Join(missing, ", "))
	r.Command(fmt.Sprintf("slice create freq=%.6f mode=DIGU", float64(freq)/1e6), func(code uint32, msg string) {
		if code != 0 {
			r.log.Error("the radio refused to open a slice (0x%08X %s). Save a global profile with the slices in SmartSDR once and set it as the headless profile.", code, msg)
			r.mu.Lock()
			if r.hlState.createGen == gen {
				r.hlState.creating, r.hlState.gaveUp = false, true
			}
			r.mu.Unlock()
			return
		}
		time.AfterFunc(sliceCreateTimeout, func() {
			r.mu.Lock()
			late := r.hlState.createGen == gen && r.hlState.creating
			if late {
				r.hlState.creating = false
			}
			r.mu.Unlock()
			if late {
				r.log.Warn("the radio accepted a new slice but did not report it within %v", sliceCreateTimeout)
				r.ensureSlices()
			}
		})
	})
}

func (r *Radio) headlessReadyLocked() bool {
	s := r.hlState
	return r.hl.Enabled && r.connected && s.registered && s.sliceSubDone && s.profileDone && !s.creating && !s.gaveUp
}

// ownSliceCountLocked counts the in-use slices of our own client handle.
func (r *Radio) ownSliceCountLocked() int {
	n := 0
	for _, sl := range r.slices {
		if sl.InUse && sl.ClientHandle == r.myHandle {
			n++
		}
	}
	return n
}

// missingSlicesLocked returns the wanted letters that none of our slices has.
func (r *Radio) missingSlicesLocked(letters []string) []string {
	have := map[string]bool{}
	for _, sl := range r.slices {
		if sl.InUse && sl.ClientHandle == r.myHandle {
			have[strings.ToUpper(sl.Letter)] = true
		}
	}
	var missing []string
	for _, l := range letters {
		l = strings.ToUpper(strings.TrimSpace(l))
		if l != "" && !have[l] {
			missing = append(missing, l)
			have[l] = true // list each letter once
		}
	}
	return missing
}
