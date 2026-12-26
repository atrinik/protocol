// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Checks the messages about dyeing: pots, what an item looks like, and the request.
import { PlayMessageError, checkNumber, checkRange } from './check.ts';
import { MAXIMUM_DYES, MAXIMUM_PART_COLOURS, checkColours, checkName, isFigureName } from './figures.ts';
import type { Dye, DyePot, Dyed, ItemLook } from './gen/atrinik/play/v1alpha1/play_pb.ts';

/** How many parts one item can have. A Figure has those of all that is worn. */
export const MAXIMUM_LOOK_PARTS = 4;

export function checkDye({ request, pot, item, number, count }: Dye): void {
  checkNumber('request', request);
  checkNumber('pot', pot);
  checkNumber('item', item);
  checkNumber('number', number);
  checkNumber('count', count);
}

export function checkDyed({ request, item }: Dyed): void {
  checkNumber('request', request);
  checkNumber('item', item);
}

/** Checks the names of the dyes of an item, and their colours. */
export function checkDyes(dyes: readonly string[], colours: readonly number[]): void {
  checkRange('dyes', dyes.length, 0, MAXIMUM_DYES);
  checkRange('dye_colours', colours.length, 0, dyes.length);
  checkColours(colours);
  dyes.forEach((name, index) => {
    checkName('dye', name);
    if (name === '' && colours[index]) throw invalid('a dye has a colour and no name');
  });
}

/** Accepts undefined, which means that the item is no pot of dye. */
export function checkDyePot(pot: DyePot | undefined): void {
  if (!pot) return;
  if (!isFigureName(pot.name)) throw invalid('a dye must not have this name');
  if (pot.colour === 0) throw invalid('a pot of dye has no colour');
  checkColours([pot.colour]);
}

/** Accepts undefined, which means that there is no picture of the item when it is worn. */
export function checkItemLook(look: ItemLook | undefined): void {
  if (!look) return;
  checkRange('parts of a look', look.parts.length, 1, MAXIMUM_LOOK_PARTS);
  checkRange('takes', look.takes.length, 0, MAXIMUM_DYES);
  for (const { slot, name, colours, numbers } of look.parts) {
    if (slot === 0) throw invalid('a part has no slot');
    if (!isFigureName(name)) throw invalid('a part must not have this name');
    checkRange('colours of a part', colours.length, 0, MAXIMUM_PART_COLOURS);
    checkColours(colours);
    checkRange('numbers of a part', numbers.length, 0, MAXIMUM_PART_COLOURS);
    for (const number of numbers) {
      if (number === 0 || number > look.takes.length) throw invalid('an area has a number that the look does not have');
    }
  }
}

function invalid(why: string): PlayMessageError {
  return new PlayMessageError('invalid', why);
}
