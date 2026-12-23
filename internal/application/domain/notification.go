package domain

import "time"

// DutiesUnknownDelay is how long the duties must be impossible to check before a notification is sent. Restarts,
// client updates and checkpoint syncs normally take less.
const DutiesUnknownDelay = 30 * time.Minute

type ValidatorNotificationsEnabled map[ValidatorNotification]bool

type ValidatorNotification string

type validatorNotifications struct {
	Liveness ValidatorNotification
	Slashed  ValidatorNotification
	Proposal ValidatorNotification
	Unknown  ValidatorNotification // has no switch of its own, it follows Liveness
}

var Notifications validatorNotifications

func InitNotifications(network string) {
	Notifications = validatorNotifications{
		Liveness: ValidatorNotification(network + "-validator-liveness"),
		Slashed:  ValidatorNotification(network + "-validator-slashed"),
		Proposal: ValidatorNotification(network + "-block-proposal"),
		Unknown:  ValidatorNotification(network + "-validator-duties-unknown"),
	}
}
