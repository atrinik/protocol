// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Checks what others see of somebody: worn things, their dyes, and conditions.
import { PlayMessageError, checkNumber, checkRange, checkText } from './check.ts';
import { checkPeople } from './choices.ts';
import type { Condition, Figure, NewConditions, NewFigure } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import { MAXIMUM_THINGS } from './world.ts';

/** What everybody has to accept. For now servers send at most 20, because older pages refuse more. `spec/play.md` says so. */
export const MAXIMUM_FIGURE_PARTS = 32;
/** Limits the name of a part and of a dye. */
export const MAXIMUM_FIGURE_NAME_BYTES = 40;
export const MAXIMUM_PART_COLOURS = 4;
export const MAXIMUM_DYES = 4;
export const MAXIMUM_CONDITIONS = 16;
/** Added to red, green and blue (0xRRGGBB), it makes a colour of a part. 0 alone means the colour of the picture. */
export const COLOUR_IS_SET = 0x01000000;

/** Says whether a part or a dye may have this name. */
export function isFigureName(name: string): boolean {
  return name.length <= MAXIMUM_FIGURE_NAME_BYTES && /^[a-z0-9_]+$/.test(name);
}

export function checkFigure({ parts, people, choices }: Figure): void {
  checkRange('parts of a figure', parts.length, 0, MAXIMUM_FIGURE_PARTS);
  checkPeople(people, choices);
  for (const { slot, name, colours, magic } of parts) {
    if (slot === 0) throw invalid('a part has no slot');
    checkName('part', name);
    // So a server cannot tell by mistake that something without a picture is worn.
    if (name === '' && magic === 0) throw invalid('a part shows nothing');
    checkRange('colours of a part', colours.length, 0, MAXIMUM_PART_COLOURS);
    checkColours(colours);
  }
}

export function checkNewFigures(figures: readonly NewFigure[]): void {
  checkRange('figures', figures.length, 0, MAXIMUM_THINGS);
  for (const { id, figure } of figures) {
    if (!figure) throw invalid('figure is missing');
    checkNumber('id', id);
    checkFigure(figure);
  }
}

export function checkConditions(conditions: readonly Condition[]): void {
  checkRange('conditions of a thing', conditions.length, 0, MAXIMUM_CONDITIONS);
}

export function checkNewConditions(changes: readonly NewConditions[]): void {
  checkRange('conditions', changes.length, 0, MAXIMUM_THINGS);
  for (const { id, conditions } of changes) {
    checkNumber('id', id);
    checkConditions(conditions);
  }
}

/** Accepts 0, which means the colour of the picture. */
export function checkColours(colours: readonly number[]): void {
  for (const colour of colours) {
    if (colour !== 0 && colour >>> 24 !== 1) throw invalid('this is no colour');
  }
}

export function checkName(what: string, name: string): void {
  checkText(`${what} name`, name, 0, MAXIMUM_FIGURE_NAME_BYTES);
  if (name !== '' && !isFigureName(name)) throw invalid(`a ${what} must not have this name`);
}

function invalid(why: string): PlayMessageError {
  return new PlayMessageError('invalid', why);
}
