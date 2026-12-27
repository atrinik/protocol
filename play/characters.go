// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play

import (
	"regexp"
	"strings"

	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
)

const (
	// MaximumCharacters is how many an account can have.
	MaximumCharacters = 16
	MaximumLooks      = 64
	// MaximumCharacterNameBytes limits the names in the list. In the messages
	// that ask for a name, MaximumNameBytes does, so that a name that is too
	// long is refused and does not end the connection.
	MaximumCharacterNameBytes = 20
)

var characterName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 '-]{2,18}[A-Za-z0-9]$`)

// IsCharacterName says whether a character may have this name, by the rule in
// spec/play.md. A server can refuse more names.
func IsCharacterName(name string) bool {
	return characterName.MatchString(name) && !strings.Contains(name, "  ")
}

func checkCharacters(list *playv1alpha1.Characters) error {
	if err := first(
		checkRange("characters", len(list.GetCharacters()), 0, MaximumCharacters),
		checkRange("looks", len(list.GetLooks()), 0, MaximumLooks),
	); err != nil {
		return err
	}
	for _, character := range list.GetCharacters() {
		if character.GetLook() == nil {
			return invalid("look is missing")
		}
		if err := first(
			checkNumber("number", character.GetNumber()),
			checkRange("name bytes", len(character.GetName()), 0, MaximumCharacterNameBytes),
			checkLook(character.GetLook()),
			checkText("place", character.GetPlace()),
		); err != nil {
			return err
		}
	}
	for _, look := range list.GetLooks() {
		if err := first(checkNumber("number", look.GetNumber()), checkLook(look)); err != nil {
			return err
		}
	}
	return checkCharactersOffers(list.GetOffers())
}

func checkLook(look *playv1alpha1.Look) error {
	return first(
		checkText("race", look.GetRace()),
		checkText("image", look.GetImage()),
		checkText("animation", look.GetAnimation()),
		checkPeople(look.GetPeople(), look.GetChoices()),
	)
}
