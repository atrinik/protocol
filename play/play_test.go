// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play_test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
	"github.com/atrinik/protocol/play"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

type example struct {
	Name    string          `json:"name"`
	From    string          `json:"from"`
	Result  string          `json:"result"`
	Hex     string          `json:"hex"`
	PadTo   int             `json:"pad_to"`
	Message json.RawMessage `json:"message"`
}

func examples(t testing.TB) []example {
	t.Helper()
	data, err := os.ReadFile("../fixtures/play-v1alpha1.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Messages []example `json:"messages"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Messages) == 0 {
		t.Fatal("there are no examples")
	}
	return file.Messages
}

func (e example) data(t testing.TB) []byte {
	t.Helper()
	data, err := hex.DecodeString(e.Hex)
	if err != nil {
		t.Fatal(err)
	}
	return pad(data, e.PadTo)
}

// pad adds an unknown field until the message has size bytes.
func pad(data []byte, size int) []byte {
	if size == 0 {
		return data
	}
	data = protowire.AppendTag(data, 1000, protowire.BytesType)
	for filler := size - len(data); ; filler-- {
		if padded := protowire.AppendBytes(slices.Clone(data), make([]byte, filler)); len(padded) == size {
			return padded
		}
	}
}

func decode(from string, data []byte) (proto.Message, bool, error) {
	return decodeUpTo(from, data, play.MinimumClientMessageBytes)
}

// decodeUpTo reads a message. The limit applies to messages from a client.
func decodeUpTo(from string, data []byte, limit int) (proto.Message, bool, error) {
	if from == "client" {
		message, err := play.DecodeClient(data, limit)
		return message, message.GetMessage() != nil, err
	}
	message, err := play.DecodeServer(data)
	return message, message.GetMessage() != nil, err
}

func encode(message proto.Message) ([]byte, error) {
	return encodeUpTo(message, play.MinimumClientMessageBytes)
}

func encodeUpTo(message proto.Message, limit int) ([]byte, error) {
	if client, ok := message.(*playv1alpha1.ClientMessage); ok {
		return play.EncodeClient(client, limit)
	}
	return play.EncodeServer(message.(*playv1alpha1.ServerMessage))
}

