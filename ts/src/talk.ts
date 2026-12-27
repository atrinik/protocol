// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Checks the messages about talking, the journal and trade.
import { PlayMessageError, checkNumber, checkRange, checkText } from './check.ts';
import { checkChoices, checkServiceOffers } from './choices.ts';
import { checkSpell } from './fight.ts';
import { QuestState } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import type { ClientMessage, Journal, Line, Offer, Speech, Trade } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import { MAXIMUM_LONG_TEXT_BYTES, checkItem } from './items.ts';
import { MAXIMUM_GONE, MAXIMUM_TEXT_BYTES } from './world.ts';

export const MAXIMUM_SPEECH_PARTS = 64;
/** Limits the texts of all parts of a speech together. */
export const MAXIMUM_SPEECH_BYTES = 4096;
export const MAXIMUM_ANSWERS = 16;
export const MAXIMUM_ANSWER_BYTES = 256;
export const MAXIMUM_TYPED_BYTES = 128;
/** Limits the lists of quests and of their parts in one message. The journal comes in as many messages as it needs. */
export const MAXIMUM_QUESTS = 64;
/** Limits the offers in one message, in the same way. */
export const MAXIMUM_OFFERS = 256;
export const MAXIMUM_PRICES = 1024;
export const MAXIMUM_COSTS = 16;
/** These two keep the sum of a purchase within 64 bits. */
export const MAXIMUM_ACCEPTED = 65_535;
export const MAXIMUM_PRICE = 2n ** 48n - 1n;
/** The longest time for a hint. */
const MAXIMUM_HINT_SECONDS = 3600;

/** Checks what the browser asks for in a talk or a trade. */
export function checkTalkRequest({ message }: ClientMessage): void {
  switch (message.case) {
    case 'talk':
      checkNumber('request', message.value.request);
      return checkNumber('thing', message.value.thing);
    case 'answer': {
      const { request, speech, what } = message.value;
      checkNumber('request', request);
      checkNumber('speech', speech);
      if (what.case === 'typed') return checkText('typed', what.value, 1, MAXIMUM_TYPED_BYTES);
      return checkNumber('answer', what.value ?? 0);
    }
    case 'endTalk':
    case 'endTrade':
      return checkNumber('request', message.value.request);
    case 'accept':
      checkNumber('request', message.value.request);
      checkNumber('offer', message.value.offer);
      checkRange('count', message.value.count, 1, MAXIMUM_ACCEPTED);
      checkPrice(message.value.price);
      return checkChoices(message.value.choices);
    case 'sell':
      checkNumber('request', message.value.request);
      checkNumber('thing', message.value.thing);
      checkNumber('item', message.value.item);
      return checkPrice(message.value.price);
  }
}

export function checkSpeech({ number, thing, title, parts, answers }: Speech): void {
  checkNumber('number', number);
  checkNumber('thing', thing);
  checkText('title', title, 0, MAXIMUM_TEXT_BYTES);
  checkRange('parts', parts.length, 0, MAXIMUM_SPEECH_PARTS);
  checkRange('answers', answers.length, 0, MAXIMUM_ANSWERS);
  // This also finds a text that is no Unicode.
  checkText('parts', parts.map(({ text }) => text).join('\0'), 0, MAXIMUM_SPEECH_BYTES + Math.max(parts.length - 1, 0));
  for (const { color, item } of parts) {
    checkText('color', color, 0, MAXIMUM_TEXT_BYTES);
    if (item) checkItem(item);
  }
  for (const answer of answers) {
    checkNumber('answer', answer.number);
    checkText('answer', answer.text, 1, MAXIMUM_ANSWER_BYTES);
  }
}

export function checkLine({ name, text, color, help, seconds }: Line): void {
  checkText('name', name, 0, MAXIMUM_TEXT_BYTES);
  checkText('text', text, 1, MAXIMUM_LONG_TEXT_BYTES);
  checkText('color', color, 0, MAXIMUM_TEXT_BYTES);
  checkText('help', help, 0, MAXIMUM_TEXT_BYTES);
  checkRange('seconds', seconds, 0, MAXIMUM_HINT_SECONDS);
}

export function checkJournal({ quests, parts, questsGone }: Journal): void {
  checkRange('quests', quests.length, 0, MAXIMUM_QUESTS);
  checkRange('parts', parts.length, 0, MAXIMUM_QUESTS);
  checkGone(questsGone);
  for (const { id, name, state } of quests) {
    checkNumber('quest', id);
    checkText('name', name, 0, MAXIMUM_TEXT_BYTES);
    checkQuestState(state);
  }
  for (const { id, quest, name, text, state, need } of parts) {
    checkNumber('part', id);
    checkNumber('quest', quest);
    checkText('name', name, 0, MAXIMUM_TEXT_BYTES);
    checkText('text', text, 0, MAXIMUM_LONG_TEXT_BYTES);
    checkQuestState(state);
    if (!need) continue;
    checkText('name', need.name, 0, MAXIMUM_TEXT_BYTES);
    checkText('image', need.image, 0, MAXIMUM_TEXT_BYTES);
    checkNumber('count', need.count);
    if (need.have > need.count) throw invalid('have must not be more than count');
  }
}

export function checkTrade({ thing, title, offers, offersGone, prices, pricesGone }: Trade): void {
  checkNumber('thing', thing);
  checkText('title', title, 0, MAXIMUM_TEXT_BYTES);
  checkRange('offers', offers.length, 0, MAXIMUM_OFFERS);
  checkGone(offersGone);
  checkRange('prices', prices.length, 0, MAXIMUM_PRICES);
  checkGone(pricesGone);
  offers.forEach(checkOffer);
  for (const { item, price } of prices) {
    checkNumber('item', item);
    checkPrice(price);
  }
}

function checkOffer({ id, price, costs, gets }: Offer): void {
  checkNumber('offer', id);
  checkPrice(price);
  checkRange('costs', costs.length, 0, MAXIMUM_COSTS);
  costs.forEach(checkItem);
  switch (gets.case) {
    case 'item':
      return checkItem(gets.value);
    case 'spell':
      return checkSpell(gets.value);
    case 'service':
      checkText('name', gets.value.name, 0, MAXIMUM_TEXT_BYTES);
      checkText('description', gets.value.description, 0, MAXIMUM_LONG_TEXT_BYTES);
      checkText('image', gets.value.image, 0, MAXIMUM_TEXT_BYTES);
      return checkServiceOffers(gets.value);
    default:
      throw invalid('an offer gives nothing');
  }
}

function checkQuestState(state: QuestState): void {
  if (state === QuestState.UNSPECIFIED) throw invalid('a quest or part without a state must not be told');
}

function checkPrice(price: bigint): void {
  if (price > MAXIMUM_PRICE) throw invalid('price is too high');
}

function checkGone(gone: readonly number[]): void {
  checkRange('gone', gone.length, 0, MAXIMUM_GONE);
  for (const id of gone) checkNumber('gone', id);
}

function invalid(why: string): PlayMessageError {
  return new PlayMessageError('invalid', why);
}
