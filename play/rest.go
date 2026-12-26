// Copyright 2026 The Atrinik Project
// SPDX-License-Identifier: MIT

package play

import (
	playv1alpha1 "github.com/atrinik/protocol/gen/go/atrinik/play/v1alpha1"
)

// MaximumSitDownTicks is how long sitting down may take: ten seconds.
const MaximumSitDownTicks = 200

func checkRestRequest(message *playv1alpha1.ClientMessage) error {
	if kind, ok := message.GetMessage().(*playv1alpha1.ClientMessage_Sit); ok {
		return checkNumber("request", kind.Sit.GetRequest())
	}
	return nil
}

// checkSitting accepts nil, which means standing.
func checkSitting(sitting *playv1alpha1.Sitting) error {
	if sitting == nil {
		return nil
	}
	if sitting.GetFrom() == 0 || sitting.GetSeated() < sitting.GetFrom() || sitting.GetSeated()-sitting.GetFrom() > MaximumSitDownTicks {
		return invalid("nobody sits down in this time")
	}
	return nil
}

func checkNewSitting(changes []*playv1alpha1.NewSitting) error {
	if err := checkRange("sitting", len(changes), 0, MaximumThings); err != nil {
		return err
	}
	for _, one := range changes {
		if err := first(checkNumber("id", one.GetId()), checkSitting(one.GetSitting())); err != nil {
			return err
		}
	}
	return nil
}
