// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// This is the text of spec/play.md, section "Calendar and weather", as a program. It only
// shows that the text and the examples fit together. Servers and pages have their own.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { fromJson } from '@bufbuild/protobuf';
import type { JsonValue } from '@bufbuild/protobuf';
import {
  AreaWeatherSchema,
  CalendarSchema,
  DAYS_PER_MONTH,
  GROUND_STEP_TICKS,
  HOURS_PER_DAY,
  MAXIMUM_GROUND,
  WeatherLineSchema,
  WeatherLine_Kind,
  encodeServer,
} from '../src/index.ts';
import type { Calendar, WeatherPoint } from '../src/index.ts';

const HOUR_DEGREES = [-4, -4, -3, -3, -2, -1, 0, 1, 2, 3, 3, 4, 4, 4, 3, 3, 2, 1, 0, -1, -2, -3, -3, -4];

const remainder = (number: number, by: number): number => ((number % by) + by) % by;

function temperature(calendar: Calendar, tick: number): number {
  const { dayTicks, months, fixedMonth } = calendar;
  const since = tick - calendar.midnight;
  const hour = calendar.fixedHour ?? Math.floor((remainder(since, dayTicks) * HOURS_PER_DAY) / dayTicks);
  const date = (calendar.month - 1) * DAYS_PER_MONTH + calendar.day - 1 + Math.floor(since / dayTicks);
  const month = fixedMonth === undefined ? Math.floor(date / DAYS_PER_MONTH) : fixedMonth - 1;
  const day = fixedMonth === undefined ? remainder(date, DAYS_PER_MONTH) : 14;
  const of = (number: number): number => months[remainder(number, months.length)]!.temperature;
  const sum = day < 14 ? of(month - 1) * (14 - day) + of(month) * (14 + day) : of(month) * (42 - day) + of(month + 1) * (day - 14);
  return Math.floor(sum / 28) + HOUR_DEGREES[hour]!;
}

function strength(points: readonly WeatherPoint[], tick: number): [number, number] {
  const first = points[0];
  if (!first) return [0, 0];
  if (tick < first.tick) return [first.strength, first.direction];
  const index = points.filter((point) => point.tick <= tick).length - 1;
  const before = points[index]!;
  const after = points[index + 1];
  if (!after) return [before.strength, before.direction];
  const part = (whole: number): number => Math.floor((whole * (tick - before.tick)) / (after.tick - before.tick));
  const turn = remainder(after.direction - before.direction, 256);
  return [
    before.strength + part(after.strength - before.strength),
    remainder(before.direction + part(turn > 128 ? turn - 256 : turn), 256),
  ];
}

function groundStep([snow, wet]: [number, number], rain: number, snowing: number, degrees: number): [number, number] {
  snow += 4 * snowing;
  wet += 8 * rain;
  snow = Math.max(snow - 4 * rain, 0);
  if (rain === 0 && snowing === 0 && (degrees <= 0 || snow === 0)) wet -= degrees > 15 ? 500 : degrees > 0 ? 250 : 50;
  if (snowing === 0 && degrees > 0) {
    const melted = Math.min(40 * degrees, snow);
    snow -= melted;
    wet += Math.floor(melted / 2);
  }
  if (snow > 12_000) snow -= 1 + Math.floor((snow - 12_000) / 1000);
  const limit = (number: number): number => Math.min(Math.max(number, 0), MAXIMUM_GROUND);
  return [limit(snow), limit(wet)];
}

interface AreaJson {
  start?: JsonValue;
  lines: JsonValue;
}

const examples: {
  calendars: Record<string, JsonValue>;
  temperatures: { calendar: string; at: [number, number][] }[];
  strengths: { name: string; points: JsonValue; at: [number, number, number][] }[];
  grounds: (AreaJson & { name: string; calendar: string; then?: (AreaJson & { now: number })[]; at: [number, number, number][] })[];
} = JSON.parse(readFileSync(new URL('../../fixtures/play-weather-v1.json', import.meta.url), 'utf8'));
const calendars = new Map(Object.entries(examples.calendars).map(([name, json]) => [name, fromJson(CalendarSchema, json)]));

test('there are examples', () => {
  assert.ok(examples.temperatures.length && examples.strengths.length && examples.grounds.length);
  for (const value of calendars.values()) encodeServer({ message: { case: 'calendar', value } });
});

for (const { calendar, at } of examples.temperatures) {
  test(`temperature of ${calendar}`, () => {
    assert.deepEqual(at.map(([tick]) => [tick, temperature(calendars.get(calendar)!, tick)]), at);
  });
}

for (const { name, points, at } of examples.strengths) {
  test(`strength of ${name}`, () => {
    const line = fromJson(WeatherLineSchema, { points });
    assert.deepEqual(at.map(([tick]) => [tick, ...strength(line.points, tick)]), at);
  });
}

for (const { name, calendar, start, lines, then = [], at } of examples.grounds) {
  test(`ground of ${name}`, () => {
    let tick = 0;
    let warmer = 0;
    let now: [number, number] = [0, 0];
    let known = new Map<WeatherLine_Kind, WeatherPoint[]>();
    const tell = (json: AreaJson): void => {
      const area = fromJson(AreaWeatherSchema, { area: 'here', start: json.start ?? null, lines: json.lines });
      encodeServer({ message: { case: 'weather', value: { areas: [area] } } });
      const ground = area.start?.ground;
      if (area.start && ground) {
        ({ warmer } = area.start);
        ({ tick } = ground);
        now = [ground.snow, ground.wet];
        known = new Map();
      }
      for (const { kind, points } of area.lines) known.set(kind, [...(known.get(kind) ?? []), ...points]);
    };
    tell({ start, lines });
    const later = [...then];
    const got = at.map(([until]) => {
      while (tick < until) {
        if (later[0] && later[0].now < tick + GROUND_STEP_TICKS) {
          tell(later.shift()!);
          continue;
        }
        tick += GROUND_STEP_TICKS;
        const [rain] = strength(known.get(WeatherLine_Kind.RAIN) ?? [], tick);
        const [snowing] = strength(known.get(WeatherLine_Kind.SNOW) ?? [], tick);
        now = groundStep(now, rain, snowing, temperature(calendars.get(calendar)!, tick) + warmer);
      }
      return [tick, ...now];
    });
    assert.deepEqual(got, at);
    assert.equal(later.length, 0);
  });
}
