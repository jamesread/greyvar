package greyvarserver

import (
	"testing"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	lua "github.com/yuin/gopher-lua"
)

func TestLuaDialogs(t *testing.T) {
	s := modeServer(t, map[string]string{"main.lua": `
		-- The notice board asks a question of its own instead of its list.
		greyvar.on("interact", function(ev)
			if ev.entity.type ~= "noticeBoard" then return end
			greyvar.dialog(ev.player, {speaker = "Notice board", text = "Pin a note?", options = {
				{label = "Yes", on_pick = function(e)
					picked = e.choice
					greyvar.dialog(e.player, {text = "Pinned."})
				end},
				{label = "No"},
			}})
			return true
		end)
		greyvar.on("dialog_choice", function(ev) seen = (seen or "") .. ev.choice .. ";" end)
	`})
	board := entityOn(t, s, "1.1.tmj", "noticeBoard")
	rp := playerOn(s, "1.1.tmj", board.X, board.Y+16)
	rp.Username = "p-dlg1"
	rp.currentFrame = &pb.ServerUpdate{}
	processInteractRequest(s, rp, &pb.InteractRequest{EntityId: board.ServerId})
	d := rp.currentFrame.Dialog
	if d == nil || d.Text != "Pin a note?" || len(d.Options) != 2 || d.Speaker != "Notice board" {
		t.Fatalf("the script's dialog should replace the board's: %+v", d)
	}
	// A stale node is ignored; the right one runs on_pick, which opens page 2.
	processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{Node: "lua:999", Option: 0})
	if luaGlobal(s, "picked") != lua.LNil {
		t.Fatal("a stale pick must not run")
	}
	rp.currentFrame = &pb.ServerUpdate{}
	processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{Node: d.Node, Option: 0})
	if luaGlobal(s, "picked") != lua.LString("Yes") {
		t.Fatalf("on_pick: %v", luaGlobal(s, "picked"))
	}
	d2 := rp.currentFrame.Dialog
	if d2 == nil || d2.Text != "Pinned." || len(d2.Options) != 1 || d2.Options[0].Label != "OK" {
		t.Fatalf("page 2 with a default OK: %+v", d2)
	}
	processDialogChoiceRequest(s, rp, &pb.DialogChoiceRequest{Node: d2.Node, Option: 0})
	if rp.dialog != nil || luaGlobal(s, "seen") != lua.LString("Yes;OK;") {
		t.Fatalf("closed after OK; dialog_choice raised: %v", luaGlobal(s, "seen"))
	}
}
