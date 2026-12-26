// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play

import (
	"fmt"

	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
)

// The bounds of the rule for walking, in tiles.
const (
	MinimumBodyRadius = 1.0 / 16
	MaximumBodyRadius = 0.9
	MaximumSpeed      = 8.0
)

func checkSteps(steps *playv1alpha1.Steps) error {
	count := len(steps.GetSteps())
	if err := checkRange("steps", count, 1, MaximumSteps); err != nil {
		return err
	}
	if uint64(steps.GetLast()) < uint64(count) {
		return invalid("last must be at least the number of steps")
	}
	for _, step := range steps.GetSteps() {
		if err := first(
			checkRange("step x", int(step.GetX()), -MaximumDirection, MaximumDirection),
			checkRange("step y", int(step.GetY()), -MaximumDirection, MaximumDirection),
		); err != nil {
			return err
		}
	}
	return nil
}

func checkUseExit(use *playv1alpha1.UseExit) error {
	return first(
		checkNumber("arrival", use.GetArrival()),
		checkTile("exit x", use.GetX()),
		checkTile("exit y", use.GetY()),
	)
}

func checkCorrections(corrections *playv1alpha1.Corrections) error {
	total := uint64(0) // Four large numbers must not start again from 0.
	for _, count := range []uint32{corrections.GetTiny(), corrections.GetSmall(), corrections.GetLarge(), corrections.GetHuge()} {
		total += uint64(count)
	}
	return checkRange("corrections", int(min(total, MaximumCorrections+1)), 1, MaximumCorrections)
}

func checkArrived(arrived *playv1alpha1.Arrived) error {
	walking := arrived.GetWalking()
	return first(
		checkNumber("arrival", arrived.GetArrival()),
		checkRange("plane bytes", len(arrived.GetPlane()), 1, MaximumTextBytes),
		checkRange("chunk_tiles", int(arrived.GetChunkTiles()), 1, 255),
		checkNumber("own_id", arrived.GetOwnId()),
		checkSelf(arrived.GetSelf()),
		checkReal("radius", walking.GetRadius() >= MinimumBodyRadius && walking.GetRadius() <= MaximumBodyRadius),
		checkSpeed(walking.GetSpeed()),
		checkRange("thing_radius", int(walking.GetThingRadius()), 0, UnitsPerTile/2),
	)
}

func checkSpeed(speed float64) error {
	return checkReal("speed", speed > 0 && speed <= MaximumSpeed)
}

func checkSelf(self *playv1alpha1.Self) error {
	if self == nil {
		return invalid("self is missing")
	}
	return checkPosition(self.GetPosition())
}

func checkPieces(pieces *playv1alpha1.Pieces) error {
	if err := checkRange("chunks", len(pieces.GetChunks()), 1, MaximumChunks); err != nil {
		return err
	}
	for _, chunk := range pieces.GetChunks() {
		if err := first(
			checkTile("chunk x", chunk.GetX()),
			checkTile("chunk y", chunk.GetY()),
			checkRange("pieces of a chunk", len(chunk.GetNames()), 0, MaximumChunkPieces),
		); err != nil {
			return err
		}
		for _, name := range chunk.GetNames() {
			if err := checkRange("piece name bytes", len(name), PieceNameBytes, PieceNameBytes); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkSight(sight *playv1alpha1.Sight) error {
	if err := first(
		checkRange("things", len(sight.GetThings()), 0, MaximumThings),
		checkRange("gone", len(sight.GetGone()), 0, MaximumGone),
		checkRange("tiles", len(sight.GetTiles()), 0, MaximumTiles),
		checkMoved(sight.GetMoved()),
		checkSpeedChange(sight.GetSpeed()),
		checkRange("health", len(sight.GetHealth()), 0, MaximumThings),
		checkNewFigures(sight.GetFigures()),
		checkNewConditions(sight.GetConditions()),
		checkNewSitting(sight.GetSitting()),
	); err != nil {
		return err
	}
	for _, thing := range sight.GetThings() {
		if err := first(
			checkNumber("id", thing.GetId()),
			checkPosition(thing.GetPosition()),
			checkFacing(thing.GetFacing()),
			checkText("image", thing.GetImage()),
			checkText("animation", thing.GetAnimation()),
			checkText("name", thing.GetName()),
			checkThingInFight(thing),
			checkFigure(thing.GetFigure()),
			checkConditions(thing.GetConditions()),
			checkSitting(thing.GetSitting()),
		); err != nil {
			return err
		}
	}
	for _, health := range sight.GetHealth() {
		if err := first(checkNumber("id", health.GetId()), checkHealth(health.GetPercent(), HealthStepPercent)); err != nil {
			return err
		}
	}
	for _, id := range sight.GetGone() {
		if err := checkNumber("gone", id); err != nil {
			return err
		}
	}
	for _, tile := range sight.GetTiles() {
		if err := first(
			checkTile("tile x", tile.GetX()),
			checkTile("tile y", tile.GetY()),
			checkText("image", tile.GetImage()),
		); err != nil {
			return err
		}
	}
	return nil
}

func checkPositions(positions *playv1alpha1.Positions) error {
	if err := first(checkNumber("arrival", positions.GetArrival()), checkMoved(positions.GetMoved())); err != nil {
		return err
	}
	if positions.GetSelf() == nil {
		return nil // The player has not moved.
	}
	return checkSelf(positions.GetSelf())
}

func checkMoved(moved []*playv1alpha1.Moved) error {
	if err := checkRange("moved", len(moved), 0, MaximumThings); err != nil {
		return err
	}
	for _, one := range moved {
		if err := first(checkNumber("id", one.GetId()), checkPosition(one.GetPosition()), checkFacing(one.GetFacing())); err != nil {
			return err
		}
	}
	return nil
}

func checkPosition(position *playv1alpha1.Position) error {
	if position == nil {
		return invalid("position is missing")
	}
	return nil // Every number is a place.
}

func checkFacing(facing uint32) error { return checkRange("facing", int(facing), 0, 255) }

func checkText(what, text string) error {
	return checkRange(what+" bytes", len(text), 0, MaximumTextBytes)
}

func checkTile(what string, tile int32) error {
	return checkRange(what, int(tile), -MaximumTile-1, MaximumTile)
}

// checkNumber checks what counts from 1.
func checkNumber(what string, number uint32) error {
	if number == 0 {
		return invalid(what + " must not be 0")
	}
	return nil
}

func checkReal(what string, good bool) error {
	if !good {
		return invalid(what + " is outside its bounds")
	}
	return nil
}

func invalid(why string) error { return fmt.Errorf("%w: %s", ErrInvalid, why) }

func first(problems ...error) error {
	for _, problem := range problems {
		if problem != nil {
			return problem
		}
	}
	return nil
}
