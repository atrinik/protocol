// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { create, toBinary } from '@bufbuild/protobuf';
import type { MessageInitShape } from '@bufbuild/protobuf';
import type { WeatherLine_Kind } from '../src/index.ts';
import { PlayMessageError, ServerMessageSchema, WeatherSchema, decodeServer, encodeServer } from '../src/index.ts';

type WeatherInit = MessageInitShape<typeof WeatherSchema>;

const fails = (error: unknown): boolean => error instanceof PlayMessageError && error.problem === 'invalid';
const message = (value: WeatherInit): MessageInitShape<typeof ServerMessageSchema> => ({ message: { case: 'weather', value } });
const lines = (count: number, points: number): WeatherInit => ({
  areas: [
    {
      area: 'a',
      lines: Array.from({ length: count }, (_, kind) => ({
        kind: kind as WeatherLine_Kind,
        points: Array.from({ length: points }, (_, tick) => ({ tick: tick - 2 ** 31, strength: 100, direction: 255 })),
      })),
    },
  ],
});

// The limits are written out, so that both languages are held to the same ones.
const kinds: [string, number, (count: number) => WeatherInit][] = [
  ['areas', 64, (count) => ({ areas: Array.from({ length: count }, (_, area) => ({ area: `${area}` })) })],
  ['areas gone', 64, (count) => ({ areasGone: Array.from({ length: count }, (_, area) => `${area}`) })],
  ['lines', 8, (count) => lines(count, 1)],
  ['points', 32, (count) => lines(1, count)],
];
for (const [name, most, make] of kinds) {
  test(`long lists of ${name}`, () => {
    decodeServer(encodeServer(message(make(most))));
    assert.throws(() => encodeServer(message(make(most + 1))), fails);
    assert.throws(() => decodeServer(toBinary(ServerMessageSchema, create(ServerMessageSchema, message(make(most + 1))))), fails);
  });
}
