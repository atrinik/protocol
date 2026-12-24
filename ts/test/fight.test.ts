// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { create, toBinary } from '@bufbuild/protobuf';
import type { MessageInitShape } from '@bufbuild/protobuf';
import { PlayMessageError, ServerMessageSchema, decodeServer, encodeServer } from '../src/index.ts';

type ServerInit = MessageInitShape<typeof ServerMessageSchema>;

const invalid = (error: unknown) => error instanceof PlayMessageError && error.problem === 'invalid';
const times = <T>(count: number, value: T): T[] => Array.from({ length: count }, () => value);

// The limits are written out, so that both languages are held to the same ones.
const lists: [string, number, (count: number) => ServerInit][] = [
  ['hits', 256, (count) => ({ message: { case: 'fight', value: { hits: times(count, { on: 1 }) } } })],
  ['acts', 256, (count) => ({ message: { case: 'fight', value: { acts: times(count, { thing: 1 }) } } })],
  ['shots', 256, (count) => ({ message: { case: 'fight', value: { shots: times(count, { from: {}, to: {}, ticks: 1 }) } } })],
  ['health', 256, (count) => ({ message: { case: 'sight', value: { health: times(count, { id: 1, percent: 5 }) } } })],
  ['effects gone', 1024, (count) => ({ message: { case: 'own', value: { effectsGone: times(count, 1) } } })],
  ['spells gone', 1024, (count) => ({ message: { case: 'own', value: { spellsGone: times(count, 1) } } })],
];
for (const [name, most, make] of lists) {
  test(`long lists in a fight: ${name}`, () => {
    decodeServer(encodeServer(make(most)));
    const tooMany = make(most + 1);
    assert.throws(() => encodeServer(tooMany), invalid);
    assert.throws(() => decodeServer(toBinary(ServerMessageSchema, create(ServerMessageSchema, tooMany))), invalid);
  });
}

test('a speed that is not a number is not written', () => {
  for (const speed of [NaN, Infinity, 0, -1]) {
    assert.throws(() => encodeServer({ message: { case: 'sight', value: { speed: { fromStep: 1, speed } } } }), invalid);
  }
});
