// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play

import (
	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
)

const (
	MaximumSpeechParts = 64
	// MaximumSpeechBytes limits the texts of all parts of a speech together.
	MaximumSpeechBytes = 4096
	MaximumAnswers     = 16
	MaximumAnswerBytes = 256
	MaximumTypedBytes  = 128
	// MaximumQuests limits the lists of quests and of their parts in one
	// message. The journal comes in as many messages as it needs.
	MaximumQuests = 64
	// MaximumOffers limits the offers in one message, in the same way.
	MaximumOffers = 256
	MaximumPrices = 1024
	MaximumCosts  = 16
	// These two keep the sum of a purchase within 64 bits.
	MaximumAccepted = 65535
	MaximumPrice    = 1<<48 - 1
)

// checkTalkRequest checks what the browser asks for in a talk or a trade.
func checkTalkRequest(message *playv1alpha1.ClientMessage) error {
	switch kind := message.GetMessage().(type) {
	case *playv1alpha1.ClientMessage_Talk:
		return first(checkNumber("request", kind.Talk.GetRequest()), checkNumber("thing", kind.Talk.GetThing()))
	case *playv1alpha1.ClientMessage_Answer:
		if err := first(checkNumber("request", kind.Answer.GetRequest()), checkNumber("speech", kind.Answer.GetSpeech())); err != nil {
			return err
		}
		if typed, ok := kind.Answer.GetWhat().(*playv1alpha1.Answer_Typed); ok {
			return checkRange("typed bytes", len(typed.Typed), 1, MaximumTypedBytes)
		}
		return checkNumber("answer", kind.Answer.GetAnswer())
	case *playv1alpha1.ClientMessage_EndTalk:
		return checkNumber("request", kind.EndTalk.GetRequest())
	case *playv1alpha1.ClientMessage_Accept:
		return first(
			checkNumber("request", kind.Accept.GetRequest()),
			checkNumber("offer", kind.Accept.GetOffer()),
			checkRange("count", int(kind.Accept.GetCount()), 1, MaximumAccepted),
			checkPrice(kind.Accept.GetPrice()),
			checkChoices(kind.Accept.GetChoices()),
		)
	case *playv1alpha1.ClientMessage_Sell:
		return first(
			checkNumber("request", kind.Sell.GetRequest()),
			checkNumber("thing", kind.Sell.GetThing()),
			checkNumber("item", kind.Sell.GetItem()),
			checkPrice(kind.Sell.GetPrice()),
		)
	case *playv1alpha1.ClientMessage_EndTrade:
		return checkNumber("request", kind.EndTrade.GetRequest())
	}
	return nil
}

func checkSpeech(speech *playv1alpha1.Speech) error {
	if err := first(
		checkNumber("number", speech.GetNumber()),
		checkNumber("thing", speech.GetThing()),
		checkText("title", speech.GetTitle()),
		checkRange("parts", len(speech.GetParts()), 0, MaximumSpeechParts),
		checkRange("answers", len(speech.GetAnswers()), 0, MaximumAnswers),
	); err != nil {
		return err
	}
	length := 0
	for _, part := range speech.GetParts() {
		length += len(part.GetText())
		if err := checkText("color", part.GetColor()); err != nil {
			return err
		}
		if part.GetItem() != nil {
			if err := checkItem(part.GetItem()); err != nil {
				return err
			}
		}
	}
	if err := checkRange("bytes of all parts", length, 0, MaximumSpeechBytes); err != nil {
		return err
	}
	for _, answer := range speech.GetAnswers() {
		if err := first(
			checkNumber("answer", answer.GetNumber()),
			checkRange("answer bytes", len(answer.GetText()), 1, MaximumAnswerBytes),
		); err != nil {
			return err
		}
	}
	return nil
}

