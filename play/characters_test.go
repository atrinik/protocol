// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
	"github.com/atrinik/protocol/play"
)

func TestCharacterNames(t *testing.T) {
	data, err := os.ReadFile("../fixtures/play-v1alpha1.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Names struct{ Allowed, Refused []string } `json:"character_names"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Names.Allowed) == 0 || len(file.Names.Refused) == 0 {
		t.Fatal("there are no examples")
	}
	for _, name := range file.Names.Allowed {
		if !play.IsCharacterName(name) {
			t.Errorf("%q is refused", name)
		}
	}
	for _, name := range append(file.Names.Refused, "Ro\xffse") {
		if play.IsCharacterName(name) {
			t.Errorf("%q is allowed", name)
		}
	}
}

// The limits are written out, so that both languages are held to the same ones.
func TestLargestListOfCharactersFits(t *testing.T) {
	text := strings.Repeat("t", 128)
	look := &playv1alpha1.Look{Number: 1<<32 - 1, Race: text, Gender: 1<<31 - 1, Image: text, Animation: text}
	character := &playv1alpha1.Character{
		Number: 1<<32 - 1, Name: strings.Repeat("n", 20), Look: look, Level: 1<<32 - 1, Place: text, InWorld: true,
	}
	data, err := play.EncodeServer(&playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Characters{
		Characters: &playv1alpha1.Characters{
			Request:    1<<32 - 1,
			Characters: slices.Repeat([]*playv1alpha1.Character{character}, 16),
			Looks:      slices.Repeat([]*playv1alpha1.Look{look}, 64),
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := play.DecodeServer(data); err != nil {
		t.Fatal(err)
	}
}
