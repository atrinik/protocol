// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play

import (
	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
)

const (
	// MaximumFigureParts is what everybody has to accept. For now servers send at
	// most 20, because older pages refuse more. spec/play.md says so.
	MaximumFigureParts = 32
	// MaximumFigureNameBytes limits the name of a part and of a dye.
	MaximumFigureNameBytes = 40
	MaximumPartColours     = 4
	MaximumDyes            = 4
	MaximumConditions      = 16
	// ColourIsSet added to red, green and blue (0xRRGGBB) makes a colour of a
	// part. 0 alone means the colour of the picture.
	ColourIsSet = 0x01000000
)

// IsFigureName says whether a part or a dye may have this name.
func IsFigureName(name string) bool {
	if len(name) == 0 || len(name) > MaximumFigureNameBytes {
		return false
	}
	for _, letter := range []byte(name) {
		if (letter < 'a' || letter > 'z') && (letter < '0' || letter > '9') && letter != '_' {
			return false
		}
	}
	return true
}

func checkFigure(figure *playv1alpha1.Figure) error {
	if err := first(
		checkRange("parts of a figure", len(figure.GetParts()), 0, MaximumFigureParts),
		checkPeople(figure.GetPeople(), figure.GetChoices()),
	); err != nil {
		return err
	}
	for _, part := range figure.GetParts() {
		if part.GetSlot() == 0 {
			return invalid("a part has no slot")
		}
		if part.GetName() != "" && !IsFigureName(part.GetName()) {
			return invalid("a part must not have this name")
		}
		// So a server cannot tell by mistake that something without a picture is worn.
		if part.GetName() == "" && part.GetMagic() == 0 {
			return invalid("a part shows nothing")
		}
		if err := first(checkRange("colours of a part", len(part.GetColours()), 0, MaximumPartColours), checkColours(part.GetColours())); err != nil {
			return err
		}
	}
	return nil
}

func checkNewFigures(figures []*playv1alpha1.NewFigure) error {
	if err := checkRange("figures", len(figures), 0, MaximumThings); err != nil {
		return err
	}
	for _, one := range figures {
		if one.GetFigure() == nil {
			return invalid("figure is missing")
		}
		if err := first(checkNumber("id", one.GetId()), checkFigure(one.GetFigure())); err != nil {
			return err
		}
	}
	return nil
}

func checkConditions(conditions []playv1alpha1.Condition) error {
	return checkRange("conditions of a thing", len(conditions), 0, MaximumConditions)
}

func checkNewConditions(conditions []*playv1alpha1.NewConditions) error {
	if err := checkRange("conditions", len(conditions), 0, MaximumThings); err != nil {
		return err
	}
	for _, one := range conditions {
		if err := first(checkNumber("id", one.GetId()), checkConditions(one.GetConditions())); err != nil {
			return err
		}
	}
	return nil
}

// checkColours accepts 0, which means the colour of the picture.
func checkColours(colours []uint32) error {
	for _, colour := range colours {
		if colour != 0 && colour&0xff000000 != ColourIsSet {
			return invalid("this is no colour")
		}
	}
	return nil
}
