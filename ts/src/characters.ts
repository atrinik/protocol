// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Checks the messages about accounts and characters.
import { PlayMessageError, checkNumber, checkRange, checkText } from './check.ts';
import { checkCharactersOffers, checkPeople } from './choices.ts';
import type { Characters, Look } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import { MAXIMUM_TEXT_BYTES } from './world.ts';

/** How many an account can have. */
export const MAXIMUM_CHARACTERS = 16;
export const MAXIMUM_LOOKS = 64;
/**
 * Limits the names in the list. In the messages that ask for a name,
 * MAXIMUM_NAME_BYTES does, so that a name that is too long is refused and does
 * not end the connection.
 */
export const MAXIMUM_CHARACTER_NAME_BYTES = 20;

/** Whether a character may have this name, by the rule in spec/play.md. A server can refuse more names. */
export function isCharacterName(name: string): boolean {
  return /^[A-Za-z0-9][A-Za-z0-9 '-]{2,18}[A-Za-z0-9]$/.test(name) && !name.includes('  ');
}

export function checkCharacters({ characters, looks, offers }: Characters): void {
  checkRange('characters', characters.length, 0, MAXIMUM_CHARACTERS);
  checkRange('looks', looks.length, 0, MAXIMUM_LOOKS);
  for (const { number, name, look, place } of characters) {
    if (!look) throw new PlayMessageError('invalid', 'look is missing');
    checkNumber('number', number);
    checkText('name', name, 0, MAXIMUM_CHARACTER_NAME_BYTES);
    checkLook(look);
    checkText('place', place, 0, MAXIMUM_TEXT_BYTES);
  }
  for (const look of looks) {
    checkNumber('number', look.number);
    checkLook(look);
  }
  checkCharactersOffers(offers);
}

function checkLook({ race, image, animation, people, choices }: Look): void {
  checkText('race', race, 0, MAXIMUM_TEXT_BYTES);
  checkText('image', image, 0, MAXIMUM_TEXT_BYTES);
  checkText('animation', animation, 0, MAXIMUM_TEXT_BYTES);
  checkPeople(people, choices);
}
