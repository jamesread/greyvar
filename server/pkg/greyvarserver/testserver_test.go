package greyvarserver

import "testing"

// newTestServer is newServer for tests. Loading the rigs sets the package's
// playerHitbox (the adult rig's), which would otherwise leak into tests that
// run later and expect the default (go test -count=2: greyvar-lyc), so it is
// put back when the test ends.
func newTestServer(tb testing.TB) *serverInterface {
	tb.Helper()
	saved := playerHitbox
	tb.Cleanup(func() { playerHitbox = saved })
	s := newServer()
	// Tests are written for map-pan (the default is continuous-pan, camera.go);
	// continuous-pan tests switch to it.
	s.cameraMode = cameraMapPan
	// Rifts open at once, as the tests expect (rift_async.go).
	s.riftGenSync = true
	return s
}
