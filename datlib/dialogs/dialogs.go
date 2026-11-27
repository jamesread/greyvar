// Package dialogs loads NPC conversations: server/dat/dialogs/<name>.yml.
//
//	speaker: Bill
//	start: hello
//	nodes:
//	  hello:
//	    text: "Morning!"
//	    options:
//	      - {label: "Got any seeds?", goto: seeds}
//	      - {label: "Bye"}            # no goto: ends the conversation
//	      - {label: "What do you sell?", goto: "@shop:seeds"}  # another dialog (a shop) takes over
//	      - {label: "Send me in!", goto: "@rift"}  # into the player's next puzzle rift ("@rift:3": level 3)
//	  seeds:
//	    text: "Here you go."
//	    give: "hay_seeds:5"            # item[:count], ... granted on arrival
//	    options:
//	      - {label: "Thanks!"}
//	      - {label: "Blue, please", wear: {shirt: blue}, goto: done}
//
// An option's wear changes the player's look when picked: keys are colour
// slots (shirt: blue) or layers (hair: long), values as in rig.yml.
//
// A node's deposit moves every one of that item the player carries into
// their account (kept by the server across sessions), e.g. a banker:
//
//	deposit:
//	  text: "Let me count those."
//	  deposit: rift_coin
//
// Node text may show an account balance with {balance:<item>}.
//
// A node's take makes give a trade: on arrival the player hands over the
// take items and gets give, or, short of them, is told what is missing and
// gets nothing:
//
//	paid:
//	  text: "A fine sample."
//	  take: "hay:5"
//	  give: "rift_coin:4"
//
// A node's study hands every one of that item the player carries to the
// NPC, paying `pay` for each, and adds them to the player's research tally
// for it (kept across sessions; text shows it with {studied:<item>}). An
// option's research gates it behind that tally: it is shown locked until
// the player has studied that many.
//
//	study:
//	  text: "Let me look at those."
//	  study: shard
//	  pay: "rift_coin:2"
//	  options:
//	    - {label: "Tell me about the rifts", research: 5, goto: lore1}
package dialogs

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	datlib "github.com/jamesread/greyvar/datlib/common"
	"gopkg.in/yaml.v3"
)

type Dialog struct {
	Speaker string           `yaml:"speaker"`
	Start   string           `yaml:"start"`
	Nodes   map[string]*Node `yaml:"nodes"`
}

type Node struct {
	Text    string `yaml:"text"`
	Give    string `yaml:"give,omitempty"`
	Deposit string `yaml:"deposit,omitempty"` // item id: all carried go into the account
	Take    string `yaml:"take,omitempty"`    // item[:count], ...: give only if these are handed over
	Study   string `yaml:"study,omitempty"`   // item id: all carried are studied
	Pay     string `yaml:"pay,omitempty"`     // item[:count], ... paid per item studied
	// Request marks a notice-board request done when its take succeeds
	// (set by the server's generated board, never in YAML).
	Request string   `yaml:"-"`
	Options []Option `yaml:"options"`
	// Layout "grid": options with an Item show as a grid of item icons
	// (crafting); generated dialogs only.
	Layout string `yaml:"-"`
	// ShowCoins: a shop; the player's rift coins are shown while it is
	// open (generated dialogs only).
	ShowCoins bool `yaml:"-"`
}

type Option struct {
	Label string            `yaml:"label"`
	Goto  string            `yaml:"goto,omitempty"`
	Wear  map[string]string `yaml:"wear,omitempty"`
	// Research: the study tally (of the dialog's studied item) needed to pick it.
	Research int `yaml:"research,omitempty"`
	// Action is run by the server when the option is picked (generated
	// dialogs only, e.g. the rift portal's "resume"; never in YAML).
	Action string `yaml:"-"`
	// Item and Status: a grid cell (Layout "grid"): the item it makes and
	// "ok" (has what it needs) or "short".
	Item   string `yaml:"-"`
	Status string `yaml:"-"`
}

// Studied is the item a dialog's study nodes take, "" if none.
func (d *Dialog) Studied() string {
	for _, n := range d.Nodes {
		if n.Study != "" {
			return n.Study
		}
	}
	return ""
}

// Read loads dat/dialogs/<name>.yml and validates it.
func Read(name string) (*Dialog, error) {
	return ReadFile(filepath.Join(datlib.DatDir(), "dialogs", name+".yml"))
}

func ReadFile(path string) (*Dialog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d Dialog
	if err := yaml.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if errs := d.Validate(); len(errs) > 0 {
		return nil, fmt.Errorf("%s: %v", path, errs)
	}
	return &d, nil
}

// Validate checks the start node, every goto, and that nodes have options.
func (d *Dialog) Validate() []string {
	var errs []string
	if d.Nodes[d.Start] == nil {
		errs = append(errs, fmt.Sprintf("start node %q does not exist", d.Start))
	}
	names := make([]string, 0, len(d.Nodes))
	for n := range d.Nodes {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		node := d.Nodes[n]
		if node == nil || len(node.Options) == 0 {
			errs = append(errs, fmt.Sprintf("node %q needs at least one option", n))
			continue
		}
		if node.Pay != "" && node.Study == "" {
			errs = append(errs, fmt.Sprintf("node %q: pay without study", n))
		}
		for _, o := range node.Options {
			if o.Research > 0 && d.Studied() == "" {
				errs = append(errs, fmt.Sprintf("node %q: option %q needs research but nothing is studied", n, o.Label))
			}
			if o.Label == "" {
				errs = append(errs, fmt.Sprintf("node %q: option without a label", n))
			}
			for k, v := range o.Wear {
				if k == "" || v == "" {
					errs = append(errs, fmt.Sprintf("node %q: option %q has an empty wear entry", n, o.Label))
				}
			}
			// "@shop:seeds": another dialog (a shop) taking the conversation over
			if o.Goto != "" && !strings.HasPrefix(o.Goto, "@") && d.Nodes[o.Goto] == nil {
				errs = append(errs, fmt.Sprintf("node %q: option %q goes to unknown node %q", n, o.Label, o.Goto))
			}
		}
	}
	return errs
}

var reBalance = regexp.MustCompile(`\{balance:([a-z0-9_]+)\}`)
var reStudied = regexp.MustCompile(`\{studied:([a-z0-9_]+)\}`)

// FillStudied replaces each {studied:item} in text with studied(item).
func FillStudied(text string, studied func(item string) int) string {
	return reStudied.ReplaceAllStringFunc(text, func(m string) string {
		return strconv.Itoa(studied(reStudied.FindStringSubmatch(m)[1]))
	})
}

// BalanceItems lists the items whose balance a text shows ({balance:item}).
func BalanceItems(text string) []string {
	var out []string
	for _, m := range reBalance.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1])
	}
	return out
}

// FillBalances replaces each {balance:item} in text with balance(item).
func FillBalances(text string, balance func(item string) int64) string {
	return reBalance.ReplaceAllStringFunc(text, func(m string) string {
		return strconv.FormatInt(balance(reBalance.FindStringSubmatch(m)[1]), 10)
	})
}

// Items are the item ids a dialog deposits or shows a balance of.
func (d *Dialog) Items() []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range d.Nodes {
		items := BalanceItems(n.Text)
		if n.Deposit != "" {
			items = append(items, n.Deposit)
		}
		for _, it := range items {
			if !seen[it] {
				seen[it] = true
				out = append(out, it)
			}
		}
	}
	sort.Strings(out)
	return out
}
