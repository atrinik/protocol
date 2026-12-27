// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Reads, checks and writes the messages between a browser and the Atrinik
// server. spec/play.md describes them. Nothing here knows about connections or
// about the order in which messages may come.
import { create, fromBinary, toBinary } from '@bufbuild/protobuf';
import type { DescMessage, MessageInitShape, MessageShape } from '@bufbuild/protobuf';
import { ClientMessageSchema, ServerMessageSchema } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import type { ClientMessage, Feature, ServerMessage } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import { checkCharacters } from './characters.ts';
import { PlayMessageError, checkNumber, checkRange, checkText } from './check.ts';
import { checkChoices } from './choices.ts';
import { checkDied, checkFight, checkFightRequest, checkOwn } from './fight.ts';
import { checkDyed } from './dyes.ts';
import { checkContents, checkInventory, checkItemDetails, checkItemRequest, checkReading } from './items.ts';
import { checkRestRequest } from './rest.ts';
import { checkJournal, checkLine, checkSpeech, checkTalkRequest, checkTrade } from './talk.ts';
import { checkCalendar, checkLightning, checkWeather, checkWeatherCalled } from './weather.ts';
import { MAXIMUM_LATEST_BYTES, checkArrived, checkCorrections, checkPieces, checkPlace, checkPositions, checkSight, checkSteps, checkUseExit } from './world.ts';

export * from './gen/atrinik/play/v1alpha1/play_pb.ts';
export { MAXIMUM_CHARACTERS, MAXIMUM_CHARACTER_NAME_BYTES, MAXIMUM_LOOKS, isCharacterName } from './characters.ts';
export { PlayMessageError } from './check.ts';
export type { PlayMessageProblem } from './check.ts';
export {
  MAXIMUM_CHOICE,
  MAXIMUM_CHOICES,
  MAXIMUM_CHOICE_BYTES,
  MAXIMUM_OFFERED_CHOICE,
  MAXIMUM_OFFERED_VALUES,
  MAXIMUM_OFFERS_BYTES,
  MAXIMUM_OPTIONS,
  MAXIMUM_PEOPLES,
  areChoices,
} from './choices.ts';
export { MAXIMUM_LOOK_PARTS } from './dyes.ts';
export {
  COLOUR_IS_SET,
  MAXIMUM_CONDITIONS,
  MAXIMUM_DYES,
  MAXIMUM_FIGURE_NAME_BYTES,
  MAXIMUM_FIGURE_PARTS,
  MAXIMUM_PART_COLOURS,
  isFigureName,
} from './figures.ts';
export { MAXIMUM_FIGHTS, MAXIMUM_OWN, MAXIMUM_QUICK_SLOTS, MAXIMUM_SHOT_TICKS } from './fight.ts';
export { MAXIMUM_FACTS, MAXIMUM_GROUP_WEIGHTS, MAXIMUM_ITEMS, MAXIMUM_ITEM_REQUESTS, MAXIMUM_LONG_TEXT_BYTES } from './items.ts';
export { MAXIMUM_SIT_DOWN_TICKS } from './rest.ts';
export {
  MAXIMUM_ACCEPTED,
  MAXIMUM_ANSWERS,
  MAXIMUM_ANSWER_BYTES,
  MAXIMUM_COSTS,
  MAXIMUM_OFFERS,
  MAXIMUM_PRICE,
  MAXIMUM_PRICES,
  MAXIMUM_QUESTS,
  MAXIMUM_SPEECH_BYTES,
  MAXIMUM_SPEECH_PARTS,
  MAXIMUM_TYPED_BYTES,
} from './talk.ts';
export {
  HEALTH_STEP_PERCENT,
  MAXIMUM_BODY_RADIUS,
  MAXIMUM_CHUNKS,
  MAXIMUM_CHUNK_PIECES,
  MAXIMUM_CORRECTIONS,
  MAXIMUM_DIRECTION,
  MAXIMUM_GONE,
  MAXIMUM_LATEST_BYTES,
  MAXIMUM_SPEED,
  MAXIMUM_STEPS,
  MAXIMUM_TEXT_BYTES,
  MAXIMUM_THINGS,
  MAXIMUM_TILE,
  MAXIMUM_TILES,
  MINIMUM_BODY_RADIUS,
  PIECE_NAME_BYTES,
  UNITS_PER_TILE,
} from './world.ts';

