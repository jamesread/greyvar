package greyvarserver

import "fmt"

// itemAmount is n of an item in dialog, menu and HUD text: a token the
// client shows as "6x" and the item's icon (webclient ui/richText.js), and
// reads as "6 planks". itemRef is the item alone (its icon).
func itemAmount[T ~int | ~int32 | ~int64 | ~uint32](item string, n T) string {
	return fmt.Sprintf("{item:%s:%d}", item, n)
}

func itemRef(item string) string {
	return "{item:" + item + "}"
}

// itemNeed is a requirement: need of an item, shown green (with a tick) if
// have covers it and red (with a cross) if not ({item:id:n:ok|short}).
func itemNeed[T ~int | ~int32 | ~int64 | ~uint32, U ~int | ~int32 | ~int64 | ~uint32](item string, need T, have U) string {
	status := "short"
	if int64(have) >= int64(need) {
		status = "ok"
	}
	return fmt.Sprintf("{item:%s:%d:%s}", item, need, status)
}
