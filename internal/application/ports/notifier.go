package ports

import (
	"errors"

	"github.com/dappnode/validator-tracker/internal/application/domain"
)

// ErrNotifierUnreachable is returned when a notification did not reach the notifier, so it is safe to send it again.
// After any other error the notifier may have sent it to the user already.
var ErrNotifierUnreachable = errors.New("notifier unreachable")

type NotifierPort interface {
	SendValidatorLivenessNot(validators []domain.ValidatorIndex, epoch domain.Epoch, live bool) error
	SendValidatorsSlashedNot(validators []domain.ValidatorIndex, epoch domain.Epoch) error
	SendBlockProposalNot(validators []domain.ValidatorIndex, epoch domain.Epoch, proposed bool) error
	SendDutiesUnknownNot(reason string) error
	SendDutiesKnownNot() error
}
