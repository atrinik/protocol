// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { create, toBinary } from '@bufbuild/protobuf';
import type { MessageInitShape } from '@bufbuild/protobuf';
import { PlayMessageError, ServerMessageSchema, areChoices, decodeServer, encodeServer } from '../src/index.ts';

const invalid = (error: unknown) => error instanceof PlayMessageError && error.problem === 'invalid';

test('choices of a look', () => {
  for (const choices of [[], [4, 0], [3, 0x01c04020]]) assert.ok(areChoices(choices), String(choices));
  for (const choices of [[4], [0, 4], [4, 1, 3, 1], [3, 0x02000000], [3, -1], [3, 0.5], [3, NaN], [NaN, 3]]) assert.ok(!areChoices(choices), String(choices));
});

/** Makes offers whose last people has so many values. Each of the other 4 has 1000 of 4 bytes. */
const offersOf = (last: number): MessageInitShape<typeof ServerMessageSchema> => ({
  message: {
    case: 'characters',
    value: {
      offers: [1000, 1000, 1000, 1000, last].map((count, index) => ({
        people: index + 1,
        options: [{ option: 1, values: Array.from({ length: count }, (_, at) => 0x00ffffff - at) }],
      })),
    },
  },
});

// The same numbers are in play/choices_test.go.
test('the largest offers', () => {
  decodeServer(encodeServer(offersOf(79)));
  assert.throws(() => encodeServer(offersOf(80)), invalid);
  assert.throws(() => decodeServer(toBinary(ServerMessageSchema, create(ServerMessageSchema, offersOf(80)))), invalid);
});
