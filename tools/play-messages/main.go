// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Play-messages writes the example messages of the browser play protocol, or
// reads and checks them. ts/tools/play-messages.ts does the same in Node, so
// what one writes the other can read. tools/try-play-messages.sh runs both.
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
	"github.com/atrinik/protocol/play"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type example struct {
	Name    string          `json:"name"`
	From    string          `json:"from"`
	Result  string          `json:"result"`
	Message json.RawMessage `json:"message"`
}

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "write" && os.Args[1] != "read") {
		fmt.Fprintln(os.Stderr, "usage: play-messages write|read, in the root of the repository")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "play-messages:", err)
		os.Exit(1)
	}
}

func run(command string, input io.Reader, output io.Writer) error {
	examples, err := load("fixtures/play-v1alpha1.json")
	if err != nil {
		return err
	}
	if command == "write" {
		for _, example := range examples {
			data, err := write(example)
			if err != nil {
				return fmt.Errorf("%s: %w", example.Name, err)
			}
			fmt.Fprintf(output, "%s %x\n", example.Name, data)
		}
		return nil
	}

	lines := bufio.NewScanner(input)
	for _, example := range examples {
		if !lines.Scan() {
			return fmt.Errorf("%s is missing", example.Name)
		}
		name, text, _ := strings.Cut(lines.Text(), " ")
		if name != example.Name {
			return fmt.Errorf("found %q instead of %s", name, example.Name)
		}
		data, err := hex.DecodeString(text)
		if err != nil {
			return fmt.Errorf("%s: %w", example.Name, err)
		}
		if err := read(example, data); err != nil {
			return fmt.Errorf("%s: %w", example.Name, err)
		}
	}
	if lines.Scan() {
		return errors.New("there are more messages than examples")
	}
	if err := lines.Err(); err != nil {
		return err
	}
	fmt.Fprintf(output, "Go read %d messages\n", len(examples))
	return nil
}

func load(path string) ([]example, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file struct {
		Messages []example `json:"messages"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	var writable []example
	for _, example := range file.Messages {
		if example.Result == "same" {
			writable = append(writable, example)
		}
	}
	if len(writable) == 0 {
		return nil, errors.New("there are no examples")
	}
	return writable, nil
}

func write(example example) ([]byte, error) {
	if example.From == "client" {
		message := &playv1alpha1.ClientMessage{}
		if err := protojson.Unmarshal(example.Message, message); err != nil {
			return nil, err
		}
		return play.EncodeClient(message, play.MinimumClientMessageBytes)
	}
	message := &playv1alpha1.ServerMessage{}
	if err := protojson.Unmarshal(example.Message, message); err != nil {
		return nil, err
	}
	return play.EncodeServer(message)
}

func read(example example, data []byte) error {
	var got, want proto.Message
	var err error
	if example.From == "client" {
		got, err = play.DecodeClient(data, play.MinimumClientMessageBytes)
		want = &playv1alpha1.ClientMessage{}
	} else {
		got, err = play.DecodeServer(data)
		want = &playv1alpha1.ServerMessage{}
	}
	if err != nil {
		return err
	}
	if err := protojson.Unmarshal(example.Message, want); err != nil {
		return err
	}
	if !proto.Equal(got, want) {
		return errors.New("the message differs from the example")
	}
	return nil
}
