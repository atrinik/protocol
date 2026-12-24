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

var somewhere = &playv1alpha1.Position{X: 134656, Y: 1632768}

func pieces(chunks int) *playv1alpha1.ServerMessage {
	chunk := &playv1alpha1.Chunk{X: 4, Y: 49, Names: [][]byte{make([]byte, play.PieceNameBytes)}}
	return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Pieces{
		Pieces: &playv1alpha1.Pieces{Chunks: slices.Repeat([]*playv1alpha1.Chunk{chunk}, chunks)},
	}}
}

func sight(sight *playv1alpha1.Sight) *playv1alpha1.ServerMessage {
	return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Sight{Sight: sight}}
}

func positions(count int) *playv1alpha1.ServerMessage {
	return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Positions{
		Positions: &playv1alpha1.Positions{Arrival: 1, Moved: moved(count, somewhere)},
	}}
}

func moved(count int, position *playv1alpha1.Position) []*playv1alpha1.Moved {
	return slices.Repeat([]*playv1alpha1.Moved{{Id: 1, Position: position}}, count)
}

// The full lists that would make long examples. The others are in the fixture.
func TestLongLists(t *testing.T) {
	for name, test := range map[string]struct {
		make    func(count int) *playv1alpha1.ServerMessage
		maximum int
	}{
		"chunks": {pieces, play.MaximumChunks},
		"things": {func(count int) *playv1alpha1.ServerMessage {
			thing := &playv1alpha1.Thing{Id: 1, Position: somewhere}
			return sight(&playv1alpha1.Sight{Things: slices.Repeat([]*playv1alpha1.Thing{thing}, count)})
		}, play.MaximumThings},
		"moved": {func(count int) *playv1alpha1.ServerMessage {
			return sight(&playv1alpha1.Sight{Moved: moved(count, somewhere)})
		}, play.MaximumThings},
		"gone": {func(count int) *playv1alpha1.ServerMessage {
			return sight(&playv1alpha1.Sight{Gone: slices.Repeat([]uint32{1}, count)})
		}, play.MaximumGone},
		"tiles": {func(count int) *playv1alpha1.ServerMessage {
			return sight(&playv1alpha1.Sight{Tiles: slices.Repeat([]*playv1alpha1.Tile{{X: 1}}, count)})
		}, play.MaximumTiles},
	} {
		t.Run(name, func(t *testing.T) {
			data, err := play.EncodeServer(test.make(test.maximum))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := play.DecodeServer(data); err != nil {
				t.Fatal(err)
			}
			tooMany := test.make(test.maximum + 1)
			if _, err := play.EncodeServer(tooMany); !errors.Is(err, play.ErrInvalid) {
				t.Fatalf("writing: %v", err)
			}
			if data, err = proto.Marshal(tooMany); err != nil {
				t.Fatal(err)
			}
			if _, err := play.DecodeServer(data); !errors.Is(err, play.ErrInvalid) {
				t.Fatalf("reading: %v", err)
			}
		})
	}
}

func TestLatestMessagesFitIntoADatagram(t *testing.T) {
	fits := 0
	for ; ; fits++ {
		data, err := play.EncodeServer(positions(fits + 1))
		if errors.Is(err, play.ErrTooLarge) {
			break
		}
		if err != nil || len(data) > play.MaximumLatestBytes {
			t.Fatalf("%d bytes, %v", len(data), err)
		}
	}
	if fits < 40 {
		t.Errorf("only %d positions fit", fits)
	}
	if _, err := play.EncodeServer(positions(play.MaximumThings + 1)); !errors.Is(err, play.ErrInvalid) {
		t.Errorf("too many positions: %v", err)
	}
	if !play.IsLatestFromServer(positions(1)) || play.IsLatestFromServer(pieces(1)) {
		t.Error("only Positions are latest")
	}

	steps := &playv1alpha1.ClientMessage{Message: &playv1alpha1.ClientMessage_Steps{Steps: &playv1alpha1.Steps{
		Last: 1, Steps: []*playv1alpha1.Step{{X: 1}},
	}}}
	alive := &playv1alpha1.ClientMessage{Message: &playv1alpha1.ClientMessage_Alive{Alive: &playv1alpha1.Alive{}}}
	if !play.IsLatestFromClient(steps) || play.IsLatestFromClient(alive) {
		t.Error("only Steps are latest")
	}
	// Unknown fields of a received message are written again.
	steps.ProtoReflect().SetUnknown(pad(nil, play.MaximumLatestBytes))
	if _, err := play.EncodeClient(steps, play.MinimumClientMessageBytes); !errors.Is(err, play.ErrTooLarge) {
		t.Errorf("large steps: %v", err)
	}
}
