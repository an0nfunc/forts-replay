// SPDX-License-Identifier: AGPL-3.0-or-later

package msg

import "fmt"

const (
	// TypeTick starts a two-frame step.
	TypeTick byte = 0xbe
	// TypeSync follows each tick and carries the step's frame.
	TypeSync byte = 0xc0

	tickLen = 28
	syncLen = 164
)

// Tick starts a two-frame step.
type Tick struct {
	Target uint32 // frame the step advances to: the following sync's frame plus 2
}

// MsgType returns TypeTick.
func (*Tick) MsgType() byte { return TypeTick }

// Sync carries the frame of a step. The decoder assigns that frame to every
// message up to the next sync.
type Sync struct {
	Frame  uint32
	Values [17]uint64 // u64 at offsets 28 to 156 of version 1383; candidate state checksums
}

// MsgType returns TypeSync.
func (*Sync) MsgType() byte { return TypeSync }

// NextFrame returns the sync's frame.
func (s *Sync) NextFrame(int64) int64 { return int64(s.Frame) }

func decodeTick(p []byte, cut int) (Message, error) {
	if err := checkStep(p, tickLen, cut, 0); err != nil {
		return nil, err
	}
	b := &body{p: p, cut: cut}
	return &Tick{Target: b.u32(24)}, nil
}

func decodeSync(p []byte, cut int) (Message, error) {
	if err := checkStep(p, syncLen, cut, 0); err != nil {
		return nil, err
	}
	b := &body{p: p, cut: cut}
	s := &Sync{Frame: b.u32(24)}
	for i := range s.Values {
		s.Values[i] = b.u64(28 + 8*i)
	}
	return s, nil
}

// checkStep checks that a record is n-cut bytes long and that its byte
// 17-cut is the type, or the type minus dec. n is at least 18.
func checkStep(p []byte, n, cut int, dec byte) error {
	if len(p) != n-cut {
		return fmt.Errorf("length %d, want %d", len(p), n-cut)
	}
	if t := p[17-cut]; t != p[0] && t != p[0]-dec {
		return fmt.Errorf("byte %d is %#02x, want %#02x", 17-cut, t, p[0])
	}
	return nil
}
