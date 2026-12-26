// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play

import (
	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
)

// MaximumLookParts is how many parts one item can have. A Figure has those of
// all that is worn.
const MaximumLookParts = 4

func checkDye(dye *playv1alpha1.Dye) error {
	return first(
		checkNumber("request", dye.GetRequest()),
		checkNumber("pot", dye.GetPot()),
		checkNumber("item", dye.GetItem()),
		checkNumber("number", dye.GetNumber()),
		checkNumber("count", dye.GetCount()),
	)
}

func checkDyed(dyed *playv1alpha1.Dyed) error {
	return first(checkNumber("request", dyed.GetRequest()), checkNumber("item", dyed.GetItem()))
}

// checkDyes checks the names of the dyes of an item, and their colours.
func checkDyes(dyes []string, colours []uint32) error {
	if err := first(
		checkRange("dyes", len(dyes), 0, MaximumDyes),
		checkRange("dye_colours", len(colours), 0, len(dyes)),
		checkColours(colours),
	); err != nil {
		return err
	}
	for index, name := range dyes {
		if name != "" && !IsFigureName(name) {
			return invalid("a dye must not have this name")
		}
		if name == "" && index < len(colours) && colours[index] != 0 {
			return invalid("a dye has a colour and no name")
		}
	}
	return nil
}

// checkDyePot accepts nil, which means that the item is no pot of dye.
func checkDyePot(pot *playv1alpha1.DyePot) error {
	if pot == nil {
		return nil
	}
	if !IsFigureName(pot.GetName()) {
		return invalid("a dye must not have this name")
	}
	if pot.GetColour() == 0 {
		return invalid("a pot of dye has no colour")
	}
	return checkColours([]uint32{pot.GetColour()})
}

// checkItemLook accepts nil, which means that there is no picture of the item when it is worn.
func checkItemLook(look *playv1alpha1.ItemLook) error {
	if look == nil {
		return nil
	}
	if err := first(
		checkRange("parts of a look", len(look.GetParts()), 1, MaximumLookParts),
		checkRange("takes", len(look.GetTakes()), 0, MaximumDyes),
	); err != nil {
		return err
	}
	for _, part := range look.GetParts() {
		if part.GetSlot() == 0 {
			return invalid("a part has no slot")
		}
		if !IsFigureName(part.GetName()) {
			return invalid("a part must not have this name")
		}
		if err := first(
			checkRange("colours of a part", len(part.GetColours()), 0, MaximumPartColours),
			checkColours(part.GetColours()),
			checkRange("numbers of a part", len(part.GetNumbers()), 0, MaximumPartColours),
		); err != nil {
			return err
		}
		for _, number := range part.GetNumbers() {
			if number == 0 || int64(number) > int64(len(look.GetTakes())) {
				return invalid("an area has a number that the look does not have")
			}
		}
	}
	return nil
}
