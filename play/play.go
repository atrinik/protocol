// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Package play reads, checks and writes the messages between a browser and the
// Atrinik server. spec/play.md describes them. The package knows nothing about
// connections or about the order in which messages may come.
package play

import (
	"errors"
	"fmt"
	"slices"

	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
	"google.golang.org/protobuf/proto"
)

const (
	// MinimumClientMessageBytes is the smallest limit a server may set for
	// messages from the browser, and the limit until its hello has arrived.
	MinimumClientMessageBytes = 4 << 10
	// MaximumServerMessageBytes limits every message from the server.
	MaximumServerMessageBytes = 64 << 10

	MaximumFeatures      = 64
	MaximumNameBytes     = 64
	MaximumPasswordBytes = 256
	MaximumInviteBytes   = 64
	TokenBytes           = 32
	MaximumSeconds       = 3600

	// MaximumLatestBytes limits Steps and Positions, which have to fit into a
	// datagram.
	MaximumLatestBytes = 1100

	MaximumSteps     = 8
	MaximumDirection = 127
	// MaximumCorrections is one for each tick of a minute.
	MaximumCorrections = 1200
	MaximumChunks      = 1024
	MaximumChunkPieces = 32
	PieceNameBytes     = 16
	// MaximumThings limits each list of things in one message.
	MaximumThings    = 256
	MaximumGone      = 1024
	MaximumTiles     = 1024
	MaximumTextBytes = 128
	// UnitsPerTile is the length of a tile in a position.
	UnitsPerTile = 1024
	// MaximumTile is the last tile of a plane that a position can reach.
	MaximumTile = 1<<31/UnitsPerTile - 1
)

var (
	// ErrTooLarge means the message has more bytes than allowed.
	ErrTooLarge = errors.New("play message is too large")
	// ErrMalformed means the bytes are not a message.
	ErrMalformed = errors.New("play message is malformed")
	// ErrInvalid means a value in the message is not allowed.
	ErrInvalid = errors.New("play message is invalid")
	// ErrUnknown means a message to be sent has no known member.
	ErrUnknown = errors.New("play message has no known member")
)

// DecodeClient reads a message from a browser. A message whose GetMessage is
// nil is of a kind this version does not know, and must be ignored. Errors
// never contain anything from the message.
func DecodeClient(data []byte, limit int) (*playv1alpha1.ClientMessage, error) {
	message := &playv1alpha1.ClientMessage{}
	if err := decode(data, limit, message); err != nil {
		return nil, err
	}
	if err := checkLatest(data, IsLatestFromClient(message)); err != nil {
		return nil, err
	}
	if err := checkClient(message); err != nil {
		return nil, err
	}
	return message, nil
}

// DecodeServer reads a message from a server, by the same rules.
func DecodeServer(data []byte) (*playv1alpha1.ServerMessage, error) {
	message := &playv1alpha1.ServerMessage{}
	if err := decode(data, MaximumServerMessageBytes, message); err != nil {
		return nil, err
	}
	if err := checkLatest(data, IsLatestFromServer(message)); err != nil {
		return nil, err
	}
	if err := checkServer(message); err != nil {
		return nil, err
	}
	return message, nil
}

// EncodeClient checks and writes a message from a browser.
func EncodeClient(message *playv1alpha1.ClientMessage, limit int) ([]byte, error) {
	if message.GetMessage() == nil {
		return nil, ErrUnknown
	}
	if err := checkClient(message); err != nil {
		return nil, err
	}
	if IsLatestFromClient(message) {
		limit = min(limit, MaximumLatestBytes)
	}
	return encode(message, limit)
}

// EncodeServer checks and writes a message from a server.
func EncodeServer(message *playv1alpha1.ServerMessage) ([]byte, error) {
	if message.GetMessage() == nil {
		return nil, ErrUnknown
	}
	if err := checkServer(message); err != nil {
		return nil, err
	}
	limit := MaximumServerMessageBytes
	if IsLatestFromServer(message) {
		limit = MaximumLatestBytes
	}
	return encode(message, limit)
}

// IsLatestFromClient says whether a newer message of the same kind replaces
// this one, so that it may be lost or overtaken.
func IsLatestFromClient(message *playv1alpha1.ClientMessage) bool { return message.GetSteps() != nil }

// IsLatestFromServer says the same of a message from the server.
func IsLatestFromServer(message *playv1alpha1.ServerMessage) bool {
	return message.GetPositions() != nil
}

