package kafka

import (
	"context"
	"encoding/json"
	"log"

	"github.com/Ablyamitov/notification-service/internal/dto"
	"github.com/Ablyamitov/notification-service/internal/eventhandler"
	"github.com/IBM/sarama"
)

type EventNotificationConsumer struct {
	consumer sarama.ConsumerGroup
	handler  eventhandler.EventHandler // Используем интерфейс
	topic    string
	ready    chan bool
}

func NewEventNotificationConsumer(brokers []string, topic, groupID string, handler eventhandler.EventHandler) (*EventNotificationConsumer, error) {
	config := sarama.NewConfig()
	config.Version = sarama.V2_5_0_0
	config.Consumer.Offsets.Initial = sarama.OffsetNewest

	consumerGroup, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return nil, err
	}

	return &EventNotificationConsumer{
		consumer: consumerGroup,
		handler:  handler,
		topic:    topic,
		ready:    make(chan bool),
	}, nil
}

func (c *EventNotificationConsumer) Consume(ctx context.Context) {
	for {
		if err := c.consumer.Consume(ctx, []string{c.topic}, c); err != nil {
			log.Printf("Error from consumer: %v", err)
		}
		if ctx.Err() != nil {
			return
		}
		c.ready = make(chan bool)
	}
}

func (c *EventNotificationConsumer) Setup(sarama.ConsumerGroupSession) error {
	close(c.ready)
	return nil
}

func (c *EventNotificationConsumer) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (c *EventNotificationConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		var eventWithUsers dto.EventWithUsersDTO
		if err := json.Unmarshal(message.Value, &eventWithUsers); err != nil {
			log.Printf("Error decoding message: %v", err)
			continue
		}

		log.Printf("Received event: %s (users: %d)",
			eventWithUsers.Event.Title,
			len(eventWithUsers.UserIDs))

		if err := c.handler.HandleEventNotification(eventWithUsers); err != nil {
			log.Printf("Failed to handle event %s: %v",
				eventWithUsers.Event.Title,
				err)

			continue
		}

		log.Printf("Successfully processed event: %s", eventWithUsers.Event.Title)
		session.MarkMessage(message, "")
	}
	return nil
}

func (c *EventNotificationConsumer) Close() error {
	return c.consumer.Close()
}
