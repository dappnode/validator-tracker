package services

import "github.com/dappnode/validator-tracker/internal/application/domain"

// missedChecksToNotify is how many checks in a row a validator must miss to be reported while other validators are
// already offline. A single missed attestation is common with many validators and must not send a notification.
const missedChecksToNotify = 3

// setOfflineNotified records validators that were just reported as offline
func (a *DutiesChecker) setOfflineNotified(epoch domain.Epoch, offline []domain.ValidatorIndex) {
	a.lastLivenessEpoch = epoch
	a.missedChecks = make(map[domain.ValidatorIndex]int, len(offline))
	for _, index := range offline {
		a.missedChecks[index] = missedChecksToNotify
	}
}

// getNewOffline counts the missed checks of the offline validators and returns the ones to report now.
// Each validator is returned once until it is seen again.
func (a *DutiesChecker) getNewOffline(epoch domain.Epoch, offline []domain.ValidatorIndex) []domain.ValidatorIndex {
	// The same epoch is checked again after an error
	if epoch == a.lastLivenessEpoch {
		return nil
	}
	a.lastLivenessEpoch = epoch

	var newOffline []domain.ValidatorIndex
	missedChecks := make(map[domain.ValidatorIndex]int, len(offline))
	for _, index := range offline {
		missedChecks[index] = a.missedChecks[index] + 1
		if missedChecks[index] == missedChecksToNotify {
			newOffline = append(newOffline, index)
		}
	}
	a.missedChecks = missedChecks
	return newOffline
}
