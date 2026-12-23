package services

import (
	"testing"

	"github.com/dappnode/validator-tracker/internal/application/domain"
	"github.com/dappnode/validator-tracker/internal/application/ports"
)

const (
	noAnswer    = "the beacon node does not answer"
	notSynced   = "the beacon node is not synced"
	elNotSynced = "the execution client is not synced"
	noKeyList   = "the list of validators cannot be read from the Staking Brain"
)

func TestDutiesUnknownReasons(t *testing.T) {
	tests := []struct {
		name  string
		setup func(c *checkerTest)
		want  string // empty if no notification is expected
	}{
		{"healthy", func(c *checkerTest) {}, ""},
		{"beacon node down", func(c *checkerTest) { c.beacon.syncErr, c.beacon.epochErr = errTest, errTest }, noAnswer},
		{"beacon node without justified epoch", func(c *checkerTest) { c.beacon.epochErr = errTest }, noAnswer},
		{"beacon node syncing", func(c *checkerTest) { c.beacon.syncStatus.IsSyncing = true }, notSynced},
		{"beacon node stuck", func(c *checkerTest) { c.beacon.syncStatus.SlotsBehind = maxSlotsBehind + 1 }, notSynced},
		{"beacon node some slots behind", func(c *checkerTest) { c.beacon.syncStatus.SlotsBehind = maxSlotsBehind }, ""},
		{"execution client syncing", func(c *checkerTest) { c.beacon.syncStatus.IsOptimistic = true }, elNotSynced},
		{"brain down", func(c *checkerTest) { c.brain.err = errTest }, noKeyList},
		// The epoch does not change, the beacon node is fine
		{"chain not finalizing", func(c *checkerTest) { c.beacon.epoch = 1 }, ""},
		{"no validators and beacon node down", func(c *checkerTest) {
			c.brain.pubkeys = nil
			c.beacon.syncErr, c.beacon.epochErr = errTest, errTest
		}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newCheckerTest()
			tt.setup(c)

			// The first check fails at minute 1, so 30 minutes have passed at minute 31
			c.run(30)
			c.expectDuties(t)
			c.run(1)
			if tt.want == "" {
				c.run(600)
				c.expectDuties(t)
				return
			}
			c.expectDuties(t, tt.want)

			// No repeats
			c.run(600)
			c.expectDuties(t, tt.want)

			// One notification when it is solved
			c.beacon.syncStatus, c.beacon.syncErr, c.beacon.epochErr, c.brain.err = domain.SyncStatus{}, nil, nil, nil
			c.run(1)
			c.expectDuties(t, tt.want, "known")
			c.run(600)
			c.expectDuties(t, tt.want, "known")
		})
	}
}

func TestDutiesUnknown_ShortOutages(t *testing.T) {
	c := newCheckerTest()
	for range 10 {
		c.beacon.syncErr, c.beacon.epochErr = errTest, errTest
		c.run(30)
		c.beacon.syncErr, c.beacon.epochErr = nil, nil
		c.run(1)
	}
	c.expectDuties(t)
}

// A client switch: the beacon node is down, then syncs, then waits for the execution client
func TestDutiesUnknown_ReasonChanges(t *testing.T) {
	c := newCheckerTest()
	c.run(1)
	c.beacon.syncErr, c.beacon.epochErr = errTest, errTest
	c.run(10)
	c.beacon.syncErr, c.beacon.epochErr = nil, nil
	c.beacon.syncStatus = domain.SyncStatus{IsSyncing: true, SlotsBehind: 5000}
	c.run(10)
	c.expectDuties(t)
	c.beacon.syncStatus = domain.SyncStatus{IsOptimistic: true}
	c.run(300)
	c.expectDuties(t, elNotSynced)
	c.beacon.syncStatus = domain.SyncStatus{}
	c.run(1)
	c.expectDuties(t, elNotSynced, "known")
}

// The brain is only asked again in the next epoch, the last answer counts until then
func TestDutiesUnknown_BrainDownWithoutValidators(t *testing.T) {
	c := newCheckerTest()
	c.brain.pubkeys = nil
	c.run(1)
	c.brain.err = errTest
	c.beacon.epoch++
	c.run(100)
	c.expectDuties(t)
}

// The time counts from the import of the first validator
func TestDutiesUnknown_ValidatorsImportedDuringSync(t *testing.T) {
	c := newCheckerTest()
	pubkeys := c.brain.pubkeys
	c.brain.pubkeys = nil
	c.beacon.syncStatus.IsSyncing = true
	c.run(300)
	c.brain.pubkeys = pubkeys
	c.run(30)
	c.expectDuties(t)
	c.run(1)
	c.expectDuties(t, notSynced)
}

func TestDutiesUnknown_SendIsRetried(t *testing.T) {
	c := newCheckerTest()
	c.beacon.epochErr = errTest
	c.notifier.err = ports.ErrNotifierUnreachable
	c.run(40)
	c.expectDuties(t)
	c.notifier.err, c.dappmanager.err = nil, errTest
	c.run(1)
	c.expectDuties(t)
	c.dappmanager.err = nil
	c.run(2)
	c.expectDuties(t, noAnswer)

	c.beacon.epochErr = nil
	c.notifier.err = ports.ErrNotifierUnreachable
	c.run(5)
	c.notifier.err = nil
	c.run(2)
	c.expectDuties(t, noAnswer, "known")
}

// The notifier may have sent the notification before the error, so it is not sent again
func TestDutiesUnknown_NoRetryIfDelivered(t *testing.T) {
	c := newCheckerTest()
	c.beacon.epochErr = errTest
	c.notifier.err = errTest
	c.run(31)
	c.notifier.err = nil
	c.run(100)
	c.expectDuties(t)
	c.beacon.epochErr = nil
	c.run(1)
	c.expectDuties(t, "known")
}

func TestDutiesUnknown_Disabled(t *testing.T) {
	c := newCheckerTest()
	c.dappmanager.disabled = true
	c.beacon.epochErr = errTest
	c.run(100)
	c.beacon.epochErr = nil
	c.run(1)
	c.dappmanager.disabled = false
	c.run(100)
	c.expectDuties(t)
}
