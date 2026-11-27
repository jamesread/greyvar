package greyvarserver

import (
	"path/filepath"
	"testing"

	"github.com/jamesread/greyvar/datlib/gridfiles"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

func useMsgServer(t *testing.T) *serverInterface {
	t.Helper()
	dat, _ := filepath.Abs(filepath.Join("..", "..", "dat"))
	res, _ := filepath.Abs(filepath.Join("..", "..", "..", "res"))
	t.Setenv("GREYVAR_DAT_DIR", dat)
	t.Setenv("GREYVAR_RES_DIR", res)
	t.Setenv("GREYVAR_STATE_DIR", t.TempDir())
	t.Setenv("GREYVAR_WORLD", "isleOfStarting_dev_tiled")
	return newTestServer(t)
}

// standFacingUp puts rp just below a rect, facing it.
func standFacingUp(rp *RemotePlayer, r gridfiles.CollisionRect) {
	rp.Entity.X = int32(r.X+r.W/2) - 8
	rp.Entity.Y = int32(r.Y+r.H) - 4
	rp.faceX, rp.faceY = 0, -1
}

// The smithy's fireplace (a prop) says something when used: the use hint
// offers to look, and using it shows its message.
func TestFireplaceSaysSomethingWhenUsed(t *testing.T) {
	s := useMsgServer(t)
	const smithy = "2.2.smithy.tmj"
	rp := playerOn(s, smithy, 0, 0)
	g := s.gridById(rp.CurrentWorldId, smithy)
	var fire *gridfiles.Prop
	for i := range g.Props {
		if g.Props[i].Name == "fireplace" {
			fire = &g.Props[i]
		}
	}
	if fire == nil || fire.UseMsg == "" {
		t.Fatalf("the smithy's fireplace should have a use_msg: %+v", fire)
	}
	r := gridfiles.CollisionRect{X: float64(fire.X), Y: float64(fire.Y), W: float64(fire.W), H: float64(fire.H)}
	if len(fire.Footprint) > 0 {
		r = fire.Footprint[0]
	}
	standFacingUp(rp, r)
	if h := s.useHint(rp); h.Label != "Look" {
		t.Fatalf("facing the fireplace, the hint: %+v", h)
	}
	processInteractRequest(s, rp, &pb.InteractRequest{})
	if rp.PendingHudMessage == nil || *rp.PendingHudMessage != fire.UseMsg {
		t.Fatalf("using it should show %q, got %v", fire.UseMsg, rp.PendingHudMessage)
	}

	// Facing away, nothing.
	rp.PendingHudMessage = nil
	rp.faceY = 1
	if h := s.useHint(rp); h.Label == "Look" {
		t.Fatal("facing away from it, there is nothing to look at")
	}
}

// use_msg works on entities too (any entity whose use does nothing else).
func TestEntityUseMsg(t *testing.T) {
	s := useMsgServer(t)
	rp := playerOn(s, "1.1.tmj", 128, 128)
	ent := &Entity{ServerId: s.nextEntityId(), Definition: "signpost", WorldId: rp.CurrentWorldId, GridId: rp.CurrentGridId,
		X: 128, Y: 112, Properties: map[string]string{"use_msg": "Nothing left to read."}}
	s.entityInstances[ent.ServerId] = ent
	if h := s.useHint(rp); h.Label != "Look" || h.EntityId != ent.ServerId {
		t.Fatalf("the hint: %+v", h)
	}
	processInteractRequest(s, rp, &pb.InteractRequest{EntityId: ent.ServerId})
	if rp.PendingHudMessage == nil || *rp.PendingHudMessage != "Nothing left to read." || rp.PendingHudEntityId != ent.ServerId {
		t.Fatalf("the message, by the entity: %v %d", rp.PendingHudMessage, rp.PendingHudEntityId)
	}
}
