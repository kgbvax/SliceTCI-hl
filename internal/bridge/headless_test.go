package bridge

import (
	"strings"
	"testing"
	"time"

	"github.com/va3mw/SliceTCI/internal/config"
)

// startHeadless starts b in headless mode and connects it to radio.
func startHeadless(t *testing.T, radio *fakeRadio, b *Bridge) {
	t.Helper()
	b.Start()
	t.Cleanup(b.Shutdown)
	if err := b.Connect("", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
}

// waitFor polls cond until it holds or d passes.
func waitFor(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// settle waits until the bridge opened its DAX TX stream, so no request is
// still waiting for the radio (and logging) when the test ends.
func settle(t *testing.T, radio *fakeRadio) {
	t.Helper()
	waitFor(t, 3*time.Second, "DAX TX stream", func() bool { return radio.sent("stream create type=dax_tx") })
	time.Sleep(200 * time.Millisecond)
}

func (f *fakeRadio) count(prefix string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.seen {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

// In headless mode SliceTCI registers as a GUI station, opens its own
// Slice A, and serves it over TCI. It binds to no other station.
func TestHeadlessOpensOwnSlice(t *testing.T) {
	const tciPort = 50961
	radio, b := newTestBridge(t, tciPort, func(c *config.Config) { c.Headless = true })
	startHeadless(t, radio, b)

	if first := <-radio.cmds; first != "client gui" {
		t.Fatalf("first command %q, want \"client gui\"", first)
	}
	radio.expect(t, "client program SliceTCI", 3*time.Second)
	radio.expect(t, "client station SliceTCI", 3*time.Second)
	radio.expect(t, "slice create freq=14.074000 mode=DIGU", 3*time.Second)

	waitFor(t, 3*time.Second, "own station bound", func() bool {
		s := b.radio.Snapshot()
		_, ok := s.SliceByLetter("A")
		return s.Headless && s.BoundHandle == 0xABCD && s.BoundStation == "SliceTCI" && ok
	})
	snap := b.radio.Snapshot()
	if sl, _ := snap.SliceByLetter("A"); sl.Index != 1 {
		t.Errorf("bound to slice %d, want our own slice 1 (not SmartSDR's slice 0)", sl.Index)
	}

	c := dialTCI(t, "127.0.0.1", tciPort)
	c.expect(t, "ready;", 3*time.Second)
	radio.expect(t, "slice set 1 dax=1", 2*time.Second)

	waitFor(t, 3*time.Second, "client id saved", func() bool { return b.cfg.Get().HeadlessClientID == "NEW-UUID-1" })
	time.Sleep(300 * time.Millisecond)
	if n := radio.count("slice create"); n != 1 {
		t.Errorf("sent %d slice creates, want 1", n)
	}
	if radio.sent("client bind client_id=AAAA-BBBB") {
		t.Error("bound to the SmartSDR station in headless mode")
	}
	settle(t, radio)
}

func TestHeadlessRejectedIDRegistersNew(t *testing.T) {
	radio, b := newTestBridge(t, 50962, func(c *config.Config) {
		c.Headless = true
		c.HeadlessClientID = "OLD-UUID"
	})
	radio.rejectID.Store(true)
	startHeadless(t, radio, b)

	radio.expect(t, "client gui OLD-UUID", 3*time.Second)
	radio.expect(t, "client gui", 3*time.Second)
	radio.expect(t, "slice create freq=14.074000 mode=DIGU", 3*time.Second)
	waitFor(t, 3*time.Second, "new client id saved", func() bool { return b.cfg.Get().HeadlessClientID == "NEW-UUID-1" })
	settle(t, radio)
}

func TestHeadlessProfileOpensSlice(t *testing.T) {
	radio, b := newTestBridge(t, 50963, func(c *config.Config) {
		c.Headless = true
		c.HeadlessProfile = "FT8"
	})
	radio.profileSlice.Store(true)
	startHeadless(t, radio, b)

	radio.expect(t, "profile global load FT8", 3*time.Second)
	waitFor(t, 3*time.Second, "profile slice bound", func() bool {
		s := b.radio.Snapshot()
		sl, ok := s.SliceByLetter("A")
		return ok && sl.Index == 5
	})
	time.Sleep(2500 * time.Millisecond) // past the profile settle time
	if n := radio.count("slice create"); n != 0 {
		t.Errorf("sent %d slice creates after the profile opened Slice A", n)
	}
	settle(t, radio)
}

func TestHeadlessSecondChannel(t *testing.T) {
	radio, b := newTestBridge(t, 50964, nil)
	b.cfg.Update(func(c *config.Config) {
		c.Headless = true
		c.ChannelCount = 2
		c.Channels[1].Port = 50965
	})
	startHeadless(t, radio, b)

	waitFor(t, 3*time.Second, "two own slices", func() bool {
		s := b.radio.Snapshot()
		_, a := s.SliceByLetter("A")
		_, bb := s.SliceByLetter("B")
		return a && bb
	})
	time.Sleep(300 * time.Millisecond)
	if n := radio.count("slice create"); n != 2 {
		t.Errorf("sent %d slice creates, want 2", n)
	}
	settle(t, radio)
}
