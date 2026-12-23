package services

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/dappnode/validator-tracker/internal/application/domain"
	"github.com/dappnode/validator-tracker/internal/application/ports"
)

var errTest = errors.New("test error")

// fakeBeacon only implements the methods the checker needs in these tests, any other call panics
type fakeBeacon struct {
	ports.BeaconChainAdapter
	syncStatus    domain.SyncStatus
	syncErr       error
	epoch         domain.Epoch
	epochErr      error
	validators    []domain.ValidatorIndex
	offline       []domain.ValidatorIndex
	proposalsErr  error
	livenessCalls int
}

func (b *fakeBeacon) GetSyncStatus(context.Context) (domain.SyncStatus, error) {
	return b.syncStatus, b.syncErr
}

func (b *fakeBeacon) GetJustifiedEpoch(context.Context) (domain.Epoch, error) {
	return b.epoch, b.epochErr
}

func (b *fakeBeacon) GetValidatorIndicesByPubkeys(context.Context, []string) ([]domain.ValidatorIndex, error) {
	return b.validators, nil
}

func (b *fakeBeacon) GetValidatorsLiveness(_ context.Context, _ domain.Epoch, indices []domain.ValidatorIndex) (map[domain.ValidatorIndex]bool, error) {
	b.livenessCalls++
	liveness := make(map[domain.ValidatorIndex]bool)
	for _, index := range indices {
		liveness[index] = true
	}
	for _, index := range b.offline {
		liveness[index] = false
	}
	return liveness, nil
}

func (b *fakeBeacon) GetProposerDuties(context.Context, domain.Epoch, []domain.ValidatorIndex) ([]domain.ProposerDuty, error) {
	return nil, b.proposalsErr
}

func (b *fakeBeacon) GetSlashedValidators(context.Context, []domain.ValidatorIndex) ([]domain.ValidatorIndex, error) {
	return nil, nil
}

type fakeBrain struct {
	pubkeys []string
	err     error
}

func (b *fakeBrain) GetValidatorPubkeys() ([]string, error) { return b.pubkeys, b.err }

type fakeDappmanager struct {
	disabled bool
	err      error
}

func (d *fakeDappmanager) GetNotificationsEnabled(context.Context) (domain.ValidatorNotificationsEnabled, error) {
	if d.err != nil {
		return nil, d.err
	}
	return domain.ValidatorNotificationsEnabled{domain.Notifications.Liveness: !d.disabled}, nil
}

type livenessNot struct {
	validators []domain.ValidatorIndex
	live       bool
}

type fakeNotifier struct {
	err      error
	duties   []string // reasons, or "known"
	liveness []livenessNot
}

func (n *fakeNotifier) SendValidatorLivenessNot(validators []domain.ValidatorIndex, _ domain.Epoch, live bool) error {
	n.liveness = append(n.liveness, livenessNot{validators, live})
	return nil
}

func (n *fakeNotifier) SendValidatorsSlashedNot([]domain.ValidatorIndex, domain.Epoch) error {
	return nil
}

func (n *fakeNotifier) SendBlockProposalNot([]domain.ValidatorIndex, domain.Epoch, bool) error {
	return nil
}

func (n *fakeNotifier) SendDutiesUnknownNot(reason string) error {
	if n.err == nil {
		n.duties = append(n.duties, reason)
	}
	return n.err
}

func (n *fakeNotifier) SendDutiesKnownNot() error {
	if n.err == nil {
		n.duties = append(n.duties, "known")
	}
	return n.err
}

// checkerTest runs the checks of a DutiesChecker with a simulated clock
type checkerTest struct {
	beacon      *fakeBeacon
	brain       *fakeBrain
	dappmanager *fakeDappmanager
	notifier    *fakeNotifier
	checker     *DutiesChecker
	now         time.Time
}

func newCheckerTest() *checkerTest {
	domain.InitNotifications("hoodi")
	c := &checkerTest{
		beacon:      &fakeBeacon{epoch: 100, validators: []domain.ValidatorIndex{1, 2, 3}},
		brain:       &fakeBrain{pubkeys: []string{"0x1", "0x2", "0x3"}},
		dappmanager: &fakeDappmanager{},
		notifier:    &fakeNotifier{},
		now:         time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	c.checker = &DutiesChecker{
		Beacon:            c.beacon,
		Brain:             c.brain,
		Notifier:          c.notifier,
		Dappmanager:       c.dappmanager,
		SlashedNotified:   make(map[domain.ValidatorIndex]bool),
		PreviouslyAllLive: true,
	}
	return c
}

// run does one check per minute, like the ticker does
func (c *checkerTest) run(minutes int) {
	for range minutes {
		c.now = c.now.Add(time.Minute)
		c.checker.check(context.Background(), c.now)
	}
}

func (c *checkerTest) expectDuties(t *testing.T, want ...string) {
	t.Helper()
	if len(want) == 0 && len(c.notifier.duties) == 0 {
		return
	}
	if !reflect.DeepEqual(c.notifier.duties, want) {
		t.Errorf("expected notifications %q, got %q", want, c.notifier.duties)
	}
}
