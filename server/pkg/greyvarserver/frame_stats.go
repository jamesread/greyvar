package greyvarserver

// Frame timing, to trace movement jitter (webclient perfTrace.js and the
// `debug trace` console command read it):
//
//   - every update carries FrameStats: the frame's number and send time,
//     how late it started after its tick was due and how much of that was
//     waiting for the server lock, its own work so far, and the previous
//     frame's total (with its phases when it was slow);
//   - frames that run long are logged with every phase (frame.go);
//   - anything else holding the server lock (a join, a disconnect's save,
//     the map watcher) is timed, and logged when it held it long enough to
//     delay a frame.

import (
	"time"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	log "github.com/sirupsen/logrus"
)

// slowLockHold is how long another holder of the server lock may keep it
// before it is logged (a frame is due every 66ms; this delays it visibly).
const slowLockHold = 20 * time.Millisecond

// slowPhasesFrame: a frame at least this long sends its phases with the
// next update (FrameStats.prevPhases).
const slowPhasesFrame = 10 * time.Millisecond

// frameClock is the frame loop's timing, kept between frames.
type frameClock struct {
	n             uint64
	start         time.Time // this frame's
	interval      time.Duration
	late          time.Duration
	lockWait      time.Duration
	prevTook      time.Duration
	prevPhases    []framePhase // only when the previous frame was slow
	holder        string       // longest other holder of the lock since the last frame
	holderHeld    time.Duration
	lastFrameFrom time.Time
}

// lockFor takes the server lock for `who` (not the frame loop) and returns
// the unlock: the hold is timed, so a frame it delayed can be put down to
// it, and a long one is logged.
func (s *serverInterface) lockFor(who string) func() {
	s.mu.Lock()
	start := time.Now()
	return func() {
		held := time.Since(start)
		if held > s.clock.holderHeld {
			s.clock.holder, s.clock.holderHeld = who, held
		}
		s.mu.Unlock()
		if held >= slowLockHold {
			log.WithFields(log.Fields{"who": who, "held": held.Round(100 * time.Microsecond)}).
				Warn("Server lock held long: frames wait for it")
		}
	}
}

// beginFrame records a frame's start: when its tick was due (zero when
// not run by the ticker, e.g. in tests) and how long it waited for the
// lock.
func (s *serverInterface) beginFrame(due time.Time, lockWait time.Duration) {
	now := time.Now()
	c := &s.clock
	c.n++
	if !c.lastFrameFrom.IsZero() {
		c.interval = now.Sub(c.lastFrameFrom)
	}
	c.lastFrameFrom = now
	c.start = now
	c.lockWait = lockWait
	c.late = 0
	if !due.IsZero() {
		c.late = now.Sub(due)
	}
}

// endFrame keeps the frame's total (and phases if slow) for the next
// frame's stats, and clears the lock-holder record they reported.
func (s *serverInterface) endFrame(phases []framePhase) {
	c := &s.clock
	c.prevTook = time.Since(c.start)
	c.prevPhases = nil
	if c.prevTook >= slowPhasesFrame {
		c.prevPhases = phases
	}
	c.holder, c.holderHeld = "", 0
}

func us(d time.Duration) uint32 {
	if d <= 0 {
		return 0
	}
	return uint32(min(d.Microseconds(), int64(^uint32(0))))
}

// frameStatsFor is the stats sent with p's update this frame.
func (s *serverInterface) frameStatsFor(p *RemotePlayer) *pb.FrameStats {
	c := &s.clock
	st := &pb.FrameStats{
		Frame:      c.n,
		SentAtMs:   time.Now().UnixMilli(),
		IntervalUs: us(c.interval),
		LateUs:     us(c.late),
		LockWaitUs: us(c.lockWait),
		BuildUs:    us(time.Since(c.start)),
		PrevTookUs: us(c.prevTook),
		Queued:     uint32(len(p.out)),
	}
	for _, ph := range c.prevPhases {
		if ph.took >= 100*time.Microsecond {
			st.PrevPhases = append(st.PrevPhases, &pb.FramePhase{Name: ph.name, Us: us(ph.took)})
		}
	}
	if c.holderHeld >= time.Millisecond {
		st.LockHolder, st.LockHeldUs = c.holder, us(c.holderHeld)
	}
	return st
}

// phaseTimer splits a frame into named phases.
type phaseTimer struct {
	last   time.Time
	phases []framePhase
}

func newPhaseTimer(start time.Time) *phaseTimer {
	return &phaseTimer{last: start, phases: make([]framePhase, 0, 24)}
}

// mark ends the phase called name (since the previous mark).
func (t *phaseTimer) mark(name string) {
	now := time.Now()
	t.phases = append(t.phases, framePhase{name, now.Sub(t.last)})
	t.last = now
}

// add records a phase timed elsewhere (summed over players).
func (t *phaseTimer) add(name string, took time.Duration) {
	t.phases = append(t.phases, framePhase{name, took})
}