// SharedFeatures returns the features in both lists, in the order of ours and
// each once. Numbers that we do not know, and 0, are left out.
func SharedFeatures(ours, theirs []playv1alpha1.Feature) []playv1alpha1.Feature {
	var shared []playv1alpha1.Feature
	for _, feature := range ours {
		if feature != 0 && slices.Contains(theirs, feature) && !slices.Contains(shared, feature) {
			shared = append(shared, feature)
		}
	}
	return shared
}

// MissingFeatures returns the features in required that are not in theirs.
func MissingFeatures(required, theirs []playv1alpha1.Feature) []playv1alpha1.Feature {
	var missing []playv1alpha1.Feature
	for _, feature := range required {
		if feature != 0 && !slices.Contains(theirs, feature) && !slices.Contains(missing, feature) {
			missing = append(missing, feature)
		}
	}
	return missing
}

func decode(data []byte, limit int, message proto.Message) error {
	if len(data) > limit {
		return ErrTooLarge
	}
	// The library's error is left out: it can quote the message.
	if len(data) == 0 || proto.Unmarshal(data, message) != nil {
		return ErrMalformed
	}
	return nil
}

func encode(message proto.Message, limit int) ([]byte, error) {
	data, err := proto.MarshalOptions{Deterministic: true}.Marshal(message)
	if err != nil {
		return nil, ErrMalformed
	}
	if len(data) > limit {
		return nil, ErrTooLarge
	}
	return data, nil
}

func checkLatest(data []byte, latest bool) error {
	if latest && len(data) > MaximumLatestBytes {
		return ErrTooLarge
	}
	return nil
}

func checkClient(message *playv1alpha1.ClientMessage) error {
	switch kind := message.GetMessage().(type) {
	case *playv1alpha1.ClientMessage_Hello:
		return checkFeatures(kind.Hello.GetFeatures())
	case *playv1alpha1.ClientMessage_Login:
		if err := checkRange("name bytes", len(kind.Login.GetName()), 1, MaximumNameBytes); err != nil {
			return err
		}
		return checkRange("password bytes", len(kind.Login.GetPassword()), 1, MaximumPasswordBytes)
	case *playv1alpha1.ClientMessage_Resume:
		return checkRange("token bytes", len(kind.Resume.GetToken()), TokenBytes, TokenBytes)
	case *playv1alpha1.ClientMessage_Steps:
		return checkSteps(kind.Steps)
	case *playv1alpha1.ClientMessage_UseExit:
		return checkUseExit(kind.UseExit)
	case *playv1alpha1.ClientMessage_Corrections:
		return checkCorrections(kind.Corrections)
	case *playv1alpha1.ClientMessage_Register:
		return first(
			checkRange("invite bytes", len(kind.Register.GetInvite()), 1, MaximumInviteBytes),
			checkRange("name bytes", len(kind.Register.GetName()), 1, MaximumNameBytes),
			checkRange("password bytes", len(kind.Register.GetPassword()), 1, MaximumPasswordBytes),
		)
	case *playv1alpha1.ClientMessage_MakeCharacter:
		return first(
			checkNumber("request", kind.MakeCharacter.GetRequest()),
			checkRange("name bytes", len(kind.MakeCharacter.GetName()), 1, MaximumNameBytes),
			checkNumber("look", kind.MakeCharacter.GetLook()),
			checkChoices(kind.MakeCharacter.GetChoices()),
		)
	case *playv1alpha1.ClientMessage_NameCharacter:
		return first(
			checkNumber("request", kind.NameCharacter.GetRequest()),
			checkNumber("character", kind.NameCharacter.GetCharacter()),
			checkRange("name bytes", len(kind.NameCharacter.GetName()), 1, MaximumNameBytes),
		)
	case *playv1alpha1.ClientMessage_Enter:
		return first(checkNumber("request", kind.Enter.GetRequest()), checkNumber("character", kind.Enter.GetCharacter()))
	case *playv1alpha1.ClientMessage_Leave:
		return checkNumber("request", kind.Leave.GetRequest())
	case *playv1alpha1.ClientMessage_Stay:
		return checkNumber("request", kind.Stay.GetRequest())
	}
	return first(checkItemRequest(message), checkFightRequest(message), checkTalkRequest(message), checkRestRequest(message))
}

