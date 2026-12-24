// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { create, toBinary } from '@bufbuild/protobuf';
import type { MessageInitShape } from '@bufbuild/protobuf';
import { PlayMessageError, QuestState, ServerMessageSchema, decodeServer, encodeServer } from '../src/index.ts';

type ServerInit = MessageInitShape<typeof ServerMessageSchema>;

const invalid = (error: unknown) => error instanceof PlayMessageError && error.problem === 'invalid';
const times = <T>(count: number, value: T): T[] => Array.from({ length: count }, () => value);

const running = QuestState.RUNNING;

// The limits are written out, so that both languages are held to the same ones.
const lists: [string, number, (count: number) => ServerInit][] = [
  ['speech parts', 64, (count) => ({ message: { case: 'speech', value: { number: 1, thing: 7, parts: times(count, {}) } } })],
  ['answers', 16, (count) => ({ message: { case: 'speech', value: { number: 1, thing: 7, answers: times(count, { number: 1, text: 'a' }) } } })],
  ['quests', 64, (count) => ({ message: { case: 'journal', value: { quests: times(count, { id: 1, state: running }) } } })],
  ['parts of quests', 64, (count) => ({ message: { case: 'journal', value: { parts: times(count, { id: 1, quest: 1, state: running }) } } })],
  ['quests gone', 1024, (count) => ({ message: { case: 'journal', value: { questsGone: times(count, 1) } } })],
  ['offers', 256, (count) => ({ message: { case: 'trade', value: { thing: 7, offers: times(count, { id: 1, gets: { case: 'service', value: {} } }) } } })],
  ['prices', 1024, (count) => ({ message: { case: 'trade', value: { thing: 7, prices: times(count, { item: 1 }) } } })],
  ['offers gone', 1024, (count) => ({ message: { case: 'trade', value: { thing: 7, offersGone: times(count, 1) } } })],
  ['prices gone', 1024, (count) => ({ message: { case: 'trade', value: { thing: 7, pricesGone: times(count, 1) } } })],
];
for (const [name, most, make] of lists) {
  test(`long lists in talk and trade: ${name}`, () => {
    decodeServer(encodeServer(make(most)));
    const tooMany = make(most + 1);
    assert.throws(() => encodeServer(tooMany), invalid);
    assert.throws(() => decodeServer(toBinary(ServerMessageSchema, create(ServerMessageSchema, tooMany))), invalid);
  });
}
