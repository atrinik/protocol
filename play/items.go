// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play

import (
	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
)

const (
	// MaximumItems and MaximumGone limit the lists of one message. An
	// inventory comes in as many messages as it needs.
	MaximumItems = 256
	MaximumFacts = 64
	// MaximumItemRequests is how many requests about items, fighting,
	// talk and trade together may wait for an answer. The server counts them, not this package.
	MaximumItemRequests = 16
	// MaximumGroupWeights leaves room for groups of later versions.
	MaximumGroupWeights = 32
	// MaximumLongTextBytes limits a description and one part of a text that is read.
	MaximumLongTextBytes = 4 << 10
)

// checkItemRequest checks what the browser asks to do with items.
func checkItemRequest(message *playv1alpha1.ClientMessage) error {
	switch kind := message.GetMessage().(type) {
	case *playv1alpha1.ClientMessage_Take:
		// Without one of the two both are 0.
		return first(checkNumber("request", kind.Take.GetRequest()), checkNumber("thing or item", kind.Take.GetThing()|kind.Take.GetItem()))
	case *playv1alpha1.ClientMessage_TakeAll:
		return first(checkNumber("request", kind.TakeAll.GetRequest()), checkNumber("thing", kind.TakeAll.GetThing()))
	case *playv1alpha1.ClientMessage_Drop:
		return first(checkNumber("request", kind.Drop.GetRequest()), checkNumber("item", kind.Drop.GetItem()))
	case *playv1alpha1.ClientMessage_DropMoney:
		if kind.DropMoney.GetCopper() == 0 {
			return invalid("copper must not be 0")
		}
		return checkNumber("request", kind.DropMoney.GetRequest())
	case *playv1alpha1.ClientMessage_Put:
		return first(checkNumber("request", kind.Put.GetRequest()), checkNumber("item", kind.Put.GetItem()), checkNumber("thing", kind.Put.GetThing()))
	case *playv1alpha1.ClientMessage_Wear:
		return first(checkNumber("request", kind.Wear.GetRequest()), checkNumber("item", kind.Wear.GetItem()))
	case *playv1alpha1.ClientMessage_TakeOff:
		return first(checkNumber("request", kind.TakeOff.GetRequest()), checkNumber("item", kind.TakeOff.GetItem()))
	case *playv1alpha1.ClientMessage_UseBag:
		if kind.UseBag.GetGroup() == 0 {
			return invalid("group must not be 0")
		}
		return first(checkNumber("request", kind.UseBag.GetRequest()), checkNumber("item", kind.UseBag.GetItem()))
	case *playv1alpha1.ClientMessage_UseItem:
		return checkUseItem(kind.UseItem)
	case *playv1alpha1.ClientMessage_Examine:
		return first(checkNumber("request", kind.Examine.GetRequest()), checkNumber("item", kind.Examine.GetItem()))
	case *playv1alpha1.ClientMessage_Open:
		return first(checkNumber("request", kind.Open.GetRequest()), checkNumber("thing", kind.Open.GetThing()))
	case *playv1alpha1.ClientMessage_Close:
		return first(checkNumber("request", kind.Close.GetRequest()), checkNumber("thing", kind.Close.GetThing()))
	case *playv1alpha1.ClientMessage_Dye:
		return checkDye(kind.Dye)
	}
	return nil
}

func checkUseItem(use *playv1alpha1.UseItem) error {
	if err := first(checkNumber("request", use.GetRequest()), checkNumber("item", use.GetItem())); err != nil {
		return err
	}
	switch on := use.GetOn().(type) {
	case *playv1alpha1.UseItem_OnItem:
		return checkNumber("on_item", on.OnItem)
	case *playv1alpha1.UseItem_OnThing:
		return checkNumber("on_thing", on.OnThing)
	case *playv1alpha1.UseItem_OnTile:
		return first(checkNumber("arrival", on.OnTile.GetArrival()), checkTile("tile x", on.OnTile.GetX()), checkTile("tile y", on.OnTile.GetY()))
	}
	return nil
}

func checkInventory(inventory *playv1alpha1.Inventory) error {
	if err := first(
		checkItems(inventory.GetItems(), inventory.GetGone()),
		checkRange("groups", len(inventory.GetGroups()), 0, MaximumGroupWeights),
	); err != nil {
		return err
	}
	for _, group := range inventory.GetGroups() {
		if group.GetGroup() == 0 {
			return invalid("group must not be 0")
		}
	}
	return nil
}

func checkItems(items []*playv1alpha1.Item, gone []uint32) error {
	if err := first(checkRange("items", len(items), 0, MaximumItems), checkRange("gone", len(gone), 0, MaximumGone)); err != nil {
		return err
	}
	for _, item := range items {
		if err := checkItem(item); err != nil {
			return err
		}
	}
	for _, id := range gone {
		if err := checkNumber("gone", id); err != nil {
			return err
		}
	}
	return nil
}

func checkItem(item *playv1alpha1.Item) error {
	if err := first(
		checkNumber("id", item.GetId()),
		checkNumber("count", item.GetCount()),
		checkText("name", item.GetName()),
		checkText("plural", item.GetPlural()),
		checkText("given_name", item.GetGivenName()),
		checkText("image", item.GetImage()),
		checkText("animation", item.GetAnimation()),
		checkRange("quality_percent", int(item.GetQualityPercent()), 0, 100),
		checkRange("condition_percent", int(item.GetConditionPercent()), 0, 100),
		checkDyes(item.GetDyes(), item.GetDyeColours()),
		checkDyePot(item.GetDye()),
	); err != nil {
		return err
	}
	// So a server cannot tell this by mistake.
	if !item.GetIdentified() && (item.GetQualityPercent() != 0 || item.GetConditionPercent() != 0 || item.GetIsMagical()) {
		return invalid("an item that is not identified says too much")
	}
	if bag := item.GetBag(); bag != nil {
		return checkRange("weight_percent", int(bag.GetWeightPercent()), 1, 100)
	}
	return nil
}

func checkItemDetails(details *playv1alpha1.ItemDetails) error {
	return first(
		checkNumber("request", details.GetRequest()),
		checkNumber("item", details.GetItem()),
		checkRange("description bytes", len(details.GetDescription()), 0, MaximumLongTextBytes),
		checkFacts(details.GetFacts()),
		checkItemLook(details.GetLook()),
	)
}

func checkFacts(facts []*playv1alpha1.Fact) error {
	if err := checkRange("facts", len(facts), 0, MaximumFacts); err != nil {
		return err
	}
	for _, fact := range facts {
		if fact.GetValue() == nil {
			return invalid("a fact has no value")
		}
		if err := first(
			checkRange("fact name bytes", len(fact.GetName()), 1, MaximumTextBytes),
			checkText("fact text", fact.GetText()),
		); err != nil {
			return err
		}
	}
	return nil
}
