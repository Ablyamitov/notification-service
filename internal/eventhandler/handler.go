package eventhandler

import "github.com/Ablyamitov/notification-service/internal/dto"

type EventHandler interface {
	HandleEventNotification(event dto.EventWithUsersDTO) error
}
