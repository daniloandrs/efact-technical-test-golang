package queue

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

type Publisher interface {
	PublishDocumentCreated(ctx context.Context, uuid string, documentId string) error
	Close() error
}

type rabbitPublisher struct {
	mu sync.Mutex

	url   string
	queue string

	// Infra declarada automáticamente
	dlxExchange string
	dlqName     string

	conn *amqp091.Connection
	ch   *amqp091.Channel

	notifyConnClose chan *amqp091.Error
	notifyChClose   chan *amqp091.Error
	confirms        chan amqp091.Confirmation

	closed bool
}

type DocumentCreatedEvent struct {
	UUID       string `json:"uuid"`
	DocumentID string `json:"documentId"`
}

func NewRabbitPublisher(url, queueName string) (Publisher, error) {
	p := &rabbitPublisher{
		url:         url,
		queue:       queueName,
		dlxExchange: queueName + ".dlx",
		dlqName:     queueName + ".dlq",
	}
	// Conecta con retry (arranque lento de Rabbit)
	if err := p.connectWithRetry(15, 2*time.Second); err != nil {
		return nil, err
	}
	// Auto-reconnect en background
	go p.watchAndReconnect()
	return p, nil
}

func (p *rabbitPublisher) PublishDocumentCreated(ctx context.Context, uuid string, documentId string) error {
	body, err := json.Marshal(DocumentCreatedEvent{UUID: uuid, DocumentID: documentId})
	if err != nil {
		return err
	}

	// Reintentos de publish (si canal/conn cae, si nack, etc.)
	const attempts = 5
	for i := 1; i <= attempts; i++ {
		if err := p.ensureConnected(); err != nil {
			log.Printf("rabbit publish: ensureConnected failed (attempt %d/%d): %v", i, attempts, err)
			p.sleepBackoff(i, 700*time.Millisecond)
			continue
		}

		pubCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = p.publishWithConfirm(pubCtx, body)
		cancel()

		if err == nil {
			return nil
		}

		// Errores recuperables -> retry
		log.Printf("rabbit publish failed (attempt %d/%d): %v", i, attempts, err)
		p.sleepBackoff(i, 700*time.Millisecond)
	}

	return err
}

func (p *rabbitPublisher) publishWithConfirm(ctx context.Context, body []byte) error {
	p.mu.Lock()
	ch := p.ch
	confirms := p.confirms
	queue := p.queue
	p.mu.Unlock()

	if ch == nil || confirms == nil {
		return errors.New("rabbit channel not ready")
	}

	// Publica al default exchange "" usando routing key = queue
	err := ch.PublishWithContext(ctx,
		"",    // default exchange
		queue, // routing key (cola)
		true,  // mandatory -> si no enruta, recibimos Return
		false,
		amqp091.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp091.Persistent,
			Timestamp:    time.Now(),
		},
	)
	if err != nil {
		return err
	}

	// Espera confirmación del broker
	select {
	case c, ok := <-confirms:
		if !ok {
			return errors.New("rabbit confirms channel closed")
		}
		if !c.Ack {
			return errors.New("rabbit publish nack")
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(5 * time.Second):
		return errors.New("rabbit confirm timeout")
	}
}

func (p *rabbitPublisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true

	if p.ch != nil {
		_ = p.ch.Close()
		p.ch = nil
	}
	if p.conn != nil {
		_ = p.conn.Close()
		p.conn = nil
	}
	return nil
}

func (p *rabbitPublisher) watchAndReconnect() {
	for {
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return
		}
		connClose := p.notifyConnClose
		chClose := p.notifyChClose
		p.mu.Unlock()

		select {
		case err := <-connClose:
			if err != nil {
				log.Printf("rabbit connection closed: %v", err)
			}
			_ = p.connectWithRetry(0, 2*time.Second) // 0 = infinito hasta que vuelva
		case err := <-chClose:
			if err != nil {
				log.Printf("rabbit channel closed: %v", err)
			}
			_ = p.connectWithRetry(0, 2*time.Second)
		}
	}
}

func (p *rabbitPublisher) ensureConnected() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return errors.New("publisher is closed")
	}
	if p.conn == nil || p.conn.IsClosed() || p.ch == nil {
		return errors.New("rabbit not connected")
	}
	return nil
}

func (p *rabbitPublisher) connectWithRetry(maxAttempts int, baseDelay time.Duration) error {
	attempt := 0
	for {
		if maxAttempts > 0 && attempt >= maxAttempts {
			return errors.New("rabbit connect: exhausted retries")
		}
		attempt++

		if err := p.connectOnce(); err == nil {
			return nil
		} else {
			log.Printf("rabbit connect failed (attempt %d): %v", attempt, err)
			p.sleepBackoff(attempt, baseDelay)
		}
	}
}

func (p *rabbitPublisher) connectOnce() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return errors.New("publisher is closed")
	}

	// Cierra recursos previos si existían
	if p.ch != nil {
		_ = p.ch.Close()
		p.ch = nil
	}
	if p.conn != nil {
		_ = p.conn.Close()
		p.conn = nil
	}

	conn, err := amqp091.Dial(p.url)
	if err != nil {
		return err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return err
	}

	// Publisher confirms
	if err := ch.Confirm(false); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}
	confirms := ch.NotifyPublish(make(chan amqp091.Confirmation, 100))

	// (Opcional) Capturar returns cuando mandatory=true y no se enrutó
	_ = ch.NotifyReturn(make(chan amqp091.Return, 10))

	// Declara DLX + DLQ (para mensajes que fallen en consumer futuro)
	if err := ch.ExchangeDeclare(
		p.dlxExchange,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	// DLQ durable
	if _, err := ch.QueueDeclare(
		p.dlqName,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}
	if err := ch.QueueBind(
		p.dlqName,
		p.queue,
		p.dlxExchange,
		false,
		nil,
	); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	// Cola principal con dead-letter hacia DLX
	args := amqp091.Table{
		"x-dead-letter-exchange":    p.dlxExchange,
		"x-dead-letter-routing-key": p.queue,
	}
	if _, err := ch.QueueDeclare(
		p.queue,
		true,
		false,
		false,
		false,
		args,
	); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	p.conn = conn
	p.ch = ch
	p.confirms = confirms
	p.notifyConnClose = conn.NotifyClose(make(chan *amqp091.Error, 1))
	p.notifyChClose = ch.NotifyClose(make(chan *amqp091.Error, 1))

	log.Printf("rabbit connected: queue=%s dlq=%s", p.queue, p.dlqName)
	return nil
}

func (p *rabbitPublisher) sleepBackoff(attempt int, base time.Duration) {
	// backoff exponencial con jitter (evita thundering herd)
	exp := math.Min(6, float64(attempt)) // tope
	delay := time.Duration(float64(base) * math.Pow(2, exp-1))
	jitter := time.Duration(rand.Intn(250)) * time.Millisecond
	time.Sleep(delay + jitter)
}
