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

func figure(parts int, name string, colours int) *playv1alpha1.Figure {
	return &playv1alpha1.Figure{Parts: slices.Repeat([]*playv1alpha1.FigurePart{{
		Slot: playv1alpha1.Slot_SLOT_BODY, Name: name,
		Colours: slices.Repeat([]uint32{play.ColourIsSet | 0xc0c0c0}, colours), Magic: playv1alpha1.FigurePart_MAGIC_GLEAM,
	}}, parts)}
}

// The limits are written out, so that both languages are held to the same ones.
func TestLongListsOfFigures(t *testing.T) {
	for name, make := range map[string]func(count int) *playv1alpha1.ServerMessage{
		"figures": func(count int) *playv1alpha1.ServerMessage {
			return sight(&playv1alpha1.Sight{Figures: slices.Repeat([]*playv1alpha1.NewFigure{{Id: 1, Figure: &playv1alpha1.Figure{}}}, count)})
		},
		"sitting": func(count int) *playv1alpha1.ServerMessage {
			return sight(&playv1alpha1.Sight{Sitting: slices.Repeat([]*playv1alpha1.NewSitting{{Id: 1}}, count)})
		},
		"conditions": func(count int) *playv1alpha1.ServerMessage {
			return sight(&playv1alpha1.Sight{Conditions: slices.Repeat([]*playv1alpha1.NewConditions{{Id: 1}}, count)})
		},
	} {
		data, err := play.EncodeServer(make(256))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := play.DecodeServer(data); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if _, err := play.EncodeServer(make(257)); !errors.Is(err, play.ErrInvalid) {
			t.Errorf("writing %s: %v", name, err)
		}
		if data, err = proto.Marshal(make(257)); err != nil {
			t.Fatal(err)
		}
		if _, err := play.DecodeServer(data); !errors.Is(err, play.ErrInvalid) {
			t.Errorf("reading %s: %v", name, err)
		}
	}
}

// spec/play.md names these sizes, and the server counts on them.
func TestSizesOfFigures(t *testing.T) {
	for _, test := range []struct {
		name   string
		figure *playv1alpha1.Figure
		most   int
	}{
		{"usual", figure(10, "leg_armour", 3), 320},
		{"largest so far", figure(20, strings.Repeat("n", 40), 4), 1320},
		{"largest", figure(32, strings.Repeat("n", 40), 4), 2112},
	} {
		if size := proto.Size(test.figure); size > test.most {
			t.Errorf("%s: %d bytes", test.name, size)
		}
	}
	// 200 newcomers with the largest figures do not fit into one message.
	things := slices.Repeat([]*playv1alpha1.Thing{{
		Id: 1, Position: &playv1alpha1.Position{}, Figure: figure(20, strings.Repeat("n", 40), 4),
	}}, 200)
	if _, err := play.EncodeServer(sight(&playv1alpha1.Sight{Things: things})); !errors.Is(err, play.ErrTooLarge) {
		t.Error(err)
	}
	if _, err := play.EncodeServer(sight(&playv1alpha1.Sight{Things: things[:24]})); err != nil {
		t.Error(err)
	}
}

func TestIsFigureName(t *testing.T) {
	for name, want := range map[string]bool{
		"sword": true, "leg_armour": true, "0": true, "_": true, strings.Repeat("n", 40): true,
		"": false, "Sword": false, "two words": false, "sword\n": false, "röd": false, strings.Repeat("n", 41): false,
	} {
		if play.IsFigureName(name) != want {
			t.Errorf("%q", name)
		}
	}
}
