// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play

import (
	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
)

const (
	// MinimumDayTicks is a day of twelve seconds, and MaximumDayTicks one of about six days.
	MinimumDayTicks = 240
	MaximumDayTicks = 10_000_000
	HoursPerDay     = 24
	DaysPerMonth    = 28
	MaximumMonths   = 24
	// MaximumDegrees limits a temperature, and how much warmer an area is, on both sides of 0.
	MaximumDegrees = 100

	// MaximumAreas limits each list of areas in one message.
	MaximumAreas         = 64
	MaximumWeatherLines  = 8
	MaximumWeatherPoints = 32
	MaximumStrength      = 100
	// MaximumGround is the deepest snow and the wettest ground.
	MaximumGround = 100_000
	// GroundStepTicks is the time between two steps of the rule for snow and water.
	GroundStepTicks = 100
	MaximumCold     = 100
)

func checkCalendar(calendar *playv1alpha1.Calendar) error {
	months := len(calendar.GetMonths())
	if err := first(
		checkRange("day_ticks", int(calendar.GetDayTicks()), MinimumDayTicks, MaximumDayTicks),
		checkRange("day", int(calendar.GetDay()), 1, DaysPerMonth),
		checkRange("months", months, 1, MaximumMonths),
		checkRange("month", int(calendar.GetMonth()), 1, months),
		checkNumber("year", calendar.GetYear()),
		checkRange("fixed_hour", int(calendar.GetFixedHour()), 0, HoursPerDay-1),
	); err != nil {
		return err
	}
	if calendar.FixedMonth != nil {
		if err := checkRange("fixed_month", int(calendar.GetFixedMonth()), 1, months); err != nil {
			return err
		}
	}
	for _, month := range calendar.GetMonths() {
		if err := first(
			checkText("name", month.GetName()),
			checkText("season", month.GetSeason()),
			checkDegrees("temperature", month.GetTemperature()),
		); err != nil {
			return err
		}
	}
	return nil
}

func checkWeather(weather *playv1alpha1.Weather) error {
	if err := first(
		checkRange("areas", len(weather.GetAreas()), 0, MaximumAreas),
		checkRange("areas_gone", len(weather.GetAreasGone()), 0, MaximumAreas),
	); err != nil {
		return err
	}
	named := map[string]bool{}
	for _, area := range weather.GetAreas() {
		if err := first(
			checkArea(area.GetArea(), named),
			checkAreaStart(area.GetStart()),
			checkRange("lines", len(area.GetLines()), 0, MaximumWeatherLines),
		); err != nil {
			return err
		}
		kinds := map[playv1alpha1.WeatherLine_Kind]bool{}
		for _, line := range area.GetLines() {
			if kinds[line.GetKind()] {
				return invalid("a kind of line is there twice")
			}
			kinds[line.GetKind()] = true
			if err := checkWeatherPoints(line.GetPoints()); err != nil {
				return err
			}
		}
	}
	for _, area := range weather.GetAreasGone() {
		if err := checkArea(area, named); err != nil {
			return err
		}
	}
	return nil
}

// checkArea also refuses a name that is in named, unless that is nil, and adds it.
func checkArea(name string, named map[string]bool) error {
	if named[name] {
		return invalid("an area is there twice")
	}
	if named != nil {
		named[name] = true
	}
	return checkRange("area bytes", len(name), 1, MaximumTextBytes)
}

// checkAreaStart accepts nil, which means that the browser knows the area already.
func checkAreaStart(start *playv1alpha1.AreaStart) error {
	if start == nil {
		return nil
	}
	if start.GetGround() == nil {
		return invalid("ground is missing")
	}
	return first(
		checkDegrees("warmer", start.GetWarmer()),
		checkRange("snow", int(start.GetGround().GetSnow()), 0, MaximumGround),
		checkRange("wet", int(start.GetGround().GetWet()), 0, MaximumGround),
	)
}

func checkWeatherPoints(points []*playv1alpha1.WeatherPoint) error {
	if err := checkRange("points", len(points), 1, MaximumWeatherPoints); err != nil {
		return err
	}
	for index, point := range points {
		if err := first(
			checkRange("strength", int(point.GetStrength()), 0, MaximumStrength),
			checkRange("direction", int(point.GetDirection()), 0, 255),
		); err != nil {
			return err
		}
		if index > 0 && point.GetTick() <= points[index-1].GetTick() {
			return invalid("points must be in the order of their ticks")
		}
	}
	return nil
}

func checkLightning(lightning *playv1alpha1.Lightning) error {
	if err := checkArea(lightning.GetArea(), nil); err != nil {
		return err
	}
	tile := lightning.GetTile()
	if tile == nil {
		return nil // The browser does not know the place.
	}
	return first(checkNumber("arrival", tile.GetArrival()), checkTile("tile x", tile.GetX()), checkTile("tile y", tile.GetY()))
}

func checkWeatherCalled(called *playv1alpha1.WeatherCalled) error {
	return first(checkArea(called.GetArea(), nil), checkText("by", called.GetBy()))
}

// checkCold accepts nil, which means that nothing has changed. Without a number it is 0.
func checkCold(cold *playv1alpha1.Cold) error {
	return first(
		checkRange("cold", int(cold.GetNow()), 0, MaximumCold),
		checkRange("goal", int(cold.GetGoal()), 0, MaximumCold),
	)
}

func checkDegrees(what string, degrees int32) error {
	return checkRange(what, int(degrees), -MaximumDegrees, MaximumDegrees)
}
