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
