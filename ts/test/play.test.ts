// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

import assert from 'node:assert/strict';
import { test } from 'node:test';
import { create, equals, fromJson, toBinary, toJson } from '@bufbuild/protobuf';
import {
  ClientMessageSchema,
  PlayMessageError,
  ServerMessageSchema,
  decodeClient,
  decodeServer,
  encodeClient,
  encodeServer,
} from '../src/index.ts';
import type { PlayMessageProblem } from '../src/index.ts';
import { bytes, examples, pad } from './examples.ts';

const fails = (problem: PlayMessageProblem) => (error: unknown) =>
  error instanceof PlayMessageError && error.problem === problem;

for (const example of examples) {
  test(example.name, () => {
    const data = bytes(example);
    const client = example.from === 'client';
    const read = () => (client ? decodeClient(data) : decodeServer(data));
    if (example.result === 'too-large' || example.result === 'malformed' || example.result === 'invalid') {
      assert.throws(read, fails(example.result));
      return;
    }
    const got = read();
    if (example.result === 'ignored') {
      assert.equal(got.message.case, undefined);
      return;
    }
    if (client) {
      const want = fromJson(ClientMessageSchema, example.message!);
      assert.ok(equals(ClientMessageSchema, fromJson(ClientMessageSchema, toJson(ClientMessageSchema, decodeClient(data))), want));
      if (example.result === 'same') assert.deepEqual(Buffer.from(encodeClient(want)), Buffer.from(data));
    } else {
      const want = fromJson(ServerMessageSchema, example.message!);
      assert.ok(equals(ServerMessageSchema, fromJson(ServerMessageSchema, toJson(ServerMessageSchema, decodeServer(data))), want));
      if (example.result === 'same') assert.deepEqual(Buffer.from(encodeServer(want)), Buffer.from(data));
    }
  });
}

test('every truncation is malformed', () => {
  for (const example of examples.filter(({ result }) => result === 'same')) {
    const data = bytes(example);
    const read = example.from === 'client' ? decodeClient : decodeServer;
    for (let length = 0; length < data.length; length++) {
      assert.throws(() => read(data.subarray(0, length)), fails('malformed'), `${example.name}, first ${length} bytes`);
    }
  }
});

test('a server may allow larger messages', () => {
  const data = pad(Uint8Array.of(0x2a, 0), 5000);
  assert.equal(decodeClient(data, 5000).message.case, 'alive');
  assert.throws(() => decodeClient(data, 4999), fails('too-large'));
});

test('refuses to write what must not be sent', () => {
  const login = (name: string, password: string) => ({ message: { case: 'login' as const, value: { name, password } } });
  assert.throws(() => encodeClient({}), fails('unknown'));
  assert.throws(() => encodeServer({}), fails('unknown'));
  assert.throws(() => encodeClient(login('', 'b')), fails('invalid'));
  assert.throws(() => encodeClient(login('ë'.repeat(33), 'b')), fails('invalid'));
  assert.throws(() => encodeClient(login('a', 'b'.repeat(100)), 100), fails('too-large'));
  assert.throws(() => encodeClient(login('a\ud800', 'b')), fails('malformed'));
  assert.throws(() => encodeClient(login('a', '\udc00b')), fails('malformed'));
  assert.throws(() => encodeClient({ message: { case: 'alive', value: { number: -1 } } }), fails('malformed'));
});

test('errors do not quote the message', () => {
  const secret = 'correct horse';
  const long = secret.repeat(50);
  for (const message of [
    { case: 'login' as const, value: { name: secret, password: long } },
    { case: 'register' as const, value: { invite: secret, name: secret, password: long } },
    { case: 'register' as const, value: { invite: long, name: secret, password: secret } },
  ]) {
    const data = toBinary(ClientMessageSchema, create(ClientMessageSchema, { message }));
    for (const cut of [data, data.subarray(0, -1)]) {
      assert.throws(() => decodeClient(cut), (error: Error) => !error.message.includes(secret) && error.cause === undefined);
    }
  }
});