export {
  DAYS_PER_MONTH,
  GROUND_STEP_TICKS,
  HOURS_PER_DAY,
  MAXIMUM_AREAS,
  MAXIMUM_COLD,
  MAXIMUM_DAY_TICKS,
  MAXIMUM_DEGREES,
  MAXIMUM_GROUND,
  MAXIMUM_MONTHS,
  MAXIMUM_STRENGTH,
  MAXIMUM_WEATHER_LINES,
  MAXIMUM_WEATHER_POINTS,
  MINIMUM_DAY_TICKS,
} from './weather.ts';

/** The smallest limit a server may set for messages from the browser, and the limit until its hello has arrived. */
export const MINIMUM_CLIENT_MESSAGE_BYTES = 4 << 10;
/** Limits every message from the server. */
export const MAXIMUM_SERVER_MESSAGE_BYTES = 64 << 10;
export const MAXIMUM_FEATURES = 64;
export const MAXIMUM_NAME_BYTES = 64;
export const MAXIMUM_PASSWORD_BYTES = 256;
export const MAXIMUM_INVITE_BYTES = 64;
export const TOKEN_BYTES = 32;
export const MAXIMUM_SECONDS = 3600;

/**
 * Reads a message from a server. If `message.case` is undefined, the message is
 * of a kind this version does not know, and must be ignored.
 */
export function decodeServer(data: Uint8Array): ServerMessage {
  const message = decode(ServerMessageSchema, data, MAXIMUM_SERVER_MESSAGE_BYTES);
  checkLatest(data, isLatestFromServer(message));
  checkServer(message);
  return message;
}

/** Reads a message from a browser, by the same rules. */
export function decodeClient(data: Uint8Array, limit = MINIMUM_CLIENT_MESSAGE_BYTES): ClientMessage {
  const message = decode(ClientMessageSchema, data, limit);
  checkLatest(data, isLatestFromClient(message));
  checkClient(message);
  return message;
}

/** Checks and writes a message from a browser. */
export function encodeClient(
  message: MessageInitShape<typeof ClientMessageSchema>,
  limit = MINIMUM_CLIENT_MESSAGE_BYTES,
): Uint8Array<ArrayBuffer> {
  const complete = create(ClientMessageSchema, message);
  if (complete.message.case === undefined) throw new PlayMessageError('unknown');
  checkClient(complete);
  return encode(ClientMessageSchema, complete, isLatestFromClient(complete) ? Math.min(limit, MAXIMUM_LATEST_BYTES) : limit);
}

/** Checks and writes a message from a server. */
export function encodeServer(message: MessageInitShape<typeof ServerMessageSchema>): Uint8Array<ArrayBuffer> {
  const complete = create(ServerMessageSchema, message);
  if (complete.message.case === undefined) throw new PlayMessageError('unknown');
  checkServer(complete);
  return encode(ServerMessageSchema, complete, isLatestFromServer(complete) ? MAXIMUM_LATEST_BYTES : MAXIMUM_SERVER_MESSAGE_BYTES);
}

/** Whether a newer message of the same kind replaces this one, so that it may be lost or overtaken. */
export function isLatestFromClient({ message }: ClientMessage): boolean {
  return message.case === 'steps';
}

/** The same for a message from the server. */
export function isLatestFromServer({ message }: ServerMessage): boolean {
  return message.case === 'positions';
}

function checkLatest(data: Uint8Array, latest: boolean): void {
  if (latest && data.length > MAXIMUM_LATEST_BYTES) throw new PlayMessageError('too-large');
}

function decode<Desc extends DescMessage>(schema: Desc, data: Uint8Array, limit: number): MessageShape<Desc> {
  if (data.length > limit) throw new PlayMessageError('too-large');
  if (data.length === 0) throw new PlayMessageError('malformed');
  try {
    return fromBinary(schema, data);
  } catch {
    // The library's error is left out: it can quote the message.
    throw new PlayMessageError('malformed');
  }
}

function encode<Desc extends DescMessage>(schema: Desc, message: MessageShape<Desc>, limit: number): Uint8Array<ArrayBuffer> {
  let data;
  try {
    data = toBinary(schema, message);
  } catch {
    throw new PlayMessageError('malformed');
  }
  if (data.length > limit) throw new PlayMessageError('too-large');
  return data;
}

