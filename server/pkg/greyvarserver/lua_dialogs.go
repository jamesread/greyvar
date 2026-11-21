package greyvarserver

// Dialogs from Lua:
//
//	greyvar.dialog(player, {speaker = "...", text = "...", options = {
//	    {label = "Yes", on_pick = function(ev) ... end},
//	    {label = "No"},
//	}})
//
// It is shown through the normal dialog menu (keyboard and touch). Picking
// an option closes it and runs its on_pick with ev (player, choice); the
// callback may open the next page with greyvar.dialog. A script gives an
// NPC its own conversation by handling interact for it (return true).

import (
	"fmt"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	lua "github.com/yuin/gopher-lua"
)

const luaDialogName = "@lua"

type luaDialog struct {
	node    string
	speaker string
	labels  []string
	picks   []*lua.LFunction
}

func (s *serverInterface) installDialogAPI(L *lua.LState, api *lua.LTable) {
	L.SetFuncs(api, map[string]lua.LGFunction{
		"dialog": func(L *lua.LState) int {
			pt := L.CheckTable(1)
			rp := s.playerByID(lua.LVAsString(pt.RawGetString("id")))
			spec := L.CheckTable(2)
			if rp == nil {
				L.Push(lua.LFalse)
				return 1
			}
			s.mode.nextDialog++
			d := &luaDialog{node: fmt.Sprintf("lua:%d", s.mode.nextDialog), speaker: lua.LVAsString(spec.RawGetString("speaker"))}
			msg := &pb.Dialog{Node: d.node, Speaker: d.speaker, Text: lua.LVAsString(spec.RawGetString("text"))}
			if opts, ok := spec.RawGetString("options").(*lua.LTable); ok {
				for i := 1; i <= opts.Len(); i++ {
					o, ok := opts.RawGetInt(i).(*lua.LTable)
					if !ok {
						continue
					}
					label := lua.LVAsString(o.RawGetString("label"))
					fn, _ := o.RawGetString("on_pick").(*lua.LFunction)
					d.labels = append(d.labels, label)
					d.picks = append(d.picks, fn)
					msg.Options = append(msg.Options, &pb.DialogOption{Label: label, Ends: true})
				}
			}
			if len(msg.Options) == 0 {
				d.labels, d.picks = []string{"OK"}, []*lua.LFunction{nil}
				msg.Options = []*pb.DialogOption{{Label: "OK", Ends: true}}
			}
			rp.dialog = &activeDialog{name: luaDialogName, node: d.node}
			rp.luaDialog = d
			if rp.currentFrame != nil {
				rp.currentFrame.Dialog = msg
			}
			L.Push(lua.LTrue)
			return 1
		},
	})
}

// luaDialogChoice answers a pick in a Lua dialog.
func (s *serverInterface) luaDialogChoice(rp *RemotePlayer, req *pb.DialogChoiceRequest) {
	d := rp.luaDialog
	if d == nil || req.GetNode() != d.node {
		return
	}
	i := int(req.GetOption())
	if i < 0 || i >= len(d.labels) {
		return
	}
	rp.dialog, rp.luaDialog = nil, nil
	ev := &Event{Name: "dialog_choice", Player: rp, Choice: d.labels[i], Speaker: d.speaker, Node: d.node,
		World: rp.CurrentWorldId, Grid: rp.CurrentGridId}
	if fn := d.picks[i]; fn != nil && s.mode != nil {
		s.callLua("dialog "+d.labels[i], fn, s.luaEvent(s.mode.L, ev))
	}
	s.publish(ev)
}
