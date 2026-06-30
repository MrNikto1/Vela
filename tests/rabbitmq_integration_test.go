package tests

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func newRMQConnection(t *testing.T) *amqp.Connection {
	t.Helper()
	conn, err := amqp.Dial(rmqConnString)
	if err != nil {
		t.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func TestRabbitMQ_PublishConsume(t *testing.T) {
	conn := newRMQConnection(t)
	ctx := context.Background()

	ch, err := conn.Channel()
	if err != nil {
		t.Fatalf("Open channel failed: %v", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("test.queue", true, false, false, false, nil)
	if err != nil {
		t.Fatalf("Queue declare failed: %v", err)
	}

	body := `{"event_type":"test.event","payload":"hello"}`
	err = ch.PublishWithContext(ctx, "", q.Name, false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         []byte(body),
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		t.Fatalf("Consume failed: %v", err)
	}

	select {
	case msg := <-msgs:
		if string(msg.Body) != body {
			t.Errorf("Expected body '%s', got '%s'", body, string(msg.Body))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Timeout waiting for message")
	}
}

func TestRabbitMQ_EventEnvelope(t *testing.T) {
	conn := newRMQConnection(t)
	ctx := context.Background()

	ch, err := conn.Channel()
	if err != nil {
		t.Fatalf("Open channel failed: %v", err)
	}
	defer ch.Close()

	// Declare queue matching chat-service pattern.
	// With the default exchange, a message published to routing key X
	// only reaches a queue named X. So we must use the routing key
	// that matches our queue name, OR bind the queue to a routing key.
	q, err := ch.QueueDeclare("analytics_events", true, false, false, false, nil)
	if err != nil {
		t.Fatalf("Queue declare failed: %v", err)
	}
	ch.QueuePurge(q.Name, false)

	// Publish an event with routing key matching the queue name
	payload := map[string]interface{}{
		"ID":        "evt-001",
		"Type":      "user.registered",
		"UserID":    "user-789",
		"Timestamp": time.Now().UTC(),
	}
	body, _ := json.Marshal(payload)
	err = ch.PublishWithContext(ctx, "", "analytics_events", false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
	})
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	// Consume and verify
	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		t.Fatalf("Consume failed: %v", err)
	}

	select {
	case msg := <-msgs:
		var parsed map[string]interface{}
		if err := json.Unmarshal(msg.Body, &parsed); err != nil {
			t.Fatalf("Failed to parse message: %v", err)
		}
		if parsed["Type"] != "user.registered" {
			t.Errorf("Expected Type 'user.registered', got %v", parsed["Type"])
		}
		if parsed["UserID"] != "user-789" {
			t.Errorf("Expected UserID 'user-789', got %v", parsed["UserID"])
		}
		t.Logf("Received analytics event: %+v", parsed)
	case <-time.After(5 * time.Second):
		t.Fatal("Timeout waiting for analytics event")
	}
}

func TestRabbitMQ_DefaultExchangeBinding(t *testing.T) {
	// Tests that: default exchange + queue name = routing key pattern works
	conn := newRMQConnection(t)
	ctx := context.Background()

	ch, err := conn.Channel()
	if err != nil {
		t.Fatalf("Open channel failed: %v", err)
	}
	defer ch.Close()

	// When you publish to the default exchange with routing key "myqueue",
	// messages go to the queue named "myqueue" (direct binding by queue name).
	q, err := ch.QueueDeclare("myqueue", false, false, false, false, nil)
	if err != nil {
		t.Fatalf("Queue declare failed: %v", err)
	}

	err = ch.PublishWithContext(ctx, "", "myqueue", false, false, amqp.Publishing{
		ContentType: "text/plain",
		Body:        []byte("default-exchange-test"),
	})
	if err != nil {
		t.Fatalf("Publish to default exchange failed: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		t.Fatalf("Consume failed: %v", err)
	}

	select {
	case msg := <-msgs:
		if string(msg.Body) != "default-exchange-test" {
			t.Errorf("Unexpected body: %s", string(msg.Body))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Timeout - default exchange did not route by queue name")
	}
}

func TestRabbitMQ_MessagePersistence(t *testing.T) {
	conn := newRMQConnection(t)
	ctx := context.Background()

	ch, err := conn.Channel()
	if err != nil {
		t.Fatalf("Open channel failed: %v", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("persistent.queue", true, false, false, false, nil)
	if err != nil {
		t.Fatalf("Queue declare failed: %v", err)
	}

	err = ch.PublishWithContext(ctx, "", q.Name, true, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         []byte(`{"persistent":true}`),
		DeliveryMode: amqp.Persistent,
	})
	if err != nil {
		t.Fatalf("Publish persistent failed: %v", err)
	}

	// Close and reopen (simulates broker restart durability)
	ch.Close()
	conn.Close()

	conn2 := newRMQConnection(t)
	ch2, err := conn2.Channel()
	if err != nil {
		t.Fatalf("Open channel 2 failed: %v", err)
	}
	defer ch2.Close()

	// Queue should survive because it's durable
	_, err = ch2.QueueDeclare("persistent.queue", true, false, false, false, nil)
	if err != nil {
		t.Fatalf("Queue re-declare failed: %v", err)
	}

	msgs, err := ch2.Consume("persistent.queue", "", true, false, false, false, nil)
	if err != nil {
		t.Fatalf("Consume after reconnect failed: %v", err)
	}

	select {
	case msg := <-msgs:
		var parsed map[string]bool
		json.Unmarshal(msg.Body, &parsed)
		if !parsed["persistent"] {
			t.Error("Expected persistent flag in message")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Timeout - persistent message should survive reconnect")
	}
}
