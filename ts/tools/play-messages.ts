// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Writes the example messages of the browser play protocol, or reads and checks
// them. tools/play-messages does the same in Go, so what one writes the other
// can read. tools/try-play-messages.sh runs both.
import { readFileSync } from 'node:fs';
import { equals, fromJson } from '@bufbuild/protobuf';
import { ClientMessageSchema, ServerMessageSchema, decodeClient, decodeServer, encodeClient, encodeServer } from '../src/index.ts';
import { examples } from '../test/examples.ts';

const writable = examples.filter(({ result }) => result === 'same');
const command = process.argv[2];

if (command === 'write') {
  for (const { name, from, message } of writable) {
    const data = from === 'client'
      ? encodeClient(fromJson(ClientMessageSchema, message!))
      : encodeServer(fromJson(ServerMessageSchema, message!));
    console.log(`${name} ${Buffer.from(data).toString('hex')}`);
  }
} else if (command === 'read') {
  const lines = readFileSync(0, 'utf8').trimEnd().split('\n');
  if (lines.length !== writable.length) throw new Error(`found ${lines.length} messages instead of ${writable.length}`);
  writable.forEach(({ name, from, message }, index) => {
    const [found, hex = ''] = lines[index]!.split(' ');
    if (found !== name) throw new Error(`found ${found} instead of ${name}`);
    const data = Buffer.from(hex, 'hex');
    const same = from === 'client'
      ? equals(ClientMessageSchema, decodeClient(data), fromJson(ClientMessageSchema, message!))
      : equals(ServerMessageSchema, decodeServer(data), fromJson(ServerMessageSchema, message!));
    if (!same) throw new Error(`${name}: the message differs from the example`);
  });
  console.log(`Node read ${writable.length} messages`);
} else {
  console.error('usage: node ts/tools/play-messages.ts write|read');
  process.exitCode = 2;
}
