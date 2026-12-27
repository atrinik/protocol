// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

// Checks what a player has chosen for the look of a character, and what the server offers.
import { create, toBinary } from '@bufbuild/protobuf';
import { PlayMessageError, checkNumber, checkRange } from './check.ts';
import { CharactersSchema, Service_Kind } from './gen/atrinik/play/v1alpha1/play_pb.ts';
import type { PeopleChoices, Service } from './gen/atrinik/play/v1alpha1/play_pb.ts';

/** How many pairs of an option and a value a look can have. */
export const MAXIMUM_CHOICES = 64;
/** Limits the numbers of these pairs, as they are written. */
export const MAXIMUM_CHOICE_BYTES = 256;
/** The largest number in choices. Above MAXIMUM_OFFERED_CHOICE they are colours, with COLOUR_IS_SET. */
export const MAXIMUM_CHOICE = 0x01ffffff;
export const MAXIMUM_OFFERED_CHOICE = 0x00ffffff;
/** Limits `Characters.offers`. */
export const MAXIMUM_PEOPLES = 16;
/** These two are for one people, the second for all its options together. */
export const MAXIMUM_OPTIONS = 64;
export const MAXIMUM_OFFERED_VALUES = 1024;
/** Limits `Characters.offers` as it is written, so that the list of characters always fits into one message. */
export const MAXIMUM_OFFERS_BYTES = 16 << 10;

/** Whether a look may have these choices: option, value, option, value and so on. */
export function areChoices(choices: readonly number[]): boolean {
  try {
    checkChoices(choices);
    return true;
  } catch {
    return false;
  }
}

export function checkChoices(choices: readonly number[]): void {
  if (choices.length % 2 !== 0) throw invalid('a choice has no value');
  checkRange('choices', choices.length / 2, 0, MAXIMUM_CHOICES);
  let [size, before] = [0, 0];
  choices.forEach((number, index) => {
    if (!isUpTo(number, MAXIMUM_CHOICE)) throw invalid('a number in choices is too high');
    size += number < 0x80 ? 1 : number < 0x4000 ? 2 : number < 0x200000 ? 3 : 4;
    if (index % 2 === 0) {
      if (number <= before) throw invalid('the options of choices must be 1 or more and rise');
      before = number;
    }
  });
  checkRange('bytes of choices', size, 0, MAXIMUM_CHOICE_BYTES);
}

/** Checks the people of a figure or look, and its choices. */
export function checkPeople(people: number, choices: readonly number[]): void {
  if (!isUpTo(people, MAXIMUM_OFFERED_CHOICE)) throw invalid('people is too high');
  if (people === 0 && choices.length > 0) throw invalid('there are choices and no people');
  checkChoices(choices);
}

export function checkCharactersOffers(offers: PeopleChoices[]): void {
  checkRange('offers', offers.length, 0, MAXIMUM_PEOPLES);
  if (new Set(offers.map(({ people }) => people)).size < offers.length) throw invalid('a people is there twice');
  offers.forEach(checkPeopleChoices);
  checkRange('bytes of offers', toBinary(CharactersSchema, create(CharactersSchema, { offers })).length, 0, MAXIMUM_OFFERS_BYTES);
}

function checkPeopleChoices({ people, options }: PeopleChoices): void {
  checkNumber('people', people);
  checkPeople(people, []);
  checkRange('options', options.length, 1, MAXIMUM_OPTIONS);
  if (new Set(options.map(({ option }) => option)).size < options.length) throw invalid('an option is there twice');
  checkRange('offered values', options.reduce((sum, { values }) => sum + values.length, 0), 0, MAXIMUM_OFFERED_VALUES);
  for (const { option, values, anyColour } of options) {
    if (option === 0 || !isUpTo(option, MAXIMUM_CHOICE)) throw invalid('an option must not have this number');
    if (values.length === 0 && !anyColour) throw invalid('an option offers nothing');
    if (values.some((value) => !isUpTo(value, MAXIMUM_OFFERED_CHOICE))) throw invalid('an offered value is too high');
    if (new Set(values).size < values.length) throw invalid('a value is offered twice');
  }
}

/** Checks what a service offers for a look. */
export function checkServiceOffers({ kind, offers }: Service): void {
  if (offers) return checkPeopleChoices(offers);
  if (kind === Service_Kind.LOOK) throw invalid('a service for looks offers nothing');
}

/** Also false for what cannot be written at all, such as -1. */
function isUpTo(number: number, most: number): boolean {
  return Number.isInteger(number) && number >= 0 && number <= most;
}

function invalid(why: string): PlayMessageError {
  return new PlayMessageError('invalid', why);
}
