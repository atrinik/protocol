// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Checks the messages about the calendar and the weather.
import { PlayMessageError, checkNumber, checkRange, checkText } from './check.ts';
import type { AreaStart, Calendar, Cold, Lightning, Weather, WeatherCalled, WeatherPoint } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import { MAXIMUM_TEXT_BYTES, checkTile } from './world.ts';

/** A day of twelve seconds. */
export const MINIMUM_DAY_TICKS = 240;
/** A day of about six days. */
export const MAXIMUM_DAY_TICKS = 10_000_000;
export const HOURS_PER_DAY = 24;
export const DAYS_PER_MONTH = 28;
export const MAXIMUM_MONTHS = 24;
/** Limits a temperature, and how much warmer an area is, on both sides of 0. */
export const MAXIMUM_DEGREES = 100;
/** Limits each list of areas in one message. */
export const MAXIMUM_AREAS = 64;
export const MAXIMUM_WEATHER_LINES = 8;
export const MAXIMUM_WEATHER_POINTS = 32;
export const MAXIMUM_STRENGTH = 100;
/** The deepest snow and the wettest ground. */
export const MAXIMUM_GROUND = 100_000;
/** The time between two steps of the rule for snow and water. */
export const GROUND_STEP_TICKS = 100;
export const MAXIMUM_COLD = 100;

export function checkCalendar({ dayTicks, day, month, year, months, fixedHour, fixedMonth }: Calendar): void {
  checkRange('day_ticks', dayTicks, MINIMUM_DAY_TICKS, MAXIMUM_DAY_TICKS);
  checkRange('day', day, 1, DAYS_PER_MONTH);
  checkRange('months', months.length, 1, MAXIMUM_MONTHS);
  checkRange('month', month, 1, months.length);
  checkNumber('year', year);
  if (fixedHour !== undefined) checkRange('fixed_hour', fixedHour, 0, HOURS_PER_DAY - 1);
  if (fixedMonth !== undefined) checkRange('fixed_month', fixedMonth, 1, months.length);
  for (const { name, season, temperature } of months) {
    checkText('name', name, 0, MAXIMUM_TEXT_BYTES);
    checkText('season', season, 0, MAXIMUM_TEXT_BYTES);
    checkDegrees('temperature', temperature);
  }
}

export function checkWeather({ areas, areasGone }: Weather): void {
  checkRange('areas', areas.length, 0, MAXIMUM_AREAS);
  checkRange('areas_gone', areasGone.length, 0, MAXIMUM_AREAS);
  for (const { area, start, lines } of areas) {
    checkArea(area);
    checkAreaStart(start);
    checkRange('lines', lines.length, 0, MAXIMUM_WEATHER_LINES);
    checkOnce('a kind of line', lines.map(({ kind }) => kind));
    for (const { points } of lines) checkPoints(points);
  }
  areasGone.forEach(checkArea);
  checkOnce('an area', [...areas.map(({ area }) => area), ...areasGone]);
}

export function checkLightning({ area, tile }: Lightning): void {
  checkArea(area);
  if (!tile) return; // The browser does not know the place.
  checkNumber('arrival', tile.arrival);
  checkTile('tile x', tile.x);
  checkTile('tile y', tile.y);
}

export function checkWeatherCalled({ area, by }: WeatherCalled): void {
  checkArea(area);
  checkText('by', by, 0, MAXIMUM_TEXT_BYTES);
}

/** Accepts undefined, which means that nothing has changed. */
export function checkCold(cold: Cold | undefined): void {
  if (!cold) return;
  checkRange('cold', cold.now, 0, MAXIMUM_COLD);
  checkRange('goal', cold.goal, 0, MAXIMUM_COLD);
}

function checkArea(name: string): void {
  checkText('area', name, 1, MAXIMUM_TEXT_BYTES);
}

function checkOnce(what: string, names: readonly unknown[]): void {
  if (new Set(names).size < names.length) throw new PlayMessageError('invalid', `${what} is there twice`);
}

/** Accepts undefined, which means that the browser knows the area already. */
function checkAreaStart(start: AreaStart | undefined): void {
  if (!start) return;
  if (!start.ground) throw new PlayMessageError('invalid', 'ground is missing');
  checkDegrees('warmer', start.warmer);
  checkRange('snow', start.ground.snow, 0, MAXIMUM_GROUND);
  checkRange('wet', start.ground.wet, 0, MAXIMUM_GROUND);
}

function checkPoints(points: readonly WeatherPoint[]): void {
  checkRange('points', points.length, 1, MAXIMUM_WEATHER_POINTS);
  let last = -Infinity;
  for (const { tick, strength, direction } of points) {
    checkRange('strength', strength, 0, MAXIMUM_STRENGTH);
    checkRange('direction', direction, 0, 255);
    if (tick <= last) throw new PlayMessageError('invalid', 'points must be in the order of their ticks');
    last = tick;
  }
}

function checkDegrees(what: string, degrees: number): void {
  checkRange(what, degrees, -MAXIMUM_DEGREES, MAXIMUM_DEGREES);
}
