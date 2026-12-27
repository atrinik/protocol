// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
	"github.com/atrinik/protocol/play"
	"google.golang.org/protobuf/proto"
)

func TestAreChoices(t *testing.T) {
	for _, test := range []struct {
		name    string
		choices []uint32
		want    bool
	}{
		{"nothing", nil, true},
		{"none that was chosen", []uint32{4, 0}, true},
		{"a colour", []uint32{3, 0x01c04020}, true},
		{"no value", []uint32{4}, false},
		{"option 0", []uint32{0, 4}, false},
		{"options that fall", []uint32{4, 1, 3, 1}, false},
		{"a colour with more", []uint32{3, 0x02000000}, false},
	} {
		if play.AreChoices(test.choices) != test.want {
			t.Error(test.name)
		}
	}
}

// largestChoices has as many bytes as a list may have.
func largestChoices() []uint32 {
	var choices []uint32
	for option := range uint32(50) {
		choices = append(choices, option+1, 0x01ffffff)
	}
	return append(choices, 0x7f, 1, 0x80, 0x3fff)
}

// offersOf makes offers whose last people has so many values. Each of the
// other 4 has 1000 of 4 bytes.
func offersOf(last uint32) *playv1alpha1.ServerMessage {
	var offers []*playv1alpha1.PeopleChoices
	for people := range uint32(5) {
		count := uint32(1000)
		if people == 4 {
			count = last
		}
		values := make([]uint32, count)
		for index := range values {
			values[index] = 0x00ffffff - uint32(index)
		}
		offers = append(offers, &playv1alpha1.PeopleChoices{
			People: people + 1, Options: []*playv1alpha1.ChoiceOption{{Option: 1, Values: values}},
		})
	}
	return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Characters{Characters: &playv1alpha1.Characters{Offers: offers}}}
}

// The same numbers are in ts/test/choices.test.ts.
func TestLargestOffers(t *testing.T) {
	const most = 79
	if size := proto.Size(offersOf(most).GetCharacters()); size > 16<<10 || size+4 <= 16<<10 {
		t.Fatalf("%d bytes", size)
	}
	data, err := play.EncodeServer(offersOf(most))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := play.DecodeServer(data); err != nil {
		t.Fatal(err)
	}
	if _, err := play.EncodeServer(offersOf(most + 1)); !errors.Is(err, play.ErrInvalid) {
		t.Error(err)
	}
	if data, err = proto.Marshal(offersOf(most + 1)); err != nil {
		t.Fatal(err)
	}
	if _, err := play.DecodeServer(data); !errors.Is(err, play.ErrInvalid) {
		t.Error(err)
	}
}

func TestLargestListOfCharactersWithChoicesFits(t *testing.T) {
	text := strings.Repeat("t", 128)
	look := &playv1alpha1.Look{
		Number: 1<<32 - 1, Race: text, Gender: 1<<31 - 1, Image: text, Animation: text, People: 0x00ffffff, Choices: largestChoices(),
	}
	character := &playv1alpha1.Character{
		Number: 1<<32 - 1, Name: strings.Repeat("n", 20), Look: look, Level: 1<<32 - 1, Place: text, InWorld: true,
	}
	fresh := proto.Clone(look).(*playv1alpha1.Look)
	fresh.Choices = nil
	list := offersOf(79)
	list.GetCharacters().Request = 1<<32 - 1
	list.GetCharacters().Characters = slices.Repeat([]*playv1alpha1.Character{character}, 16)
	list.GetCharacters().Looks = slices.Repeat([]*playv1alpha1.Look{fresh}, 64)
	if _, err := play.EncodeServer(list); err != nil {
		t.Fatal(err)
	}
}

// spec/play.md names this size, and the server counts on it.
func TestSizeOfFigureWithChoices(t *testing.T) {
	largest := figure(20, strings.Repeat("n", 40), 4)
	largest.People, largest.Choices = 0x00ffffff, largestChoices()
	if size := proto.Size(largest); size > 1590 {
		t.Errorf("%d bytes", size)
	}
	usual := &playv1alpha1.Figure{People: 1, Choices: []uint32{1, 1, 2, 4, 3, 7, 4, 2}}
	if size := proto.Size(usual); size != 12 {
		t.Errorf("%d bytes", size)
	}
}
