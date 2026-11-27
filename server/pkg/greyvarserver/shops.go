package greyvarserver

// Shops: NPCs whose dialog is "@shop:<name>" sell items for rift coins
// (server/dat/shops.yml). The dialog lists what the shop sells with prices
// and what the player can pay; buying takes carried coins first, then coins
// banked with Herman (accounts.go).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	common "github.com/jamesread/greyvar/datlib/common"
	"github.com/jamesread/greyvar/datlib/dialogs"
	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

const shopDialogPrefix = "@shop:"

type shopDef struct {
	Speaker  string         `yaml:"speaker"`
	Greeting string         `yaml:"greeting"`
	Items    map[string]int `yaml:"items"`
}

func (s *serverInterface) shopDefs() map[string]*shopDef {
	if s.shops == nil {
		var file struct {
			Shops map[string]*shopDef `yaml:"shops"`
		}
		data, err := os.ReadFile(filepath.Join(common.DatDir(), "shops.yml"))
		if err == nil {
			err = yaml.Unmarshal(data, &file)
		}
		if err != nil {
			log.Warnf("Cannot read shops.yml: %v", err)
		}
		s.shops = file.Shops
		if s.shops == nil {
			s.shops = map[string]*shopDef{}
		}
	}
	return s.shops
}

// coinsAvailable is what rp can spend: carried, and banked.
func (s *serverInterface) coinsAvailable(rp *RemotePlayer) (carried, banked int64) {
	return int64(rp.inventoryCount("rift_coin")), s.accountBalance(rp.Username, "rift_coin")
}

// spendCoins takes price from carried coins, then the bank; false if short.
func (s *serverInterface) spendCoins(rp *RemotePlayer, price int64) bool {
	carried, banked := s.coinsAvailable(rp)
	if carried+banked < price {
		return false
	}
	fromHand := min(carried, price)
	if fromHand > 0 {
		rp.removeInventoryItem("rift_coin", int32(fromHand))
		rp.PendingInventoryUpdate = true
	}
	if rest := price - fromHand; rest > 0 {
		s.accountBook()[rp.Username]["rift_coin"] -= rest
		s.saveAccounts()
	}
	return true
}

// shopDialog builds a shop's conversation for rp.
func (s *serverInterface) shopDialog(rp *RemotePlayer, name string) *dialogs.Dialog {
	shop := s.shopDefs()[name]
	d := &dialogs.Dialog{Speaker: name, Start: "shop", Nodes: map[string]*dialogs.Node{}}
	if shop == nil {
		d.Nodes["shop"] = &dialogs.Node{Text: "Closed.", Options: []dialogs.Option{{Label: "Leave"}}}
		return d
	}
	d.Speaker = shop.Speaker
	carried, banked := s.coinsAvailable(rp)
	text := fmt.Sprintf("%s\nYou have %d rift coins (%d carried, %d banked).", shop.Greeting, carried+banked, carried, banked)
	if rp.shopNote != "" {
		text = rp.shopNote + "\n" + fmt.Sprintf("You have %d rift coins (%d carried, %d banked).", carried+banked, carried, banked)
		rp.shopNote = ""
	}
	node := &dialogs.Node{Text: text, ShowCoins: true}
	items := make([]string, 0, len(shop.Items))
	for it := range shop.Items {
		items = append(items, it)
	}
	sort.Slice(items, func(i, j int) bool {
		if shop.Items[items[i]] != shop.Items[items[j]] {
			return shop.Items[items[i]] < shop.Items[items[j]]
		}
		return items[i] < items[j]
	})
	for _, it := range items {
		node.Options = append(node.Options, dialogs.Option{
			Label:  fmt.Sprintf("%s: %s", itemTitle(s, it), itemNeed("rift_coin", shop.Items[it], carried+banked)),
			Action: "shop:buy:" + name + ":" + it,
			Goto:   "shop",
		})
	}
	node.Options = append(node.Options, dialogs.Option{Label: "Leave"})
	d.Nodes["shop"] = node
	return d
}

// shopAction runs a purchase ("shop:buy:<shop>:<item>").
func (s *serverInterface) shopAction(rp *RemotePlayer, action string) {
	parts := strings.Split(action, ":")
	if len(parts) != 4 || parts[1] != "buy" {
		return
	}
	shop := s.shopDefs()[parts[2]]
	if shop == nil {
		return
	}
	item := parts[3]
	price, ok := shop.Items[item]
	if !ok {
		return
	}
	if !s.spendCoins(rp, int64(price)) {
		rp.shopNote = fmt.Sprintf("(Not enough rift coins for %s: it's %s.)", itemTitle(s, item), itemAmount("rift_coin", price))
		return
	}
	rp.addInventoryItem(item, 1)
	rp.PendingInventoryUpdate = true
	rp.shopNote = fmt.Sprintf("(Bought %s for %s.)", itemTitle(s, item), itemAmount("rift_coin", price))
}
