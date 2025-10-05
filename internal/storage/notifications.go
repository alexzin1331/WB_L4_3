package storage

import (
	"time"

	"WB_L2_17/models"
)

// NotificationStorage handles scheduling and delivering reminders asynchronously
type NotificationStorage struct {
	// Preparing receives new reminders to schedule
	Preparing chan models.Notification
	// Notifications emits reminders when due
	Notifications chan models.Notification
}

func NewNotificationStorage(buffer int) *NotificationStorage {
	return &NotificationStorage{
		Preparing:     make(chan models.Notification, buffer),
		Notifications: make(chan models.Notification, buffer),
	}
}

// Start begins worker goroutines: one to schedule reminders and one to deliver
func (ns *NotificationStorage) Start(stop <-chan struct{}) {
	go ns.scheduler(stop)
}

// scheduler schedules each incoming reminder using time.AfterFunc and forwards
// it to Notifications channel when due.
func (ns *NotificationStorage) scheduler(stop <-chan struct{}) {
	for {
		select {
		case n := <-ns.Preparing:
			delay := time.Until(n.Date)
			if delay <= 0 {
				// already due, deliver immediately
				select {
				case ns.Notifications <- n:
				default:
				}
				continue
			}
			time.AfterFunc(delay, func() {
				select {
				case ns.Notifications <- n:
				default:
					// drop if channel full to avoid blocking
				}
			})
		case <-stop:
			return
		}
	}
}

func (ns *NotificationStorage) CreateNotification(n models.Notification) {
	ns.Preparing <- n
}

func (ns *NotificationStorage) GetNotifications() []models.Notification {
	nts := make([]models.Notification, 0)
	for {
		select {
		case n := <-ns.Notifications:
			nts = append(nts, n)
		default:
			return nts
		}
	}
}
