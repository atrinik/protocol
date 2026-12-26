// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Checks the messages about items.
import { PlayMessageError, checkNumber, checkRange, checkText } from './check.ts';
import { checkDye, checkDyePot, checkDyes, checkItemLook } from './dyes.ts';
import type { ClientMessage, Contents, Fact, Inventory, Item, ItemDetails, Reading, UseItem } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import { MAXIMUM_GONE, MAXIMUM_TEXT_BYTES, checkTile } from './world.ts';

/** This and MAXIMUM_GONE limit the lists of one message. An inventory comes in as many messages as it needs. */
export const MAXIMUM_ITEMS = 256;
export const MAXIMUM_FACTS = 64;
/** How many requests about items, fighting, talk and trade together may wait for an answer. The page counts them, not this package. */
export const MAXIMUM_ITEM_REQUESTS = 16;
/** Leaves room for groups of later versions. */
export const MAXIMUM_GROUP_WEIGHTS = 32;
/** Limits a description and one part of a text that is read. */
export const MAXIMUM_LONG_TEXT_BYTES = 4 << 10;

/** Checks what the browser asks to do with items. */
export function checkItemRequest({ message }: ClientMessage): void {
  switch (message.case) {
    case 'take':
      checkNumber('request', message.value.request);
      return checkNumber('thing or item', message.value.what.value ?? 0);
    case 'takeAll':
    case 'open':
    case 'close':
      checkNumber('request', message.value.request);
      return checkNumber('thing', message.value.thing);
    case 'drop':
    case 'wear':
    case 'takeOff':
    case 'examine':
      checkNumber('request', message.value.request);
      return checkNumber('item', message.value.item);
    case 'put':
      checkNumber('request', message.value.request);
      checkNumber('item', message.value.item);
      return checkNumber('thing', message.value.thing);
    case 'dropMoney':
      checkNumber('request', message.value.request);
      if (message.value.copper === 0n) throw invalid('copper must not be 0');
      return;
    case 'useBag':
      checkNumber('request', message.value.request);
      checkNumber('item', message.value.item);
      return checkNumber('group', message.value.group);
    case 'useItem':
      return checkUseItem(message.value);
    case 'dye':
      return checkDye(message.value);
  }
}

function checkUseItem({ request, item, on }: UseItem): void {
  checkNumber('request', request);
  checkNumber('item', item);
  switch (on.case) {
    case 'onItem':
    case 'onThing':
      return checkNumber('what it is used on', on.value);
    case 'onTile':
      checkNumber('arrival', on.value.arrival);
      checkTile('tile x', on.value.x);
      return checkTile('tile y', on.value.y);
  }
}

export function checkInventory({ items, gone, groups }: Inventory): void {
  checkItems(items, gone);
  checkRange('groups', groups.length, 0, MAXIMUM_GROUP_WEIGHTS);
  for (const { group } of groups) checkNumber('group', group);
}

export function checkContents({ thing, items, gone }: Contents): void {
  checkNumber('thing', thing);
  checkItems(items, gone);
}

export function checkItemDetails({ request, item, description, facts, look }: ItemDetails): void {
  checkNumber('request', request);
  checkNumber('item', item);
  checkText('description', description, 0, MAXIMUM_LONG_TEXT_BYTES);
  checkFacts(facts);
  checkItemLook(look);
}

export function checkFacts(facts: readonly Fact[]): void {
  checkRange('facts', facts.length, 0, MAXIMUM_FACTS);
  for (const { name, value } of facts) {
    if (value.case === undefined) throw invalid('a fact has no value');
    checkText('fact name', name, 1, MAXIMUM_TEXT_BYTES);
    if (value.case === 'text') checkText('fact text', value.value, 0, MAXIMUM_TEXT_BYTES);
  }
}

export function checkReading({ request, title, text }: Reading): void {
  checkNumber('request', request);
  checkText('title', title, 0, MAXIMUM_TEXT_BYTES);
  checkText('text', text, 0, MAXIMUM_LONG_TEXT_BYTES);
}

function checkItems(items: readonly Item[], gone: readonly number[]): void {
  checkRange('items', items.length, 0, MAXIMUM_ITEMS);
  checkRange('gone', gone.length, 0, MAXIMUM_GONE);
  items.forEach(checkItem);
  for (const id of gone) checkNumber('gone', id);
}

export function checkItem({ id, count, name, plural, givenName, image, animation, identified, qualityPercent, conditionPercent, isMagical, bag, dyes, dyeColours, dye }: Item): void {
  checkNumber('id', id);
  checkNumber('count', count);
  checkText('name', name, 0, MAXIMUM_TEXT_BYTES);
  checkText('plural', plural, 0, MAXIMUM_TEXT_BYTES);
  checkText('given_name', givenName, 0, MAXIMUM_TEXT_BYTES);
  checkText('image', image, 0, MAXIMUM_TEXT_BYTES);
  checkText('animation', animation, 0, MAXIMUM_TEXT_BYTES);
  checkRange('quality_percent', qualityPercent, 0, 100);
  checkRange('condition_percent', conditionPercent, 0, 100);
  checkDyes(dyes, dyeColours);
  checkDyePot(dye);
  // So a server cannot tell this by mistake.
  if (!identified && (qualityPercent !== 0 || conditionPercent !== 0 || isMagical)) {
    throw invalid('an item that is not identified says too much');
  }
  if (bag) checkRange('weight_percent', bag.weightPercent, 1, 100);
}

function invalid(why: string): PlayMessageError {
  return new PlayMessageError('invalid', why);
}
