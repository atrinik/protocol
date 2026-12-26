// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { create, toBinary } from '@bufbuild/protobuf';
import type { MessageInitShape } from '@bufbuild/protobuf';
import { COLOUR_IS_SET, FigurePart_Magic, PlayMessageError, ServerMessageSchema, SightSchema, Slot, decodeServer, encodeServer, isFigureName } from '../src/index.ts';

type ServerInit = MessageInitShape<typeof ServerMessageSchema>;

const fails = (problem: string) => (error: unknown) => error instanceof PlayMessageError && error.problem === problem;
const times = <T>(count: number, value: T): T[] => Array.from({ length: count }, () => value);
const sight = (value: MessageInitShape<typeof SightSchema>): ServerInit => ({ message: { case: 'sight', value } });

// The limits are written out, so that both languages are held to the same ones.
const kinds: [string, (count: number) => ServerInit][] = [
  ['figures', (count) => sight({ figures: times(count, { id: 1, figure: {} }) })],
  ['sitting', (count) => sight({ sitting: times(count, { id: 1 }) })],
  ['conditions', (count) => sight({ conditions: times(count, { id: 1 }) })],
];
for (const [name, make] of kinds) {
  test(`long lists of ${name}`, () => {
    decodeServer(encodeServer(make(256)));
    assert.throws(() => encodeServer(make(257)), fails('invalid'));
    assert.throws(() => decodeServer(toBinary(ServerMessageSchema, create(ServerMessageSchema, make(257)))), fails('invalid'));
  });
}

test('the largest figures', () => {
  const part = { slot: Slot.BODY, name: 'n'.repeat(40), colours: times(4, COLOUR_IS_SET | 0xc0c0c0), magic: FigurePart_Magic.GLEAM };
  const things = (count: number) => sight({ things: times(count, { id: 1, position: {}, figure: { parts: times(20, part) } }) });
  encodeServer(things(24));
  assert.throws(() => encodeServer(things(200)), fails('too-large'));
});

test('names of parts and dyes', () => {
  for (const name of ['sword', 'leg_armour', '0', '_', 'n'.repeat(40)]) assert.ok(isFigureName(name), name);
  for (const name of ['', 'Sword', 'two words', 'sword\n', 'röd', 'n'.repeat(41)]) assert.ok(!isFigureName(name), name);
});
