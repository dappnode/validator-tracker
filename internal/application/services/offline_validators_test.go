package services

import (
	"reflect"
	"testing"

	"github.com/dappnode/validator-tracker/internal/application/domain"
)

// runEpochs does one check in each of the given number of new epochs, with the given validators offline
func (c *checkerTest) runEpochs(epochs int, offline ...domain.ValidatorIndex) {
	c.beacon.offline = offline
	for range epochs {
		c.beacon.epoch++
		c.run(1)
	}
}

func (c *checkerTest) expectLiveness(t *testing.T, want ...livenessNot) {
	t.Helper()
	if len(want) == 0 && len(c.notifier.liveness) == 0 {
		return
	}
	if !reflect.DeepEqual(c.notifier.liveness, want) {
		t.Errorf("expected notifications %v, got %v", want, c.notifier.liveness)
	}
}

func offlineNot(validators ...domain.ValidatorIndex) livenessNot {
	return livenessNot{validators, false}
}

func onlineNot(validators ...domain.ValidatorIndex) livenessNot { return livenessNot{validators, true} }

func TestOffline_AllAtOnce(t *testing.T) {
	c := newCheckerTest()
	c.runEpochs(5)
	c.expectLiveness(t)
	c.runEpochs(50, 1, 2)
	c.expectLiveness(t, offlineNot(1, 2))
	c.runEpochs(5)
	c.expectLiveness(t, offlineNot(1, 2), onlineNot(1, 2, 3))
}

func TestOffline_MoreValidatorsLater(t *testing.T) {
	c := newCheckerTest()
	c.runEpochs(10, 1)
	c.runEpochs(2, 1, 2, 3)
	c.expectLiveness(t, offlineNot(1))
	c.runEpochs(50, 1, 2, 3)
	c.expectLiveness(t, offlineNot(1), offlineNot(2, 3))
	// Still one offline, nothing to send
	c.runEpochs(10, 1)
	c.expectLiveness(t, offlineNot(1), offlineNot(2, 3))
	// Offline again
	c.runEpochs(3, 1, 2)
	c.expectLiveness(t, offlineNot(1), offlineNot(2, 3), offlineNot(2))
	c.runEpochs(1)
	c.expectLiveness(t, offlineNot(1), offlineNot(2, 3), offlineNot(2), onlineNot(1, 2, 3))
}

// Single misses while another validator stays offline are not reported
func TestOffline_SingleMisses(t *testing.T) {
	c := newCheckerTest()
	c.runEpochs(1, 1)
	for range 20 {
		c.runEpochs(1, 1, 2)
		c.runEpochs(2, 1, 3)
	}
	c.expectLiveness(t, offlineNot(1))
}

// After an error the same epoch is checked again every minute, that is only one missed check
func TestOffline_SameEpochCheckedAgain(t *testing.T) {
	c := newCheckerTest()
	c.runEpochs(1, 1)
	c.beacon.proposalsErr = errTest
	c.runEpochs(1, 1, 2)
	calls := c.beacon.livenessCalls
	c.run(10)
	if c.beacon.livenessCalls != calls+10 {
		t.Fatalf("expected the epoch to be checked again")
	}
	c.expectLiveness(t, offlineNot(1))
	c.beacon.proposalsErr = nil
	c.runEpochs(2, 1, 2)
	c.expectLiveness(t, offlineNot(1), offlineNot(2))
}
