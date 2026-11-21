package greyvarserver

// Requests: islanders' errands posted on the plaza notice board
// (server/dat/requests.yml). There is one daily request, the same for
// everyone, that changes at midnight UTC, and a few rotating ones drawn from
// a larger pool that change every rotation_hours. Each can be done once per
// day or rotation by each player: using the board (an entity whose dialog is
// "@requests") lists them, and handing one in trades its `want` items for
// its `reward`. What a player has done is kept in their profile (players.go).

import (
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"strings"
	"time"

	common "github.com/jamesread/greyvar/datlib/common"
	"github.com/jamesread/greyvar/datlib/dialogs"
	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

// requestBoardDialog is the dialog name of a notice board.
const requestBoardDialog = "@requests"

// nowFunc is the clock requests rotate by (tests replace it).
var nowFunc = time.Now

type requestDef struct {
	Id     string `yaml:"id"`
	From   string `yaml:"from"`
	Text   string `yaml:"text"`
	Want   string `yaml:"want"`
	Reward string `yaml:"reward"`
}

type requestBook struct {
	RotationHours int          `yaml:"rotation_hours"`
	Rotating      int          `yaml:"rotating"` // how many are posted at once
	Daily         []requestDef `yaml:"daily"`
	Pool          []requestDef `yaml:"pool"`
}

// requestState is what one player has done on the board.
type requestState struct {
	Day       string   `json:"day"`      // the day Done is for
	Rotation  int64    `json:"rotation"` // the rotation Done is for
	Done      []string `json:"done"`     // request ids done this day/rotation
	Completed int      `json:"completed"`
}

func requestsPath() string { return filepath.Join(common.DatDir(), "requests.yml") }

func (s *serverInterface) requestDefs() *requestBook {
	if s.requestBook == nil {
		s.requestBook = &requestBook{}
		data, err := os.ReadFile(requestsPath())
		if err == nil {
			err = yaml.Unmarshal(data, s.requestBook)
		}
		if err != nil && !os.IsNotExist(err) {
			log.Warnf("Cannot read %s: %v", requestsPath(), err)
		}
		if s.requestBook.RotationHours <= 0 {
			s.requestBook.RotationHours = 4
		}
	}
	return s.requestBook
}

func dayKey(t time.Time) string { return t.UTC().Format("2006-01-02") }

func (b *requestBook) rotation(t time.Time) int64 {
	return t.Unix() / int64(b.RotationHours*3600)
}

func pick(seed string, n int) int {
	h := fnv.New32a()
	h.Write([]byte(seed))
	return int(h.Sum32() % uint32(n))
}

// posted is what the board shows at t: today's daily request first, then
// this rotation's.
func (b *requestBook) posted(t time.Time) (daily *requestDef, rotating []requestDef) {
	if len(b.Daily) > 0 {
		daily = &b.Daily[pick("daily "+dayKey(t), len(b.Daily))]
	}
	pool := append([]requestDef(nil), b.Pool...)
	r := b.rotation(t)
	for i := 0; i < b.Rotating && len(pool) > 0; i++ {
		j := pick(fmt.Sprintf("rotation %d #%d", r, i), len(pool))
		rotating = append(rotating, pool[j])
		pool = append(pool[:j], pool[j+1:]...)
	}
	return daily, rotating
}

// requestState is rp's board state, forgetting what was done on an
// earlier day or rotation.
func (s *serverInterface) requestState(rp *RemotePlayer) *requestState {
	now := nowFunc()
	st := rp.requests
	if st == nil {
		st = &requestState{}
		rp.requests = st
	}
	day, rot := dayKey(now), s.requestDefs().rotation(now)
	if st.Day != day || st.Rotation != rot {
		var keep []string
		for _, id := range st.Done {
			// A daily request stays done for the day, a rotating one for the rotation.
			if s.isDaily(id) && st.Day == day || !s.isDaily(id) && st.Rotation == rot {
				keep = append(keep, id)
			}
		}
		st.Day, st.Rotation, st.Done = day, rot, keep
	}
	return st
}

func (s *serverInterface) isDaily(id string) bool {
	for _, d := range s.requestDefs().Daily {
		if d.Id == id {
			return true
		}
	}
	return false
}

func (s *serverInterface) requestDone(rp *RemotePlayer, id string) bool {
	for _, d := range s.requestState(rp).Done {
		if d == id {
			return true
		}
	}
	return false
}

func (s *serverInterface) markRequestDone(rp *RemotePlayer, id string) {
	st := s.requestState(rp)
	st.Done = append(st.Done, id)
	st.Completed++
	s.saveProfile(rp)
}

// lootText is "5 Hay, 2 Rift Coins".
func (s *serverInterface) lootText(raw string) string {
	var parts []string
	for _, l := range parseLoot(raw) {
		name := itemTitle(s, l.Item)
		if l.Count > 1 {
			name += "s"
		}
		parts = append(parts, fmt.Sprintf("%d %s", l.Count, name))
	}
	return strings.Join(parts, ", ")
}

func until(now, next time.Time) string {
	d := next.Sub(now).Round(time.Minute)
	if d >= time.Hour {
		return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
	}
	return fmt.Sprintf("%dm", int(d.Minutes()))
}

// requestBoard builds the notice board conversation for rp: the list, a
// page per request and a hand-in node per request.
func (s *serverInterface) requestBoard(rp *RemotePlayer) *dialogs.Dialog {
	b := s.requestDefs()
	now := nowFunc()
	daily, rotating := b.posted(now)
	st := s.requestState(rp)
	nextDay := now.UTC().Truncate(24 * time.Hour).Add(24 * time.Hour)
	nextRot := time.Unix((b.rotation(now)+1)*int64(b.RotationHours*3600), 0)

	d := &dialogs.Dialog{Speaker: "Notice Board", Start: "board", Nodes: map[string]*dialogs.Node{}}
	board := &dialogs.Node{Text: fmt.Sprintf(
		"Islanders' requests. Bring what they ask for and hand it in here.\nThe daily request changes in %s, the others in %s. You have done %d so far.",
		until(now, nextDay), until(now, nextRot), st.Completed)}
	d.Nodes["board"] = board

	add := func(r requestDef, kind string) {
		label := fmt.Sprintf("%s%s: %s for %s", kind, r.From, s.lootText(r.Want), s.lootText(r.Reward))
		if s.requestDone(rp, r.Id) {
			label += " (done)"
		}
		board.Options = append(board.Options, dialogs.Option{Label: label, Goto: "req:" + r.Id})
		var have []string
		for _, w := range parseLoot(r.Want) {
			have = append(have, fmt.Sprintf("%d %s", rp.inventoryCount(w.Item), itemTitle(s, w.Item)))
		}
		page := &dialogs.Node{Text: fmt.Sprintf("%s writes: \"%s\"\nWants %s (you have %s). Reward: %s.",
			r.From, r.Text, s.lootText(r.Want), strings.Join(have, ", "), s.lootText(r.Reward))}
		if !s.requestDone(rp, r.Id) {
			page.Options = append(page.Options, dialogs.Option{Label: "Hand it in", Goto: "hand:" + r.Id})
		}
		page.Options = append(page.Options, dialogs.Option{Label: "Back to the board", Goto: "board"}, dialogs.Option{Label: "Leave"})
		d.Nodes["req:"+r.Id] = page
		d.Nodes["hand:"+r.Id] = &dialogs.Node{
			Text:    "",
			Take:    r.Want,
			Give:    r.Reward,
			Request: r.Id,
			Options: []dialogs.Option{{Label: "Back to the board", Goto: "board"}, {Label: "Leave"}},
		}
	}
	if daily != nil {
		add(*daily, "[Daily] ")
	}
	for _, r := range rotating {
		add(r, "")
	}
	if len(board.Options) == 0 {
		board.Text = "The board is empty today."
	}
	board.Options = append(board.Options, dialogs.Option{Label: "Leave"})
	return d
}
