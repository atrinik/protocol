// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

import { readFileSync } from 'node:fs';
import type { JsonValue } from '@bufbuild/protobuf';

export interface Example {
  name: string;
  from: 'client' | 'server';
  result: 'same' | 'read' | 'ignored' | 'too-large' | 'malformed' | 'invalid';
  hex: string;
  pad_to?: number;
  message?: JsonValue;
}

export const examples: Example[] = JSON.parse(
  readFileSync(new URL('../../fixtures/play-v1alpha1.json', import.meta.url), 'utf8'),
).messages;
if (examples.length === 0) throw new Error('there are no examples');

export function bytes(example: Example): Uint8Array {
  return pad(Buffer.from(example.hex, 'hex'), example.pad_to);
}

/** Adds an unknown field until the message has `size` bytes. */
export function pad(data: Uint8Array, size?: number): Uint8Array {
  if (size === undefined) return data;
  // Field 1000 with a length, written with three bytes, which holds up to 2 MiB.
  const filler = size - data.length - 5;
  const length = [(filler & 127) | 128, ((filler >> 7) & 127) | 128, filler >> 14];
  return Uint8Array.from([...data, 0xc2, 0x3e, ...length, ...new Uint8Array(filler)]);
}
