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
// The limits are written out, so that both languages are held to the same ones.
func TestLongListsInTalkAndTrade(t *testing.T) {
	running := playv1alpha1.QuestState_QUEST_STATE_RUNNING
	speech := func(speech *playv1alpha1.Speech) *playv1alpha1.ServerMessage {
		return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Speech{Speech: speech}}
	}
	journal := func(journal *playv1alpha1.Journal) *playv1alpha1.ServerMessage {
		return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Journal{Journal: journal}}
	}
	trade := func(trade *playv1alpha1.Trade) *playv1alpha1.ServerMessage {
		return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Trade{Trade: trade}}
	}
	for name, list := range map[string]struct {
		most int
		make func(count int) *playv1alpha1.ServerMessage
	}{
		"speech parts": {64, func(count int) *playv1alpha1.ServerMessage {
			return speech(&playv1alpha1.Speech{Number: 1, Thing: 7, Parts: slices.Repeat([]*playv1alpha1.SpeechPart{{}}, count)})
		}},
		"answers": {16, func(count int) *playv1alpha1.ServerMessage {
			return speech(&playv1alpha1.Speech{Number: 1, Thing: 7, Answers: slices.Repeat([]*playv1alpha1.Choice{{Number: 1, Text: "a"}}, count)})
		}},
		"quests": {64, func(count int) *playv1alpha1.ServerMessage {
			return journal(&playv1alpha1.Journal{Quests: slices.Repeat([]*playv1alpha1.Quest{{Id: 1, State: running}}, count)})
		}},
		"parts of quests": {64, func(count int) *playv1alpha1.ServerMessage {
			return journal(&playv1alpha1.Journal{Parts: slices.Repeat([]*playv1alpha1.QuestPart{{Id: 1, Quest: 1, State: running}}, count)})
		}},
		"quests gone": {1024, func(count int) *playv1alpha1.ServerMessage {
			return journal(&playv1alpha1.Journal{QuestsGone: slices.Repeat([]uint32{1}, count)})
		}},
		"offers": {256, func(count int) *playv1alpha1.ServerMessage {
			return trade(&playv1alpha1.Trade{Thing: 7, Offers: slices.Repeat([]*playv1alpha1.Offer{{Id: 1, Gets: &playv1alpha1.Offer_Service{Service: &playv1alpha1.Service{}}}}, count)})
		}},
		"prices": {1024, func(count int) *playv1alpha1.ServerMessage {
			return trade(&playv1alpha1.Trade{Thing: 7, Prices: slices.Repeat([]*playv1alpha1.Price{{Item: 1}}, count)})
		}},
		"offers gone": {1024, func(count int) *playv1alpha1.ServerMessage {
			return trade(&playv1alpha1.Trade{Thing: 7, OffersGone: slices.Repeat([]uint32{1}, count)})
		}},
		"prices gone": {1024, func(count int) *playv1alpha1.ServerMessage {
			return trade(&playv1alpha1.Trade{Thing: 7, PricesGone: slices.Repeat([]uint32{1}, count)})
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
