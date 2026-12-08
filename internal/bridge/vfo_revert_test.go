package bridge

import (
	"testing"
	"time"
)

// TestTuneWithoutRadioReport: on a slice that is not the TX slice the radio
// can accept a tune and never report the new frequency. The client must keep
// the frequency it set, not fall back to the old one once the pin expires.
func TestTuneWithoutRadioReport(t *testing.T) {
	const tciPort = 50958
	radio, b := newTestBridge(t, tciPort, nil)
	startTestBridge(t, radio, b)
	time.Sleep(200 * time.Millisecond)

	c := dialTCI(t, "127.0.0.1", tciPort)
	c.expect(t, "ready;", 3*time.Second)
	radio.push("S0000ABCD|slice 0 tx=0")
	time.Sleep(200 * time.Millisecond)

	radio.quietTune.Store(true) // accept the tune, report nothing
	c.send("VFO:0,0,7047500;")
	radio.expect(t, "slice tune 0 7.047500", time.Second)
	c.expect(t, "vfo:0,0,7047500;", time.Second)

	// After the pin has expired, any unrelated status triggers a re-sync.
	time.Sleep(pinHold + 300*time.Millisecond)
	radio.push("S0000ABCD|transmit rfpower=55")
	c.expectNone(t, "vfo:0,0,14074000;", time.Second)

	// A locked slice does not move, so the client is put back.
	radio.push("S0000ABCD|slice 0 lock=1")
	time.Sleep(200 * time.Millisecond)
	c.send("VFO:0,0,14090000;")
	radio.expect(t, "slice tune 0 14.090000", time.Second)
	c.expect(t, "vfo:0,0,14090000;", time.Second)
	time.Sleep(pinHold + 300*time.Millisecond)
	radio.push("S0000ABCD|transmit rfpower=56")
	c.expect(t, "vfo:0,0,7047500;", time.Second)
}