function checkClient(complete: ClientMessage): void {
  const { message } = complete;
  switch (message.case) {
    case 'hello':
      return checkFeatures(message.value.features);
    case 'login':
      checkText('name', message.value.name, 1, MAXIMUM_NAME_BYTES);
      return checkText('password', message.value.password, 1, MAXIMUM_PASSWORD_BYTES);
    case 'resume':
      return checkRange('token bytes', message.value.token.length, TOKEN_BYTES, TOKEN_BYTES);
    case 'steps':
      return checkSteps(message.value);
    case 'useExit':
      return checkUseExit(message.value);
    case 'corrections':
      return checkCorrections(message.value);
    case 'register':
      checkText('invite', message.value.invite, 1, MAXIMUM_INVITE_BYTES);
      checkText('name', message.value.name, 1, MAXIMUM_NAME_BYTES);
      return checkText('password', message.value.password, 1, MAXIMUM_PASSWORD_BYTES);
    case 'makeCharacter':
      checkNumber('request', message.value.request);
      checkText('name', message.value.name, 1, MAXIMUM_NAME_BYTES);
      checkNumber('look', message.value.look);
      return checkChoices(message.value.choices);
    case 'nameCharacter':
      checkNumber('request', message.value.request);
      checkNumber('character', message.value.character);
      return checkText('name', message.value.name, 1, MAXIMUM_NAME_BYTES);
    case 'enter':
      checkNumber('request', message.value.request);
      return checkNumber('character', message.value.character);
    case 'leave':
    case 'stay':
      return checkNumber('request', message.value.request);
    default:
      checkItemRequest(complete);
      checkFightRequest(complete);
      checkTalkRequest(complete);
      return checkRestRequest(complete);
  }
}

function checkServer({ message }: ServerMessage): void {
  switch (message.case) {
    case 'hello': {
      checkFeatures(message.value.features);
      const limits = message.value.limits;
      checkRange('max_message_bytes', limits?.maxMessageBytes ?? 0, MINIMUM_CLIENT_MESSAGE_BYTES, MAXIMUM_SERVER_MESSAGE_BYTES);
      checkRange('login_seconds', limits?.loginSeconds ?? 0, 1, MAXIMUM_SECONDS);
      checkRange('silence_seconds', limits?.silenceSeconds ?? 0, 1, MAXIMUM_SECONDS);
      return checkRange('resume_seconds', limits?.resumeSeconds ?? 0, 1, MAXIMUM_SECONDS);
    }
    case 'loggedIn':
      return checkRange('token bytes', message.value.token.length, TOKEN_BYTES, TOKEN_BYTES);
    case 'loginRefused':
      return checkRange('retry_seconds', message.value.retrySeconds, 0, MAXIMUM_SECONDS);
    case 'goodbye':
      return checkFeatures(message.value.missingFeatures);
    case 'arrived':
      return checkArrived(message.value);
    case 'place':
      return checkPlace(message.value);
    case 'pieces':
      return checkPieces(message.value);
    case 'sight':
      return checkSight(message.value);
    case 'positions':
      return checkPositions(message.value);
    case 'characters':
      return checkCharacters(message.value);
    case 'refused':
      checkNumber('request', message.value.request);
      return checkRange('retry_seconds', message.value.retrySeconds, 0, MAXIMUM_SECONDS);
    case 'leaving':
      checkNumber('request', message.value.request);
      return checkRange('seconds', message.value.seconds, 1, MAXIMUM_SECONDS);
    case 'done':
      return checkNumber('request', message.value.request);
    case 'inventory':
      return checkInventory(message.value);
    case 'contents':
      return checkContents(message.value);
    case 'closed':
      return checkNumber('thing', message.value.thing);
    case 'itemDetails':
      return checkItemDetails(message.value);
    case 'dyed':
      return checkDyed(message.value);
    case 'reading':
      return checkReading(message.value);
    case 'own':
      return checkOwn(message.value);
    case 'fight':
      return checkFight(message.value);
    case 'died':
      return checkDied(message.value);
    case 'speech':
      return checkSpeech(message.value);
    case 'line':
      return checkLine(message.value);
    case 'journal':
      return checkJournal(message.value);
    case 'trade':
      return checkTrade(message.value);
    case 'calendar':
      return checkCalendar(message.value);
    case 'weather':
      return checkWeather(message.value);
    case 'lightning':
      return checkLightning(message.value);
    case 'weatherCalled':
      return checkWeatherCalled(message.value);
  }
}

function checkFeatures(features: readonly Feature[] | readonly number[]): void {
  checkRange('features', features.length, 0, MAXIMUM_FEATURES);
}
