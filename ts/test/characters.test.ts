// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { Look_Gender, decodeServer, encodeServer, isCharacterName } from '../src/index.ts';

const names: { allowed: string[]; refused: string[] } = JSON.parse(
  readFileSync(new URL('../../fixtures/play-v1alpha1.json', import.meta.url), 'utf8'),
).character_names;

test('names of characters', () => {
  assert.ok(names.allowed.length > 0 && names.refused.length > 0);
  for (const name of names.allowed) assert.ok(isCharacterName(name), JSON.stringify(name));
  for (const name of names.refused) assert.ok(!isCharacterName(name), JSON.stringify(name));
});

test('the largest list of characters fits', () => {
  // The limits are written out, so that both languages are held to the same ones.
  const text = 't'.repeat(128);
  const most = 2 ** 32 - 1;
  const look = { number: most, race: text, gender: Look_Gender.FEMALE, image: text, animation: text };
  const character = { number: most, name: 'n'.repeat(20), look, level: most, place: text, inWorld: true };
  const characters = Array.from({ length: 16 }, () => character);
  const looks = Array.from({ length: 64 }, () => look);
  decodeServer(encodeServer({ message: { case: 'characters', value: { request: most, characters, looks } } }));
});
