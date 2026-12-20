package queue

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"strconv"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Broker struct {
	*amqp.Connection
	Name string
}

func Open() (*Broker, error) {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		url = "amqp://admin:password@localhost:5672/"
	}
	name := os.Getenv("VOTE_QUEUE")
	if name == "" {
		name = "votes"
	}
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err == nil {
		defer ch.Close()
		_, err = ch.QueueDeclare(name, true, false, false, false, nil)
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	return &Broker{conn, name}, nil
}

func (b *Broker) Publish(ctx context.Context, optionID int64) error {
	// Each request owns its confirmation and any unroutable message.
	ch, err := b.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	if err = ch.Confirm(false); err != nil {
		return err
	}
	returns := ch.NotifyReturn(make(chan amqp.Return, 1))
	var id [16]byte
	rand.Read(id[:])
	confirmation, err := ch.PublishWithDeferredConfirmWithContext(ctx, "", b.Name, true, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent, MessageId: fmt.Sprintf("%x", id), Body: []byte(strconv.FormatInt(optionID, 10)),
	})
	if err != nil {
		return err
	}
	ok, err := confirmation.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !ok || len(returns) > 0 {
		return errors.New("vote delivery failed")
	}
	return nil
}
