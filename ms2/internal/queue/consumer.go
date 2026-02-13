package queue

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"efact/ms2/internal/processor"

	"github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	url   string
	queue string

	dlxExchange string
	dlqName     string

	conn *amqp091.Connection
	ch   *amqp091.Channel
}

func NewConsumer(url, queueName string) *Consumer {
	return &Consumer{
		url:         url,
		queue:       queueName,
		dlxExchange: queueName + ".dlx",
		dlqName:     queueName + ".dlq",
	}
}

func (c *Consumer) Start(ctx context.Context, p *processor.Processor) error {
	for {
		if err := c.connect(); err != nil {
			log.Printf("MS2 rabbit connect error: %v", err)
			select {
			case <-time.After(2 * time.Second):
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		if err := c.consumeLoop(ctx, p); err != nil {
			log.Printf("MS2 consume loop error: %v (reconnecting...)", err)
		}

		c.Close()
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (c *Consumer) connect() error {
	c.Close()

	conn, err := amqp091.Dial(c.url)
	if err != nil {
		return err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return err
	}

	if err := ch.ExchangeDeclare(c.dlxExchange, "direct", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}
	if _, err := ch.QueueDeclare(c.dlqName, true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}
	if err := ch.QueueBind(c.dlqName, c.queue, c.dlxExchange, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	args := amqp091.Table{
		"x-dead-letter-exchange":    c.dlxExchange,
		"x-dead-letter-routing-key": c.queue,
	}
	if _, err := ch.QueueDeclare(c.queue, true, false, false, false, args); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	if err := ch.Qos(1, 0, false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	c.conn = conn
	c.ch = ch
	log.Printf("MS2 connected. Consuming queue=%s (dlq=%s)", c.queue, c.dlqName)
	return nil
}

func (c *Consumer) consumeLoop(ctx context.Context, p *processor.Processor) error {
	if c.ch == nil {
		return errors.New("channel is nil")
	}

	msgs, err := c.ch.Consume(
		c.queue,
		"ms2-consumer",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	for {
		select {
		case d, ok := <-msgs:
			if !ok {
				return errors.New("deliveries channel closed")
			}

			var e processor.DocumentCreatedEvent
			if err := json.Unmarshal(d.Body, &e); err != nil {
				log.Printf("MS2 invalid message JSON -> DLQ: %v", err)
				_ = d.Nack(false, false)
				continue
			}
			procCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			permanent, err := p.Handle(procCtx, e)
			cancel()

			if err != nil {
				if permanent {
					_ = d.Ack(false)
				} else {
					_ = d.Nack(false, false)
				}
				continue
			}

			_ = d.Ack(false)

		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (c *Consumer) Close() error {
	if c.ch != nil {
		_ = c.ch.Close()
		c.ch = nil
	}
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
	}
	return nil
}
