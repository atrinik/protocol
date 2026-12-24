// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play_test

import (
	"errors"
	"slices"
	"testing"

	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
	"github.com/atrinik/protocol/play"
	"google.golang.org/protobuf/proto"
)

// The limits are written out, so that both languages are held to the same ones.
func TestLongListsInAFight(t *testing.T) {
	place := &playv1alpha1.Position{}
	fight := func(fight *playv1alpha1.Fight) *playv1alpha1.ServerMessage {
		return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Fight{Fight: fight}}
	}
	own := func(own *playv1alpha1.Own) *playv1alpha1.ServerMessage {
		return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Own{Own: own}}
	}
	for name, list := range map[string]struct {
		most int
		make func(count int) *playv1alpha1.ServerMessage
	}{
		"hits": {256, func(count int) *playv1alpha1.ServerMessage {
			return fight(&playv1alpha1.Fight{Hits: slices.Repeat([]*playv1alpha1.Hit{{On: 1}}, count)})
		}},
		"acts": {256, func(count int) *playv1alpha1.ServerMessage {
			return fight(&playv1alpha1.Fight{Acts: slices.Repeat([]*playv1alpha1.Act{{Thing: 1}}, count)})
		}},
		"shots": {256, func(count int) *playv1alpha1.ServerMessage {
			return fight(&playv1alpha1.Fight{Shots: slices.Repeat([]*playv1alpha1.Shot{{From: place, To: place, Ticks: 1}}, count)})
		}},
		"health": {256, func(count int) *playv1alpha1.ServerMessage {
			return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Sight{Sight: &playv1alpha1.Sight{
				Health: slices.Repeat([]*playv1alpha1.Health{{Id: 1, Percent: 5}}, count),
			}}}
		}},
		"effects gone": {1024, func(count int) *playv1alpha1.ServerMessage {
			return own(&playv1alpha1.Own{EffectsGone: slices.Repeat([]uint32{1}, count)})
		}},
		"spells gone": {1024, func(count int) *playv1alpha1.ServerMessage {
			return own(&playv1alpha1.Own{SpellsGone: slices.Repeat([]uint32{1}, count)})
		}},
	} {
		data, err := play.EncodeServer(list.make(list.most))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := play.DecodeServer(data); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		tooMany := list.make(list.most + 1)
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
