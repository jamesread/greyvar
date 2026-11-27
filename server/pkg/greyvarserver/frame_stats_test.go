package greyvarserver

import (
	"testing"
	"time"
)

// Every update carries its frame's timing: numbered frames, the previous
// frame's total, and who else held the server lock long since.
func TestFrameStatsOnEveryUpdate(t *testing.T) {
	s := tailorServer(t)
	rp := playerOnFor(s, "p-stats")
	rp.KnownEntdefs = map[string]bool{}

	s.frameAt(time.Now().Add(-5*time.Millisecond), 2*time.Millisecond)
	first := rp.currentFrame.FrameStats
	if first == nil || first.Frame == 0 || first.SentAtMs == 0 {
		t.Fatalf("the update should carry frame stats: %+v", first)
	}
	if first.LateUs < 5000 || first.LockWaitUs != 2000 {
		t.Fatalf("late %dus (want >= 5000), lock wait %dus (want 2000)", first.LateUs, first.LockWaitUs)
	}

	// Another holder keeps the lock for a while between frames.
	unlock := s.lockFor("player join")
	time.Sleep(3 * time.Millisecond)
	unlock()

	s.frame()
	second := rp.currentFrame.FrameStats
	if second.Frame != first.Frame+1 || second.PrevTookUs == 0 || second.IntervalUs == 0 {
		t.Fatalf("the next frame: %+v", second)
	}
	if second.LockHolder != "player join" || second.LockHeldUs < 3000 {
		t.Fatalf("who held the lock: %q %dus", second.LockHolder, second.LockHeldUs)
	}
	s.frame()
	if h := rp.currentFrame.FrameStats.LockHolder; h != "" {
		t.Fatalf("the lock holder is reported once: %q", h)
	}
}

// A slow frame sends its phases with the next update.
func TestSlowFramePhasesGoOut(t *testing.T) {
	s := tailorServer(t)
	s.beginFrame(time.Time{}, 0)
	s.clock.start = time.Now().Add(-16 * time.Millisecond) // it ran 16ms
	s.endFrame([]framePhase{{"requests", time.Millisecond}, {"update:grid", 15 * time.Millisecond}, {"send", 50 * time.Microsecond}})
	st := s.frameStatsFor(&RemotePlayer{})
	if len(st.PrevPhases) != 2 || st.PrevPhases[1].Name != "update:grid" || st.PrevPhases[1].Us != 15000 {
		t.Fatalf("phases of a slow frame (tiny ones left out): %+v", st.PrevPhases)
	}
}
