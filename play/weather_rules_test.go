// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play_test

import (
	"encoding/json"
	"os"
	"testing"

	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
	"github.com/atrinik/protocol/play"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// This is the text of spec/play.md, section "Calendar and weather", as a program. It only
// shows that the text and the examples fit together. Servers and pages have their own.

func down(number, by int64) int64 {
	result := number / by
	if number%by < 0 {
		result--
	}
	return result
}

func remainder(number, by int64) int64 { return number - down(number, by)*by }

var hourDegrees = [play.HoursPerDay]int64{-4, -4, -3, -3, -2, -1, 0, 1, 2, 3, 3, 4, 4, 4, 3, 3, 2, 1, 0, -1, -2, -3, -3, -4}

func temperature(calendar *playv1alpha1.Calendar, tick int64) int64 {
	since, ticks, months := tick-int64(calendar.GetMidnight()), int64(calendar.GetDayTicks()), int64(len(calendar.GetMonths()))
	hour := remainder(since, ticks) * play.HoursPerDay / ticks
	if calendar.FixedHour != nil {
		hour = int64(calendar.GetFixedHour())
	}
	date := int64(calendar.GetMonth()-1)*play.DaysPerMonth + int64(calendar.GetDay()-1) + down(since, ticks)
	month, day := remainder(down(date, play.DaysPerMonth), months), remainder(date, play.DaysPerMonth)
	if calendar.FixedMonth != nil {
		month, day = int64(calendar.GetFixedMonth()-1), 14
	}
	of := func(month int64) int64 { return int64(calendar.GetMonths()[remainder(month, months)].GetTemperature()) }
	if day < 14 {
		return down(of(month-1)*(14-day)+of(month)*(14+day), 28) + hourDegrees[hour]
	}
	return down(of(month)*(42-day)+of(month+1)*(day-14), 28) + hourDegrees[hour]
}

func strength(points []*playv1alpha1.WeatherPoint, tick int64) (strength, direction int64) {
	if len(points) == 0 {
		return 0, 0
	}
	before := points[0]
	for _, after := range points {
		if t, u := int64(before.GetTick()), int64(after.GetTick()); t <= tick && tick < u {
			v, w := int64(before.GetStrength()), int64(after.GetStrength())
			turn := remainder(int64(after.GetDirection())-int64(before.GetDirection()), 256)
			if turn > 128 {
				turn -= 256
			}
			return v + down((w-v)*(tick-t), u-t), remainder(int64(before.GetDirection())+down(turn*(tick-t), u-t), 256)
		}
		if int64(after.GetTick()) <= tick {
			before = after
		}
	}
	return int64(before.GetStrength()), int64(before.GetDirection())
}

func groundStep(snow, wet, rain, snowing, degrees int64) (int64, int64) {
	snow += 4 * snowing
	wet += 8 * rain
	snow = max(snow-4*rain, 0)
	if rain == 0 && snowing == 0 && (degrees <= 0 || snow == 0) {
		switch {
		case degrees > 15:
			wet -= 500
		case degrees > 0:
			wet -= 250
		default:
			wet -= 50
		}
	}
	if snowing == 0 && degrees > 0 {
		melted := min(40*degrees, snow)
		snow -= melted
		wet += melted / 2
	}
	if snow > 12000 {
		snow -= 1 + (snow-12000)/1000
	}
	return min(max(snow, 0), play.MaximumGround), min(max(wet, 0), play.MaximumGround)
}

func readInto(t *testing.T, data json.RawMessage, message proto.Message) {
	t.Helper()
	if err := protojson.Unmarshal(data, message); err != nil {
		t.Fatal(err)
	}
}

func TestWeatherRules(t *testing.T) {
	data, err := os.ReadFile("../fixtures/play-weather-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples struct {
		Calendars    map[string]json.RawMessage
		Temperatures []struct {
			Calendar string
			At       [][2]int64
		}
		Strengths []struct {
			Name   string
			Points json.RawMessage
			At     [][3]int64
		}
		Grounds []struct {
			Name, Calendar string
			Start, Lines   json.RawMessage
			At             [][3]int64
		}
	}
	if err := json.Unmarshal(data, &examples); err != nil {
		t.Fatal(err)
	}
	if len(examples.Temperatures) == 0 || len(examples.Strengths) == 0 || len(examples.Grounds) == 0 {
		t.Fatal("there are no examples")
	}
	calendars := map[string]*playv1alpha1.Calendar{}
	for name, data := range examples.Calendars {
		calendars[name] = &playv1alpha1.Calendar{}
		readInto(t, data, calendars[name])
		if _, err := play.EncodeServer(&playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Calendar{Calendar: calendars[name]}}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, example := range examples.Temperatures {
		for _, at := range example.At {
			if degrees := temperature(calendars[example.Calendar], at[0]); degrees != at[1] {
				t.Errorf("%s at %d: %d degrees, not %d", example.Calendar, at[0], degrees, at[1])
			}
		}
	}
	for _, example := range examples.Strengths {
		line := &playv1alpha1.WeatherLine{}
		readInto(t, json.RawMessage(`{"points":`+string(example.Points)+`}`), line)
		for _, at := range example.At {
			if strength, direction := strength(line.GetPoints(), at[0]); strength != at[1] || direction != at[2] {
				t.Errorf("%s at %d: %d towards %d, not %d towards %d", example.Name, at[0], strength, direction, at[1], at[2])
			}
		}
	}
	for _, example := range examples.Grounds {
		area := &playv1alpha1.AreaWeather{}
		readInto(t, json.RawMessage(`{"area":"here","start":`+string(example.Start)+`,"lines":`+string(example.Lines)+`}`), area)
		weather := &playv1alpha1.Weather{Areas: []*playv1alpha1.AreaWeather{area}}
		if _, err := play.EncodeServer(&playv1alpha1.ServerMessage{Message: &playv1alpha1.ServerMessage_Weather{Weather: weather}}); err != nil {
			t.Errorf("%s: %v", example.Name, err)
		}
		lines := map[playv1alpha1.WeatherLine_Kind][]*playv1alpha1.WeatherPoint{}
		for _, line := range area.GetLines() {
			lines[line.GetKind()] = line.GetPoints()
		}
		ground := area.GetStart().GetGround()
		tick, snow, wet := int64(ground.GetTick()), int64(ground.GetSnow()), int64(ground.GetWet())
		for _, at := range example.At {
			for tick < at[0] {
				tick += play.GroundStepTicks
				rain, _ := strength(lines[playv1alpha1.WeatherLine_KIND_RAIN], tick)
				snowing, _ := strength(lines[playv1alpha1.WeatherLine_KIND_SNOW], tick)
				snow, wet = groundStep(snow, wet, rain, snowing, temperature(calendars[example.Calendar], tick)+int64(area.GetStart().GetWarmer()))
			}
			if tick != at[0] || snow != at[1] || wet != at[2] {
				t.Errorf("%s at %d: snow %d and wet %d at %d, not %d and %d", example.Name, at[0], snow, wet, tick, at[1], at[2])
			}
		}
	}
}