func checkServer(message *playv1alpha1.ServerMessage) error {
	switch kind := message.GetMessage().(type) {
	case *playv1alpha1.ServerMessage_Hello:
		if err := checkFeatures(kind.Hello.GetFeatures()); err != nil {
			return err
		}
		limits := kind.Hello.GetLimits()
		if err := checkRange("max_message_bytes", int(limits.GetMaxMessageBytes()),
			MinimumClientMessageBytes, MaximumServerMessageBytes); err != nil {
			return err
		}
		if err := checkRange("login_seconds", int(limits.GetLoginSeconds()), 1, MaximumSeconds); err != nil {
			return err
		}
		if err := checkRange("silence_seconds", int(limits.GetSilenceSeconds()), 1, MaximumSeconds); err != nil {
			return err
		}
		return checkRange("resume_seconds", int(limits.GetResumeSeconds()), 1, MaximumSeconds)
	case *playv1alpha1.ServerMessage_LoggedIn:
		return checkRange("token bytes", len(kind.LoggedIn.GetToken()), TokenBytes, TokenBytes)
	case *playv1alpha1.ServerMessage_LoginRefused:
		return checkRange("retry_seconds", int(kind.LoginRefused.GetRetrySeconds()), 0, MaximumSeconds)
	case *playv1alpha1.ServerMessage_Goodbye:
		return checkFeatures(kind.Goodbye.GetMissingFeatures())
	case *playv1alpha1.ServerMessage_Arrived:
		return checkArrived(kind.Arrived)
	case *playv1alpha1.ServerMessage_Place:
		return first(checkText("name", kind.Place.GetName()), checkText("music", kind.Place.GetMusic()))
	case *playv1alpha1.ServerMessage_Pieces:
		return checkPieces(kind.Pieces)
	case *playv1alpha1.ServerMessage_Sight:
		return checkSight(kind.Sight)
	case *playv1alpha1.ServerMessage_Positions:
		return checkPositions(kind.Positions)
	case *playv1alpha1.ServerMessage_Characters:
		return checkCharacters(kind.Characters)
	case *playv1alpha1.ServerMessage_Refused:
		return first(
			checkNumber("request", kind.Refused.GetRequest()),
			checkRange("retry_seconds", int(kind.Refused.GetRetrySeconds()), 0, MaximumSeconds),
		)
	case *playv1alpha1.ServerMessage_Leaving:
		return first(
			checkNumber("request", kind.Leaving.GetRequest()),
			checkRange("seconds", int(kind.Leaving.GetSeconds()), 1, MaximumSeconds),
		)
	case *playv1alpha1.ServerMessage_Done:
		return checkNumber("request", kind.Done.GetRequest())
	case *playv1alpha1.ServerMessage_Inventory:
		return checkInventory(kind.Inventory)
	case *playv1alpha1.ServerMessage_Contents:
		return first(checkNumber("thing", kind.Contents.GetThing()), checkItems(kind.Contents.GetItems(), kind.Contents.GetGone()))
	case *playv1alpha1.ServerMessage_Closed:
		return checkNumber("thing", kind.Closed.GetThing())
	case *playv1alpha1.ServerMessage_ItemDetails:
		return checkItemDetails(kind.ItemDetails)
	case *playv1alpha1.ServerMessage_Dyed:
		return checkDyed(kind.Dyed)
	case *playv1alpha1.ServerMessage_Reading:
		return first(
			checkNumber("request", kind.Reading.GetRequest()),
			checkText("title", kind.Reading.GetTitle()),
			checkRange("text bytes", len(kind.Reading.GetText()), 0, MaximumLongTextBytes),
		)
	case *playv1alpha1.ServerMessage_Own:
		return checkOwn(kind.Own)
	case *playv1alpha1.ServerMessage_Fight:
		return checkFight(kind.Fight)
	case *playv1alpha1.ServerMessage_Died:
		return checkText("by", kind.Died.GetBy())
	case *playv1alpha1.ServerMessage_Speech:
		return checkSpeech(kind.Speech)
	case *playv1alpha1.ServerMessage_Line:
		return checkLine(kind.Line)
	case *playv1alpha1.ServerMessage_Journal:
		return checkJournal(kind.Journal)
	case *playv1alpha1.ServerMessage_Trade:
		return checkTrade(kind.Trade)
	case *playv1alpha1.ServerMessage_Calendar:
		return checkCalendar(kind.Calendar)
	case *playv1alpha1.ServerMessage_Weather:
		return checkWeather(kind.Weather)
	case *playv1alpha1.ServerMessage_Lightning:
		return checkLightning(kind.Lightning)
	case *playv1alpha1.ServerMessage_WeatherCalled:
		return checkWeatherCalled(kind.WeatherCalled)
	}
	return nil
}

func checkFeatures(features []playv1alpha1.Feature) error {
	return checkRange("features", len(features), 0, MaximumFeatures)
}

func checkRange(what string, value, minimum, maximum int) error {
	if value < minimum || value > maximum {
		return fmt.Errorf("%w: %s must be %d to %d", ErrInvalid, what, minimum, maximum)
	}
	return nil
}
