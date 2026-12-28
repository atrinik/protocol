// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Checks the messages about fighting, spells and the player's own state.
import { PlayMessageError, checkNumber, checkRange, checkText } from './check.ts';
import type { Cast, ClientMessage, Died, Effect, Fight, Own, Progress, QuickSlot, SetQuickSlot, Shoot, Spell } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import { Act_Kind } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import { MAXIMUM_LONG_TEXT_BYTES, checkFacts } from './items.ts';
import { checkCold } from './weather.ts';
import { MAXIMUM_GONE, MAXIMUM_TEXT_BYTES, checkFacing, checkPosition } from './world.ts';

/** Limits the lists of skills, effects and spells in one message. The state comes in as many messages as it needs. */
export const MAXIMUM_OWN = 64;
export const MAXIMUM_QUICK_SLOTS = 32;
/** Limits each list of what happened in one message. */
export const MAXIMUM_FIGHTS = 256;
/** Ten seconds. */
export const MAXIMUM_SHOT_TICKS = 200;

/** Checks what the browser asks to do in a fight. */
export function checkFightRequest({ message }: ClientMessage): void {
  switch (message.case) {
    case 'target':
      return checkNumber('request', message.value.request);
    case 'shoot':
      checkNumber('request', message.value.request);
      return checkAim(message.value.at);
    case 'cast':
      checkNumber('request', message.value.request);
      checkNumber('spell', message.value.spell);
      return checkAim(message.value.at);
    case 'setQuickSlot':
      checkNumber('request', message.value.request);
      return checkSlot(message.value);
  }
}

export function checkOwn(own: Own): void {
  checkRange('skills', own.skills.length, 0, MAXIMUM_OWN);
  checkRange('effects', own.effects.length, 0, MAXIMUM_OWN);
  checkRange('effects_gone', own.effectsGone.length, 0, MAXIMUM_GONE);
  checkRange('spells', own.spells.length, 0, MAXIMUM_OWN);
  checkRange('spells_gone', own.spellsGone.length, 0, MAXIMUM_GONE);
  checkRange('quick_slots', own.quickSlots.length, 0, MAXIMUM_QUICK_SLOTS);
  checkFacts(own.facts);
  checkCold(own.cold);
  if (own.vitals) checkNumber('max_health', own.vitals.maxHealth);
  if (own.progress) checkProgress(own.progress);
  for (const { id, name, image, progress } of own.skills) {
    checkNumber('skill', id);
    checkText('name', name, 0, MAXIMUM_TEXT_BYTES);
    checkText('image', image, 0, MAXIMUM_TEXT_BYTES);
    checkProgress(progress);
  }
  // What is checked of an effect is the same.
  own.effects.forEach(checkSpell);
  own.spells.forEach(checkSpell);
  for (const id of [...own.effectsGone, ...own.spellsGone]) checkNumber('gone', id);
  for (const slot of own.quickSlots) {
    checkSlot(slot);
    checkText('name', slot.name, 0, MAXIMUM_TEXT_BYTES);
    checkText('image', slot.image, 0, MAXIMUM_TEXT_BYTES);
  }
}

export function checkSpell({ id, name, description, image }: Spell | Effect): void {
  checkNumber('effect or spell', id);
  checkText('name', name, 0, MAXIMUM_TEXT_BYTES);
  checkText('description', description, 0, MAXIMUM_LONG_TEXT_BYTES);
  checkText('image', image, 0, MAXIMUM_TEXT_BYTES);
}

export function checkFight({ hits, acts, shots }: Fight): void {
  checkRange('hits', hits.length, 0, MAXIMUM_FIGHTS);
  checkRange('acts', acts.length, 0, MAXIMUM_FIGHTS);
  checkRange('shots', shots.length, 0, MAXIMUM_FIGHTS);
  for (const { on, damage } of hits) {
    checkNumber('on', on);
    checkText('damage', damage, 0, MAXIMUM_TEXT_BYTES);
  }
  for (const { thing, kind, ticks, animation } of acts) {
    checkNumber('thing', thing);
    // A kind of later may have some too.
    checkRange('ticks', ticks, kind === Act_Kind.DRAW ? 1 : 0, MAXIMUM_SHOT_TICKS);
    checkText('animation', animation, 0, MAXIMUM_TEXT_BYTES);
  }
  for (const { from, to, ticks, image, animation } of shots) {
    checkPosition(from);
    checkPosition(to);
    checkRange('ticks', ticks, 1, MAXIMUM_SHOT_TICKS);
    checkText('image', image, 0, MAXIMUM_TEXT_BYTES);
    checkText('animation', animation, 0, MAXIMUM_TEXT_BYTES);
  }
}

export function checkDied({ by }: Died): void {
  checkText('by', by, 0, MAXIMUM_TEXT_BYTES);
}

function checkAim(at: Shoot['at'] | Cast['at']): void {
  if (at.case === 'thing') checkNumber('thing', at.value);
  if (at.case === 'direction') checkFacing(at.value);
}

function checkSlot({ slot, what }: SetQuickSlot | QuickSlot): void {
  checkRange('slot', slot, 1, MAXIMUM_QUICK_SLOTS);
  if (what.case !== undefined) checkNumber(what.case, what.value);
}

function checkProgress(progress: Progress | undefined): void {
  if (!progress) throw new PlayMessageError('invalid', 'progress is missing');
  checkNumber('level', progress.level);
}
