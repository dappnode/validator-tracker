package services

import (
	"context"
	"errors"
	"time"

	"github.com/dappnode/validator-tracker/internal/application/domain"
	"github.com/dappnode/validator-tracker/internal/application/ports"
	"github.com/dappnode/validator-tracker/internal/logger"
)

// maxSlotsBehind is how far the head of the beacon node may be behind the current slot. Some beacon nodes do not
// report that they are syncing when their head stops, for example because the execution client is down.
const maxSlotsBehind = 32

var (
	errJustifiedEpoch = errors.New("justified epoch not available")
	errValidatorList  = errors.New("list of validators not available")
)

// dutiesUnknownReason returns why the duties cannot be checked, or an empty string if they can.
// checkErr is the result of the last duties check.
func (a *DutiesChecker) dutiesUnknownReason(ctx context.Context, checkErr error) string {
	status, err := a.Beacon.GetSyncStatus(ctx)
	switch {
	case err != nil || errors.Is(checkErr, errJustifiedEpoch):
		return "the beacon node does not answer"
	case status.IsSyncing || status.SlotsBehind > maxSlotsBehind:
		return "the beacon node is not synced"
	case status.IsOptimistic:
		return "the execution client is not synced"
	case errors.Is(checkErr, errValidatorList):
		return "the list of validators cannot be read from the Staking Brain"
	}
	return ""
}

// reportDutiesUnknown sends one notification when the duties could not be checked for domain.DutiesUnknownDelay,
// and one when they can be checked again. An empty reason means that they can be checked.
func (a *DutiesChecker) reportDutiesUnknown(ctx context.Context, now time.Time, reason string) {
	if reason == "" {
		a.dutiesUnknownSince = time.Time{}
		if a.dutiesUnknownNotified {
			a.dutiesUnknownNotified = !a.sendDutiesKnown(ctx)
		}
		return
	}
	logger.Warn("Duties cannot be checked: %s", reason)

	// Without validators there are no duties. If the brain does not answer, its last answer counts.
	if pubkeys, err := a.Brain.GetValidatorPubkeys(); err == nil {
		a.noValidators = len(pubkeys) == 0
	}
	if a.noValidators {
		a.dutiesUnknownSince = time.Time{}
		return
	}

	if a.dutiesUnknownSince.IsZero() {
		a.dutiesUnknownSince = now
	}
	if !a.dutiesUnknownNotified && now.Sub(a.dutiesUnknownSince) >= domain.DutiesUnknownDelay {
		a.dutiesUnknownNotified = a.sendDutiesUnknown(ctx, reason)
	}
}

// sendDutiesUnknown returns false if the notification must be tried again in the next check.
func (a *DutiesChecker) sendDutiesUnknown(ctx context.Context, reason string) bool {
	notificationsEnabled, err := a.Dappmanager.GetNotificationsEnabled(ctx)
	if err != nil {
		logger.Warn("Error fetching notifications enabled, duties unknown notification will be retried: %v", err)
		return false
	}
	if !notificationsEnabled[domain.Notifications.Liveness] {
		return false
	}
	if err := a.Notifier.SendDutiesUnknownNot(reason); err != nil {
		logger.Warn("Error sending duties unknown notification: %v", err)
		return !errors.Is(err, ports.ErrNotifierUnreachable)
	}
	return true
}

// sendDutiesKnown returns false if the notification must be tried again in the next check.
func (a *DutiesChecker) sendDutiesKnown(ctx context.Context) bool {
	notificationsEnabled, err := a.Dappmanager.GetNotificationsEnabled(ctx)
	if err != nil {
		logger.Warn("Error fetching notifications enabled, duties known notification will be retried: %v", err)
		return false
	}
	if !notificationsEnabled[domain.Notifications.Liveness] {
		return true
	}
	if err := a.Notifier.SendDutiesKnownNot(); err != nil {
		logger.Warn("Error sending duties known notification: %v", err)
		return !errors.Is(err, ports.ErrNotifierUnreachable)
	}
	return true
}
