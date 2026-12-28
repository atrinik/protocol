// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play

import (
	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
)

const (
	// MaximumOwn limits the lists of skills, effects and spells in one message.
	// The state comes in as many messages as it needs.
	MaximumOwn        = 64
	MaximumQuickSlots = 32
	// MaximumFights limits each list of what happened in one message.
	MaximumFights = 256
	// MaximumShotTicks is ten seconds.
	MaximumShotTicks = 200
	// HealthStepPercent is how exactly the health of others is told.
	HealthStepPercent = 5
)

// checkFightRequest checks what the browser asks to do in a fight.
func checkFightRequest(message *playv1alpha1.ClientMessage) error {
	switch kind := message.GetMessage().(type) {
	case *playv1alpha1.ClientMessage_Target:
		return checkNumber("request", kind.Target.GetRequest())
	case *playv1alpha1.ClientMessage_Shoot:
		if err := checkNumber("request", kind.Shoot.GetRequest()); err != nil {
			return err
		}
		switch at := kind.Shoot.GetAt().(type) {
		case *playv1alpha1.Shoot_Thing:
			return checkNumber("thing", at.Thing)
		case *playv1alpha1.Shoot_Direction:
			return checkFacing(at.Direction)
		}
	case *playv1alpha1.ClientMessage_Cast:
		if err := first(checkNumber("request", kind.Cast.GetRequest()), checkNumber("spell", kind.Cast.GetSpell())); err != nil {
			return err
		}
		switch at := kind.Cast.GetAt().(type) {
		case *playv1alpha1.Cast_Thing:
			return checkNumber("thing", at.Thing)
		case *playv1alpha1.Cast_Direction:
			return checkFacing(at.Direction)
		}
	case *playv1alpha1.ClientMessage_SetQuickSlot:
		if err := first(checkNumber("request", kind.SetQuickSlot.GetRequest()), checkSlot(kind.SetQuickSlot.GetSlot())); err != nil {
			return err
		}
		switch what := kind.SetQuickSlot.GetWhat().(type) {
		case *playv1alpha1.SetQuickSlot_Item:
			return checkNumber("item", what.Item)
		case *playv1alpha1.SetQuickSlot_Spell:
			return checkNumber("spell", what.Spell)
		}
	}
	return nil
}

func checkOwn(own *playv1alpha1.Own) error {
	if err := first(
		checkRange("skills", len(own.GetSkills()), 0, MaximumOwn),
		checkRange("effects", len(own.GetEffects()), 0, MaximumOwn),
		checkRange("effects_gone", len(own.GetEffectsGone()), 0, MaximumGone),
		checkRange("spells", len(own.GetSpells()), 0, MaximumOwn),
		checkRange("spells_gone", len(own.GetSpellsGone()), 0, MaximumGone),
		checkRange("quick_slots", len(own.GetQuickSlots()), 0, MaximumQuickSlots),
		checkFacts(own.GetFacts()),
		checkCold(own.GetCold()),
	); err != nil {
		return err
	}
	if own.GetVitals() != nil && own.GetVitals().GetMaxHealth() == 0 {
		return invalid("max_health must not be 0")
	}
	if own.GetProgress() != nil {
		if err := checkProgress(own.GetProgress()); err != nil {
			return err
		}
	}
	for _, skill := range own.GetSkills() {
		if err := first(
			checkNumber("skill", skill.GetId()),
			checkText("name", skill.GetName()),
			checkText("image", skill.GetImage()),
			checkProgress(skill.GetProgress()),
		); err != nil {
			return err
		}
	}
	for _, effect := range own.GetEffects() {
		if err := first(
			checkNumber("effect", effect.GetId()),
			checkText("name", effect.GetName()),
			checkLongText("description", effect.GetDescription()),
			checkText("image", effect.GetImage()),
		); err != nil {
			return err
		}
	}
	for _, spell := range own.GetSpells() {
		if err := checkSpell(spell); err != nil {
			return err
		}
	}
	for _, gone := range [][]uint32{own.GetEffectsGone(), own.GetSpellsGone()} {
		for _, id := range gone {
			if err := checkNumber("gone", id); err != nil {
				return err
			}
		}
	}
	for _, slot := range own.GetQuickSlots() {
		if err := checkQuickSlot(slot); err != nil {
			return err
		}
	}
	return nil
}

func checkSpell(spell *playv1alpha1.Spell) error {
	return first(
		checkNumber("spell", spell.GetId()),
		checkText("name", spell.GetName()),
		checkLongText("description", spell.GetDescription()),
		checkText("image", spell.GetImage()),
	)
}

// checkProgress also refuses one that is missing.
func checkProgress(progress *playv1alpha1.Progress) error {
	return checkNumber("level", progress.GetLevel())
}

func checkQuickSlot(slot *playv1alpha1.QuickSlot) error {
	if err := first(checkSlot(slot.GetSlot()), checkText("name", slot.GetName()), checkText("image", slot.GetImage())); err != nil {
		return err
	}
	switch what := slot.GetWhat().(type) {
	case *playv1alpha1.QuickSlot_Item:
		return checkNumber("item", what.Item)
	case *playv1alpha1.QuickSlot_Spell:
		return checkNumber("spell", what.Spell)
	}
	return nil
}

func checkSlot(slot uint32) error { return checkRange("slot", int(slot), 1, MaximumQuickSlots) }

func checkFight(fight *playv1alpha1.Fight) error {
	if err := first(
		checkRange("hits", len(fight.GetHits()), 0, MaximumFights),
		checkRange("acts", len(fight.GetActs()), 0, MaximumFights),
		checkRange("shots", len(fight.GetShots()), 0, MaximumFights),
	); err != nil {
		return err
	}
	for _, hit := range fight.GetHits() {
		if err := first(checkNumber("on", hit.GetOn()), checkText("damage", hit.GetDamage())); err != nil {
			return err
		}
	}
	for _, act := range fight.GetActs() {
		least := 0 // A kind of later may have some too.
		if act.GetKind() == playv1alpha1.Act_KIND_DRAW {
			least = 1
		}
		if err := first(checkNumber("thing", act.GetThing()), checkText("animation", act.GetAnimation()), checkRange("ticks", int(act.GetTicks()), least, MaximumShotTicks)); err != nil {
			return err
		}
	}
	for _, shot := range fight.GetShots() {
		if err := first(
			checkPosition(shot.GetFrom()),
			checkPosition(shot.GetTo()),
			checkRange("ticks", int(shot.GetTicks()), 1, MaximumShotTicks),
			checkText("image", shot.GetImage()),
			checkText("animation", shot.GetAnimation()),
		); err != nil {
			return err
		}
	}
	return nil
}

// checkThingInFight keeps a server from telling the exact health of others, or
// how strong another player is.
func checkThingInFight(thing *playv1alpha1.Thing) error {
	if thing.GetDanger() != 0 && thing.GetKind() != playv1alpha1.Thing_KIND_CREATURE {
		return invalid("only a creature has a danger")
	}
	return checkHealth(thing.GetHealthPercent(), 0)
}

func checkHealth(percent, minimum uint32) error {
	if percent%HealthStepPercent != 0 {
		return invalid("health is told too exactly")
	}
	return checkRange("health percent", int(percent), int(minimum), 100)
}

func checkSpeedChange(change *playv1alpha1.SpeedChange) error {
	if change == nil {
		return nil
	}
	return first(checkNumber("from_step", change.GetFromStep()), checkSpeed(change.GetSpeed()))
}
