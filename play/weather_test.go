// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play_test

import (
	"errors"
	"math"
	"strconv"
	"testing"

	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
	"github.com/atrinik/protocol/play"
	"google.golang.org/protobuf/proto"
)

func weather(value *playv1alpha1.Weather) *playv1alpha1.ServerMessage {
	return &playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Weather{Weather: value}}
}

func weatherLines(count, points int) *playv1alpha1.AreaWeather {
	line := &playv1alpha1.WeatherLine{}
	for tick := range points {
		line.Points = append(line.Points, &playv1alpha1.WeatherPoint{Tick: math.MinInt32 + int32(tick), Strength: 100, Direction: 255})
	}
	area := &playv1alpha1.AreaWeather{Area: "a"}
	for kind := range count {
		area.Lines = append(area.Lines, &playv1alpha1.WeatherLine{Kind: playv1alpha1.WeatherLine_Kind(kind), Points: line.Points})
	}
	return area
}

func areaNames(count int) []string {
	names := make([]string, count)
	for number := range names {
		names[number] = strconv.Itoa(number)
	}
	return names
}

// The limits are written out, so that both languages are held to the same ones.
func TestLongListsOfWeather(t *testing.T) {
	for name, test := range map[string]struct {
		most int
		make func(count int) *playv1alpha1.Weather
	}{
		"areas": {64, func(count int) *playv1alpha1.Weather {
			result := &playv1alpha1.Weather{}
			for _, name := range areaNames(count) {
				result.Areas = append(result.Areas, &playv1alpha1.AreaWeather{Area: name})
			}
			return result
		}},
		"areas gone": {64, func(count int) *playv1alpha1.Weather {
			return &playv1alpha1.Weather{AreasGone: areaNames(count)}
		}},
		"lines": {8, func(count int) *playv1alpha1.Weather {
			return &playv1alpha1.Weather{Areas: []*playv1alpha1.AreaWeather{weatherLines(count, 1)}}
		}},
		"points": {32, func(count int) *playv1alpha1.Weather {
			return &playv1alpha1.Weather{Areas: []*playv1alpha1.AreaWeather{weatherLines(1, count)}}
		}},
	} {
		data, err := play.EncodeServer(weather(test.make(test.most)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := play.DecodeServer(data); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if _, err := play.EncodeServer(weather(test.make(test.most + 1))); !errors.Is(err, play.ErrInvalid) {
			t.Errorf("writing %s: %v", name, err)
		}
		if data, err = proto.Marshal(weather(test.make(test.most + 1))); err != nil {
			t.Fatal(err)
		}
		if _, err := play.DecodeServer(data); !errors.Is(err, play.ErrInvalid) {
			t.Errorf("reading %s: %v", name, err)
		}
	}
}
