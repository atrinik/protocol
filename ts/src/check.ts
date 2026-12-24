// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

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

export function checkRange(what: string, value: number, minimum: number, maximum: number): void {
  if (value < minimum || value > maximum) {
    throw new PlayMessageError('invalid', `${what} must be ${minimum} to ${maximum}`);
  }
}

/** Checks what counts from 1. */
export function checkNumber(what: string, number: number): void {
  if (number === 0) throw new PlayMessageError('invalid', `${what} must not be 0`);
}

/** Checks how many bytes of UTF-8 a text has. */
export function checkText(what: string, text: string, minimum: number, maximum: number): void {
  // Half a surrogate pair would be sent as another character.
  if (!text.isWellFormed()) throw new PlayMessageError('malformed');
  checkRange(`${what} bytes`, new TextEncoder().encode(text).length, minimum, maximum);
}
