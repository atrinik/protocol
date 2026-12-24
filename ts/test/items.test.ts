// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { create, toBinary } from '@bufbuild/protobuf';
import type { MessageInitShape } from '@bufbuild/protobuf';
import { PlayMessageError, ServerMessageSchema, decodeServer, encodeServer } from '../src/index.ts';

type ServerInit = MessageInitShape<typeof ServerMessageSchema>;

const fails = (problem: string) => (error: unknown) => error instanceof PlayMessageError && error.problem === problem;
const times = <T>(count: number, value: T): T[] => Array.from({ length: count }, () => value);
const lists = (items: number, gone: number) => ({ items: times(items, { id: 1, count: 1 }), gone: times(gone, 1) });

// The limits are written out, so that both languages are held to the same ones.
const kinds: [string, (items: number, gone: number) => ServerInit][] = [
  ['inventory', (items, gone) => ({ message: { case: 'inventory', value: lists(items, gone) } })],
  ['contents', (items, gone) => ({ message: { case: 'contents', value: { thing: 1, ...lists(items, gone) } } })],
];
for (const [name, make] of kinds) {
  test(`long lists of items: ${name}`, () => {
    decodeServer(encodeServer(make(256, 1024)));
    for (const tooMany of [make(257, 0), make(0, 1025)]) {
      assert.throws(() => encodeServer(tooMany), fails('invalid'));
      assert.throws(() => decodeServer(toBinary(ServerMessageSchema, create(ServerMessageSchema, tooMany))), fails('invalid'));
    }
  });
}

test('the longest items', () => {
  const text = 't'.repeat(128);
  const item = { id: 1, count: 1, name: text, plural: text, givenName: text, image: text, animation: text };
  const inventory = (count: number): ServerInit => ({ message: { case: 'inventory', value: { items: times(count, item) } } });
  encodeServer(inventory(1));
  assert.throws(() => encodeServer(inventory(256)), fails('too-large'));
  const facts = times(64, { name: text, value: { case: 'text' as const, value: text } });
  encodeServer({ message: { case: 'itemDetails', value: { request: 1, item: 1, description: 'd'.repeat(4096), facts } } });
});