func checkLine(line *playv1alpha1.Line) error {
	return first(
		checkText("name", line.GetName()),
		checkRange("text bytes", len(line.GetText()), 1, MaximumLongTextBytes),
		checkText("color", line.GetColor()),
		checkText("help", line.GetHelp()),
		checkRange("seconds", int(line.GetSeconds()), 0, MaximumSeconds),
	)
}

func checkJournal(journal *playv1alpha1.Journal) error {
	if err := first(
		checkRange("quests", len(journal.GetQuests()), 0, MaximumQuests),
		checkRange("parts", len(journal.GetParts()), 0, MaximumQuests),
		checkGone(journal.GetQuestsGone()),
	); err != nil {
		return err
	}
	for _, quest := range journal.GetQuests() {
		if err := first(
			checkNumber("quest", quest.GetId()),
			checkText("name", quest.GetName()),
			checkQuestState(quest.GetState()),
		); err != nil {
			return err
		}
	}
	for _, part := range journal.GetParts() {
		if err := first(
			checkNumber("part", part.GetId()),
			checkNumber("quest", part.GetQuest()),
			checkText("name", part.GetName()),
			checkLongText("text", part.GetText()),
			checkQuestState(part.GetState()),
		); err != nil {
			return err
		}
		if need := part.GetNeed(); need != nil {
			if err := first(
				checkText("name", need.GetName()),
				checkText("image", need.GetImage()),
				checkNumber("count", need.GetCount()),
			); err != nil {
				return err
			}
			if need.GetHave() > need.GetCount() {
				return invalid("have must not be more than count")
			}
		}
	}
	return nil
}

func checkQuestState(state playv1alpha1.QuestState) error {
	if state == playv1alpha1.QuestState_QUEST_STATE_UNSPECIFIED {
		return invalid("a quest or part without a state must not be told")
	}
	return nil
}

func checkTrade(trade *playv1alpha1.Trade) error {
	if err := first(
		checkNumber("thing", trade.GetThing()),
		checkText("title", trade.GetTitle()),
		checkRange("offers", len(trade.GetOffers()), 0, MaximumOffers),
		checkGone(trade.GetOffersGone()),
		checkRange("prices", len(trade.GetPrices()), 0, MaximumPrices),
		checkGone(trade.GetPricesGone()),
	); err != nil {
		return err
	}
	for _, offer := range trade.GetOffers() {
		if err := checkOffer(offer); err != nil {
			return err
		}
	}
	for _, price := range trade.GetPrices() {
		if err := first(checkNumber("item", price.GetItem()), checkPrice(price.GetPrice())); err != nil {
			return err
		}
	}
	return nil
}

func checkOffer(offer *playv1alpha1.Offer) error {
	if err := first(checkNumber("offer", offer.GetId()), checkPrice(offer.GetPrice()), checkRange("costs", len(offer.GetCosts()), 0, MaximumCosts)); err != nil {
		return err
	}
	for _, cost := range offer.GetCosts() {
		if err := checkItem(cost); err != nil {
			return err
		}
	}
	switch gets := offer.GetGets().(type) {
	case *playv1alpha1.Offer_Item:
		return checkItem(gets.Item)
	case *playv1alpha1.Offer_Spell:
		return checkSpell(gets.Spell)
	case *playv1alpha1.Offer_Service:
		return first(
			checkText("name", gets.Service.GetName()),
			checkLongText("description", gets.Service.GetDescription()),
			checkText("image", gets.Service.GetImage()),
			checkServiceOffers(gets.Service),
		)
	}
	return invalid("an offer gives nothing")
}

func checkPrice(price uint64) error {
	if price > MaximumPrice {
		return invalid("price is too high")
	}
	return nil
}

func checkGone(gone []uint32) error {
	if err := checkRange("gone", len(gone), 0, MaximumGone); err != nil {
		return err
	}
	for _, id := range gone {
		if err := checkNumber("gone", id); err != nil {
			return err
		}
	}
	return nil
}

func checkLongText(what, text string) error {
	return checkRange(what+" bytes", len(text), 0, MaximumLongTextBytes)
}
