// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play

import (
	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

const (
	// MaximumChoices is how many pairs of an option and a value a look can have.
	MaximumChoices = 64
	// MaximumChoiceBytes limits the numbers of these pairs, as they are written.
	MaximumChoiceBytes = 256
	// MaximumChoice is the largest number in choices. Above
	// MaximumOfferedChoice they are colours, with ColourIsSet.
	MaximumChoice        = 0x01ffffff
	MaximumOfferedChoice = 0x00ffffff

	// MaximumPeoples limits Characters.offers.
	MaximumPeoples = 16
	// MaximumOptions and MaximumOfferedValues are for one people, the second
	// for all its options together.
	MaximumOptions       = 64
	MaximumOfferedValues = 1024
	// MaximumOffersBytes limits Characters.offers as it is written, so that the
	// list of characters always fits into one message.
	MaximumOffersBytes = 16 << 10
)

// AreChoices says whether a look may have these choices: option, value, option,
// value and so on.
func AreChoices(choices []uint32) bool { return checkChoices(choices) == nil }

func checkChoices(choices []uint32) error {
	if len(choices)%2 != 0 {
		return invalid("a choice has no value")
	}
	if err := checkRange("choices", len(choices)/2, 0, MaximumChoices); err != nil {
		return err
	}
	size, before := 0, uint32(0)
	for index, number := range choices {
		if number > MaximumChoice {
			return invalid("a number in choices is too high")
		}
		size += protowire.SizeVarint(uint64(number))
		if index%2 == 0 {
			if number <= before {
				return invalid("the options of choices must be 1 or more and rise")
			}
			before = number
		}
	}
	return checkRange("bytes of choices", size, 0, MaximumChoiceBytes)
}

// checkPeople checks the people of a figure or look, and its choices.
func checkPeople(people uint32, choices []uint32) error {
	if people > MaximumOfferedChoice {
		return invalid("people is too high")
	}
	if people == 0 && len(choices) > 0 {
		return invalid("there are choices and no people")
	}
	return checkChoices(choices)
}

func checkCharactersOffers(offers []*playv1alpha1.PeopleChoices) error {
	if err := checkRange("offers", len(offers), 0, MaximumPeoples); err != nil {
		return err
	}
	peoples := map[uint32]bool{}
	for _, one := range offers {
		if peoples[one.GetPeople()] {
			return invalid("a people is there twice")
		}
		peoples[one.GetPeople()] = true
		if err := checkPeopleChoices(one); err != nil {
			return err
		}
	}
	return checkRange("bytes of offers", proto.Size(&playv1alpha1.Characters{Offers: offers}), 0, MaximumOffersBytes)
}

func checkPeopleChoices(one *playv1alpha1.PeopleChoices) error {
	if err := first(
		checkNumber("people", one.GetPeople()),
		checkPeople(one.GetPeople(), nil),
		checkRange("options", len(one.GetOptions()), 1, MaximumOptions),
	); err != nil {
		return err
	}
	count, options := 0, map[uint32]bool{}
	for _, option := range one.GetOptions() {
		number, values := option.GetOption(), option.GetValues()
		if number == 0 || number > MaximumChoice {
			return invalid("an option must not have this number")
		}
		if options[number] {
			return invalid("an option is there twice")
		}
		options[number] = true
		if len(values) == 0 && !option.GetAnyColour() {
			return invalid("an option offers nothing")
		}
		count += len(values)
		if err := checkRange("offered values", count, 0, MaximumOfferedValues); err != nil {
			return err
		}
		seen := make(map[uint32]bool, len(values))
		for _, value := range values {
			if value > MaximumOfferedChoice {
				return invalid("an offered value is too high")
			}
			if seen[value] {
				return invalid("a value is offered twice")
			}
			seen[value] = true
		}
	}
	return nil
}

// checkServiceOffers checks what a service offers for a look.
func checkServiceOffers(service *playv1alpha1.Service) error {
	if service.GetOffers() != nil {
		return checkPeopleChoices(service.GetOffers())
	}
	if service.GetKind() == playv1alpha1.Service_KIND_LOOK {
		return invalid("a service for looks offers nothing")
	}
	return nil
}