func TestExamples(t *testing.T) {
	failures := map[string]error{
		"too-large": play.ErrTooLarge,
		"malformed": play.ErrMalformed,
		"invalid":   play.ErrInvalid,
	}
	for _, example := range examples(t) {
		t.Run(example.Name, func(t *testing.T) {
			data := example.data(t)
			message, known, err := decode(example.From, data)
			if want, fails := failures[example.Result]; fails {
				if !errors.Is(err, want) {
					t.Fatalf("got %v, want %v", err, want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if known != (example.Result != "ignored") {
				t.Fatalf("known is %v", known)
			}
			if !known {
				return
			}
			want := message.ProtoReflect().New().Interface()
			if err := protojson.Unmarshal(example.Message, want); err != nil {
				t.Fatal(err)
			}
			if example.Result == "same" {
				if !proto.Equal(message, want) {
					t.Fatalf("got %v, want %v", message, want)
				}
				written, err := encode(want)
				if err != nil || !bytes.Equal(written, data) {
					t.Fatalf("wrote %x (%v), want %x", written, err, data)
				}
				return
			}
			// Unknown fields are kept when reading. Compare without them.
			got, err := protojson.Marshal(message)
			if err != nil {
				t.Fatal(err)
			}
			read := want.ProtoReflect().New().Interface()
			if err := protojson.Unmarshal(got, read); err != nil || !proto.Equal(read, want) {
				t.Fatalf("got %s (%v), want %v", got, err, want)
			}
		})
	}
}

func TestEveryTruncationIsMalformed(t *testing.T) {
	for _, example := range examples(t) {
		if example.Result != "same" {
			continue
		}
		data := example.data(t)
		for length := range data {
			if _, _, err := decode(example.From, data[:length]); !errors.Is(err, play.ErrMalformed) {
				t.Errorf("%s, first %d bytes: %v", example.Name, length, err)
			}
		}
	}
}

func TestServerMayAllowLargerMessages(t *testing.T) {
	data := pad([]byte{0x2a, 0x00}, 5000)
	if _, err := play.DecodeClient(data, 5000); err != nil {
		t.Fatal(err)
	}
	if _, err := play.DecodeClient(data, 4999); !errors.Is(err, play.ErrTooLarge) {
		t.Fatal(err)
	}
}

func TestEncodeRefuses(t *testing.T) {
	login := func(name, password string) *playv1alpha1.ClientMessage {
		return &playv1alpha1.ClientMessage{Message: &playv1alpha1.ClientMessage_Login{
			Login: &playv1alpha1.Login{Name: name, Password: password},
		}}
	}
	for name, test := range map[string]struct {
		message *playv1alpha1.ClientMessage
		limit   int
		want    error
	}{
		"nothing":       {nil, 100, play.ErrUnknown},
		"no kind":       {&playv1alpha1.ClientMessage{}, 100, play.ErrUnknown},
		"no name":       {login("", "b"), 100, play.ErrInvalid},
		"not UTF-8":     {login("\xff", "b"), 100, play.ErrMalformed},
		"past the size": {login("a", strings.Repeat("b", 100)), 100, play.ErrTooLarge},
	} {
		if data, err := play.EncodeClient(test.message, test.limit); !errors.Is(err, test.want) || data != nil {
			t.Errorf("%s: %x, %v", name, data, err)
		}
	}
	if _, err := play.EncodeServer(&playv1alpha1.ServerMessage{}); !errors.Is(err, play.ErrUnknown) {
		t.Error(err)
	}
}

func TestErrorsDoNotQuoteTheMessage(t *testing.T) {
	const secret = "correct horse"
	long := strings.Repeat(secret, 50)
	for _, message := range []*playv1alpha1.ClientMessage{
		{Message: &playv1alpha1.ClientMessage_Login{Login: &playv1alpha1.Login{Name: secret, Password: long}}},
		{Message: &playv1alpha1.ClientMessage_Register{Register: &playv1alpha1.Register{Invite: secret, Name: secret, Password: long}}},
		{Message: &playv1alpha1.ClientMessage_Register{Register: &playv1alpha1.Register{Invite: long, Name: secret, Password: secret}}},
	} {
		data, err := proto.Marshal(message)
		if err != nil {
			t.Fatal(err)
		}
		_, long := play.DecodeClient(data, play.MinimumClientMessageBytes)
		_, cut := play.DecodeClient(data[:len(data)-1], play.MinimumClientMessageBytes)
		for _, err := range []error{long, cut} {
			if err == nil || strings.Contains(err.Error(), secret) {
				t.Errorf("error %v", err)
			}
		}
	}
}

func TestFeatures(t *testing.T) {
	ours := []playv1alpha1.Feature{3, 1, 0, 3, 5}
	theirs := []playv1alpha1.Feature{0, 1000, 1, 3, 1, 3}
	if got := play.SharedFeatures(ours, theirs); !slices.Equal(got, []playv1alpha1.Feature{3, 1}) {
		t.Errorf("shared: %v", got)
	}
	if got := play.MissingFeatures(ours, theirs); !slices.Equal(got, []playv1alpha1.Feature{5}) {
		t.Errorf("missing: %v", got)
	}
	if got := play.SharedFeatures(ours, nil); len(got) != 0 {
		t.Errorf("shared with nobody: %v", got)
	}
}

func FuzzDecode(f *testing.F) {
	for _, example := range examples(f) {
		if example.PadTo == 0 {
			f.Add(example.From == "client", example.data(f))
		}
	}
	f.Fuzz(func(t *testing.T, client bool, data []byte) {
		from := "server"
		if client {
			from = "client"
		}
		if len(data) > play.MinimumClientMessageBytes {
			return
		}
		message, known, err := decode(from, data)
		if err != nil || !known {
			return
		}
		// What was accepted can be written, and reads the same again. It can
		// become longer, so this uses the largest limit.
		written, err := encodeUpTo(message, play.MaximumServerMessageBytes)
		if err != nil {
			t.Fatal(err)
		}
		again, _, err := decodeUpTo(from, written, play.MaximumServerMessageBytes)
		if err != nil || !proto.Equal(message, again) {
			t.Fatalf("read %v again as %v (%v)", message, again, err)
		}
	})
}
