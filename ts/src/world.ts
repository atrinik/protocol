// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Checks the messages about the world.
import { PlayMessageError, checkNumber, checkRange, checkText } from './check.ts';
import { checkConditions, checkFigure, checkNewConditions, checkNewFigures } from './figures.ts';
import { checkNewSitting, checkSitting } from './rest.ts';
import { Thing_Kind } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import type { Arrived, Corrections, Moved, Pieces, Place, Position, Positions, Self, Sight, Steps, UseExit } from './gen/atrinik/play/v1alpha1/play_pb.ts';

/** Limits Steps and Positions, which have to fit into a datagram. */
export const MAXIMUM_LATEST_BYTES = 1100;
export const MAXIMUM_STEPS = 8;
export const MAXIMUM_DIRECTION = 127;
/** One for each tick of a minute. */
export const MAXIMUM_CORRECTIONS = 1200;
export const MAXIMUM_CHUNKS = 1024;
export const MAXIMUM_CHUNK_PIECES = 32;
export const PIECE_NAME_BYTES = 16;
/** Limits each list of things in one message. */
export const MAXIMUM_THINGS = 256;
export const MAXIMUM_GONE = 1024;
export const MAXIMUM_TILES = 1024;
export const MAXIMUM_TEXT_BYTES = 128;
/** The length of a tile in a position. */
export const UNITS_PER_TILE = 1024;
/** The last tile of a plane that a position can reach. */
export const MAXIMUM_TILE = 2 ** 31 / UNITS_PER_TILE - 1;
/** The bounds of the rule for walking, in tiles. */
export const MINIMUM_BODY_RADIUS = 1 / 16;
export const MAXIMUM_BODY_RADIUS = 0.9;
export const MAXIMUM_SPEED = 8;
/** How exactly the health of others is told. */
export const HEALTH_STEP_PERCENT = 5;

export function checkSteps({ last, steps }: Steps): void {
  checkRange('steps', steps.length, 1, MAXIMUM_STEPS);
  if (last < steps.length) throw invalid('last must be at least the number of steps');
  for (const { x, y } of steps) {
    checkRange('step x', x, -MAXIMUM_DIRECTION, MAXIMUM_DIRECTION);
    checkRange('step y', y, -MAXIMUM_DIRECTION, MAXIMUM_DIRECTION);
  }
}

export function checkUseExit({ arrival, x, y }: UseExit): void {
  checkNumber('arrival', arrival);
  checkTile('exit x', x);
  checkTile('exit y', y);
}

export function checkCorrections({ tiny, small, large, huge }: Corrections): void {
  checkRange('corrections', tiny + small + large + huge, 1, MAXIMUM_CORRECTIONS);
}

export function checkArrived({ arrival, plane, chunkTiles, ownId, self, walking }: Arrived): void {
  checkNumber('arrival', arrival);
  checkText('plane', plane, 1, MAXIMUM_TEXT_BYTES);
  checkRange('chunk_tiles', chunkTiles, 1, 255);
  checkNumber('own_id', ownId);
  checkSelf(self);
  const { radius, speed, thingRadius } = walking ?? { radius: 0, speed: 0, thingRadius: 0 };
  // Written so that it refuses what is not a number.
  if (!(radius >= MINIMUM_BODY_RADIUS && radius <= MAXIMUM_BODY_RADIUS)) throw invalid('radius is outside its bounds');
  checkSpeed(speed);
  checkRange('thing_radius', thingRadius, 0, UNITS_PER_TILE / 2);
}

/** Written so that it refuses what is not a number. */
function checkSpeed(speed: number): void {
  if (!(speed > 0 && speed <= MAXIMUM_SPEED)) throw invalid('speed is outside its bounds');
}

export function checkPlace({ name, music }: Place): void {
  checkText('name', name, 0, MAXIMUM_TEXT_BYTES);
  checkText('music', music, 0, MAXIMUM_TEXT_BYTES);
}

export function checkPieces({ chunks }: Pieces): void {
  checkRange('chunks', chunks.length, 1, MAXIMUM_CHUNKS);
  for (const { x, y, names } of chunks) {
    checkTile('chunk x', x);
    checkTile('chunk y', y);
    checkRange('pieces of a chunk', names.length, 0, MAXIMUM_CHUNK_PIECES);
    for (const name of names) checkRange('piece name bytes', name.length, PIECE_NAME_BYTES, PIECE_NAME_BYTES);
  }
}

export function checkSight({ things, moved, gone, tiles, speed, health, figures, conditions, sitting }: Sight): void {
  checkRange('things', things.length, 0, MAXIMUM_THINGS);
  checkRange('gone', gone.length, 0, MAXIMUM_GONE);
  checkRange('tiles', tiles.length, 0, MAXIMUM_TILES);
  checkMoved(moved);
  if (speed) {
    checkNumber('from_step', speed.fromStep);
    checkSpeed(speed.speed);
  }
  checkRange('health', health.length, 0, MAXIMUM_THINGS);
  for (const { id, percent } of health) {
    checkNumber('id', id);
    checkHealth(percent, HEALTH_STEP_PERCENT);
  }
  checkNewFigures(figures);
  checkNewConditions(conditions);
  checkNewSitting(sitting);
  for (const { id, kind, position, facing, image, animation, name, healthPercent, danger, figure, conditions, sitting } of things) {
    checkNumber('id', id);
    checkPosition(position);
    checkFacing(facing);
    checkText('image', image, 0, MAXIMUM_TEXT_BYTES);
    checkText('animation', animation, 0, MAXIMUM_TEXT_BYTES);
    checkText('name', name, 0, MAXIMUM_TEXT_BYTES);
    // So a server cannot tell how strong another player is.
    if (danger !== 0 && kind !== Thing_Kind.CREATURE) throw invalid('only a creature has a danger');
    checkHealth(healthPercent, 0);
    if (figure) checkFigure(figure);
    checkConditions(conditions);
    checkSitting(sitting);
  }
  for (const id of gone) checkNumber('gone', id);
  for (const { x, y, image } of tiles) {
    checkTile('tile x', x);
    checkTile('tile y', y);
    checkText('image', image, 0, MAXIMUM_TEXT_BYTES);
  }
}

export function checkPositions({ arrival, self, moved }: Positions): void {
  checkNumber('arrival', arrival);
  checkMoved(moved);
  if (self) checkSelf(self); // Without it, the player has not moved.
}

function checkHealth(percent: number, minimum: number): void {
  if (percent % HEALTH_STEP_PERCENT !== 0) throw invalid('health is told too exactly');
  checkRange('health percent', percent, minimum, 100);
}

function checkSelf(self: Self | undefined): void {
  if (!self) throw invalid('self is missing');
  checkPosition(self.position);
}

function checkMoved(moved: readonly Moved[]): void {
  checkRange('moved', moved.length, 0, MAXIMUM_THINGS);
  for (const { id, position, facing } of moved) {
    checkNumber('id', id);
    checkPosition(position);
    checkFacing(facing);
  }
}

/** Every number in a position is a place. */
export function checkPosition(position: Position | undefined): void {
  if (!position) throw invalid('position is missing');
}

export function checkFacing(facing: number): void {
  checkRange('facing', facing, 0, 255);
}

export function checkTile(what: string, tile: number): void {
  checkRange(what, tile, -MAXIMUM_TILE - 1, MAXIMUM_TILE);
}

function invalid(why: string): PlayMessageError {
  return new PlayMessageError('invalid', why);
}
