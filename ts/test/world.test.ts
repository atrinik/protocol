// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { create, toBinary } from '@bufbuild/protobuf';
import type { MessageInitShape } from '@bufbuild/protobuf';
import {
  MAXIMUM_LATEST_BYTES,
  PIECE_NAME_BYTES,
  PlayMessageError,
  ServerMessageSchema,
  decodeClient,
  decodeServer,
  encodeClient,
  encodeServer,
  isLatestFromClient,
  isLatestFromServer,
} from '../src/index.ts';
import type { PlayMessageProblem, SightSchema } from '../src/index.ts';

type ServerInit = MessageInitShape<typeof ServerMessageSchema>;

const fails = (problem: PlayMessageProblem) => (error: unknown) =>
  error instanceof PlayMessageError && error.problem === problem;
const times = <T>(count: number, value: T): T[] => Array.from({ length: count }, () => value);
const position = { x: 134656, y: 1632768 };
const sight = (value: MessageInitShape<typeof SightSchema>): ServerInit => ({ message: { case: 'sight', value } });
const positions = (count: number): ServerInit =>
  ({ message: { case: 'positions', value: { arrival: 1, moved: times(count, { id: 1, position }) } } });

// The limits are written out, so that both languages are held to the same ones.
// The full lists that would make long examples. The others are in the fixture.
const lists: [string, number, (count: number) => ServerInit][] = [
  ['chunks', 1024, (count) => ({
    message: { case: 'pieces', value: { chunks: times(count, { x: 4, y: 49, names: [new Uint8Array(PIECE_NAME_BYTES)] }) } },
  })],
  ['things', 256, (count) => sight({ things: times(count, { id: 1, position }) })],
  ['moved', 256, (count) => sight({ moved: times(count, { id: 1, position }) })],
  ['gone', 1024, (count) => sight({ gone: times(count, 1) })],
  ['tiles', 1024, (count) => sight({ tiles: times(count, { x: 1 }) })],
];
for (const [name, maximum, make] of lists) {
  test(`a full list: ${name}`, () => {
    decodeServer(encodeServer(make(maximum)));
    const tooMany = make(maximum + 1);
    assert.throws(() => encodeServer(tooMany), fails('invalid'));
    assert.throws(() => decodeServer(toBinary(ServerMessageSchema, create(ServerMessageSchema, tooMany))), fails('invalid'));
  });
}

test('the latest messages fit into a datagram', () => {
  assert.ok(encodeServer(positions(40)).length <= MAXIMUM_LATEST_BYTES);
  assert.throws(() => encodeServer(positions(100)), fails('too-large'));
  assert.throws(() => encodeServer(positions(257)), fails('invalid'));

  const steps = decodeClient(encodeClient({ message: { case: 'steps', value: { last: 1, steps: [{ x: 1 }] } } }));
  assert.ok(isLatestFromClient(steps));
  assert.ok(!isLatestFromClient(decodeClient(encodeClient({ message: { case: 'alive', value: {} } }))));
  assert.ok(isLatestFromServer(decodeServer(encodeServer(positions(1)))));
  assert.ok(!isLatestFromServer(decodeServer(encodeServer(sight({})))));
  // Unknown fields of a received message are written again.
  steps.$unknown = [{ no: 1000, wireType: 2, data: Uint8Array.of(0xcc, 8, ...new Uint8Array(1100)) }];
  assert.throws(() => encodeClient(steps), fails('too-large'));
});

test('a direction is made of whole numbers', () => {
  assert.throws(() => encodeClient({ message: { case: 'steps', value: { last: 1, steps: [{ x: 0.5 }] } } }), fails('malformed'));
});

test('half a character is not sent as another one', () => {
  assert.throws(() => encodeServer({ message: { case: 'place', value: { name: 'a\ud800' } } }), fails('malformed'));
});
