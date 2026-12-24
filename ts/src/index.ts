// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Reads, checks and writes the messages between a browser and the Atrinik
// server. spec/play.md describes them. Nothing here knows about connections or
// about the order in which messages may come.
import { create, fromBinary, toBinary } from '@bufbuild/protobuf';
import type { DescMessage, MessageInitShape, MessageShape } from '@bufbuild/protobuf';
import { ClientMessageSchema, ServerMessageSchema } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import type { ClientMessage, Feature, ServerMessage } from './gen/atrinik/play/v1alpha1/play_pb.ts';

export * from './gen/atrinik/play/v1alpha1/play_pb.ts';

/** The smallest limit a server may set for messages from the browser, and the limit until its hello has arrived. */
export const MINIMUM_CLIENT_MESSAGE_BYTES = 4 << 10;
/** Limits every message from the server. */
export const MAXIMUM_SERVER_MESSAGE_BYTES = 64 << 10;
export const MAXIMUM_FEATURES = 64;
export const MAXIMUM_NAME_BYTES = 64;
export const MAXIMUM_PASSWORD_BYTES = 256;
export const TOKEN_BYTES = 32;
export const MAXIMUM_SECONDS = 3600;

/**
 * - `too-large`: more bytes than allowed
 * - `malformed`: the bytes are not a message
 * - `invalid`: a value in the message is not allowed
 * - `unknown`: a message to be sent has no known member
 */
export type PlayMessageProblem = 'too-large' | 'malformed' | 'invalid' | 'unknown';

/** Never contains anything from the message. */
export class PlayMessageError extends Error {
  readonly problem: PlayMessageProblem;

  constructor(problem: PlayMessageProblem, detail = '') {
    super(`play message is ${problem}${detail && `: ${detail}`}`);
    this.name = 'PlayMessageError';
    this.problem = problem;
  }
}

/**
 * Reads a message from a server. If `message.case` is undefined, the message is
 * of a kind this version does not know, and must be ignored.
 */
export function decodeServer(data: Uint8Array): ServerMessage {
  const message = decode(ServerMessageSchema, data, MAXIMUM_SERVER_MESSAGE_BYTES);
  checkServer(message);
  return message;
}

/** Reads a message from a browser, by the same rules. */
export function decodeClient(data: Uint8Array, limit = MINIMUM_CLIENT_MESSAGE_BYTES): ClientMessage {
  const message = decode(ClientMessageSchema, data, limit);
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
  if (complete.message.case === 'login') {
    // Half a surrogate pair would be sent as another character.
    const { name, password } = complete.message.value;
    if (!name.isWellFormed() || !password.isWellFormed()) throw new PlayMessageError('malformed');
  }
  return encode(ClientMessageSchema, complete, limit);
}

/** Checks and writes a message from a server. */
export function encodeServer(message: MessageInitShape<typeof ServerMessageSchema>): Uint8Array<ArrayBuffer> {
  const complete = create(ServerMessageSchema, message);
  if (complete.message.case === undefined) throw new PlayMessageError('unknown');
  checkServer(complete);
  return encode(ServerMessageSchema, complete, MAXIMUM_SERVER_MESSAGE_BYTES);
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

function checkClient({ message }: ClientMessage): void {
  switch (message.case) {
    case 'hello':
      return checkFeatures(message.value.features);
    case 'login':
      checkRange('name bytes', utf8Length(message.value.name), 1, MAXIMUM_NAME_BYTES);
      return checkRange('password bytes', utf8Length(message.value.password), 1, MAXIMUM_PASSWORD_BYTES);
    case 'resume':
      return checkRange('token bytes', message.value.token.length, TOKEN_BYTES, TOKEN_BYTES);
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
  }
}

function checkFeatures(features: readonly Feature[] | readonly number[]): void {
  checkRange('features', features.length, 0, MAXIMUM_FEATURES);
}

function checkRange(what: string, value: number, minimum: number, maximum: number): void {
  if (value < minimum || value > maximum) {
    throw new PlayMessageError('invalid', `${what} must be ${minimum} to ${maximum}`);
  }
}

function utf8Length(text: string): number {
  return new TextEncoder().encode(text).length;
}
