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

func inventory(items, gone int) *playv1alpha1.ServerMessage {
	return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Inventory{Inventory: &playv1alpha1.Inventory{
		Items: slices.Repeat([]*playv1alpha1.Item{{Id: 1, Count: 1}}, items), Gone: slices.Repeat([]uint32{1}, gone),
	}}}
}

func contents(items, gone int) *playv1alpha1.ServerMessage {
	list := inventory(items, gone).GetInventory()
	return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Contents{Contents: &playv1alpha1.Contents{
		Thing: 1, Items: list.GetItems(), Gone: list.GetGone(),
	}}}
}

// The limits are written out, so that both languages are held to the same ones.
func TestLongListsOfItems(t *testing.T) {
	for name, make := range map[string]func(items, gone int) *playv1alpha1.ServerMessage{"inventory": inventory, "contents": contents} {
		data, err := play.EncodeServer(make(256, 1024))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := play.DecodeServer(data); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		for _, tooMany := range []*playv1alpha1.ServerMessage{make(257, 0), make(0, 1025)} {
			if _, err := play.EncodeServer(tooMany); !errors.Is(err, play.ErrInvalid) {
				t.Errorf("writing %s: %v", name, err)
			}
			if data, err = proto.Marshal(tooMany); err != nil {
				t.Fatal(err)
			}
			if _, err := play.DecodeServer(data); !errors.Is(err, play.ErrInvalid) {
				t.Errorf("reading %s: %v", name, err)
			}
		}
	}
}

// All that can be said about one item fits, but not 256 of the longest ones.
// The server has to begin another message then.
func TestLongestItems(t *testing.T) {
	text := strings.Repeat("t", 128)
	message := inventory(1, 0)
	message.GetInventory().Items[0] = &playv1alpha1.Item{
		Id: 1, Count: 1, Name: text, Plural: text, GivenName: text, Image: text, Animation: text,
	}
	if _, err := play.EncodeServer(message); err != nil {
		t.Error(err)
	}
	message.GetInventory().Items = slices.Repeat(message.GetInventory().Items, 256)
	if _, err := play.EncodeServer(message); !errors.Is(err, play.ErrTooLarge) {
		t.Error(err)
	}
	facts := slices.Repeat([]*playv1alpha1.Fact{{Name: text, Value: &playv1alpha1.Fact_Text{Text: text}}}, 64)
	if _, err := play.EncodeServer(&playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_ItemDetails{
		ItemDetails: &playv1alpha1.ItemDetails{Request: 1, Item: 1, Description: strings.Repeat("d", 4096), Facts: facts},
	}}); err != nil {
		t.Error(err)
	}
}
