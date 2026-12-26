// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Checks the messages about sitting down.
import { PlayMessageError, checkNumber, checkRange } from './check.ts';
import type { ClientMessage, NewSitting, Sitting } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import { MAXIMUM_THINGS } from './world.ts';

/** How long sitting down may take: ten seconds. */
export const MAXIMUM_SIT_DOWN_TICKS = 200;

export function checkRestRequest({ message }: ClientMessage): void {
  if (message.case === 'sit') checkNumber('request', message.value.request);
}

/** Accepts undefined, which means standing. */
export function checkSitting(sitting: Sitting | undefined): void {
  if (!sitting) return;
  const { from, seated } = sitting;
  if (from === 0 || seated < from || seated - from > MAXIMUM_SIT_DOWN_TICKS) {
    throw new PlayMessageError('invalid', 'nobody sits down in this time');
  }
}

export function checkNewSitting(changes: readonly NewSitting[]): void {
  checkRange('sitting', changes.length, 0, MAXIMUM_THINGS);
  for (const { id, sitting } of changes) {
    checkNumber('id', id);
    checkSitting(sitting);
  }
}
