//go:build ignore

package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

const (
	broker = "localhost:9092"
	topic  = "go-exercises"
)

func createTopic(ctx context.Context, topicName string, numPartitions, replicationFactor int) error {
	conn, err := kafka.DialLeader(ctx, "tcp", broker, topicName, 0)
	if err != nil {
		// If topic doesn't exist yet, dial the broker directly
		conn, err = kafka.Dial("tcp", broker)
		if err != nil {
			return fmt.Errorf("dial: %w", err)
		}
	}
	defer conn.Close()

	controller, err := conn.Controller()
	if err != nil {
		return fmt.Errorf("controller: %w", err)
	}

	controllerConn, err := kafka.Dial("tcp", net.JoinHostPort(controller.Host, fmt.Sprintf("%d", controller.Port)))
	if err != nil {
		return fmt.Errorf("dial controller: %w", err)
	}
	defer controllerConn.Close()

	err = controllerConn.CreateTopics(kafka.TopicConfig{
		Topic:             topicName,
		NumPartitions:     numPartitions,
		ReplicationFactor: replicationFactor,
	})
	if err != nil {
		return fmt.Errorf("create topic: %w", err)
	}
	return nil
}

func produceMessage(ctx context.Context, topicName, key, value string) error {
	w := &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        topicName,
		Balancer:     &kafka.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
	}
	defer w.Close()

	return w.WriteMessages(ctx, kafka.Message{
		Key:   []byte(key),
		Value: []byte(value),
	})
}

func produceBatch(ctx context.Context, topicName string, messages map[string]string) error {
	w := &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        topicName,
		Balancer:     &kafka.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
	}
	defer w.Close()

	var msgs []kafka.Message
	for k, v := range messages {
		msgs = append(msgs, kafka.Message{
			Key:   []byte(k),
			Value: []byte(v),
		})
	}
	return w.WriteMessages(ctx, msgs...)
}

func consumeMessages(ctx context.Context, topicName, groupID string, maxMessages int) ([]kafka.Message, error) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{broker},
		Topic:    topicName,
		GroupID:  groupID,
		MaxWait:  3 * time.Second,
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	defer r.Close()

	var messages []kafka.Message
	for i := 0; i < maxMessages; i++ {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			return messages, fmt.Errorf("read message: %w", err)
		}
		messages = append(messages, m)
	}
	return messages, nil
}

func consumeForever(ctx context.Context, topicName, groupID string, handler func(kafka.Message)) error {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{broker},
		Topic:    topicName,
		GroupID:  groupID,
		MaxWait:  3 * time.Second,
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	defer r.Close()

	for {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil // graceful shutdown
			}
			return fmt.Errorf("read message: %w", err)
		}
		handler(m)
	}
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	// Step 1: Create topic
	fmt.Println("Creating topic...")
	if err := createTopic(ctx, topic, 3, 1); err != nil {
		log.Fatal("Failed to create topic:", err)
	}
	fmt.Println("Topic created:", topic)

	// Give Kafka a moment to register the topic
	time.Sleep(time.Second)

	// Step 2: Produce messages
	fmt.Println("\nProducing messages...")
	if err := produceMessage(ctx, topic, "greeting", "Hello, Kafka!"); err != nil {
		log.Fatal("Produce failed:", err)
	}
	fmt.Println("Produced: greeting -> Hello, Kafka!")

	batch := map[string]string{
		"user-1": `{"name":"Alice","action":"login"}`,
		"user-2": `{"name":"Bob","action":"purchase"}`,
		"user-3": `{"name":"Charlie","action":"logout"}`,
	}
	if err := produceBatch(ctx, topic, batch); err != nil {
		log.Fatal("Batch produce failed:", err)
	}
	fmt.Printf("Produced batch of %d messages\n", len(batch))

	// Step 3: Consume messages
	fmt.Println("\nConsuming messages...")
	readCtx, readCancel := context.WithTimeout(ctx, 10*time.Second)
	defer readCancel()

	msgs, err := consumeMessages(readCtx, topic, "exercise-group", 4)
	if err != nil {
		log.Fatal("Consume failed:", err)
	}
	for _, m := range msgs {
		fmt.Printf("  partition=%d offset=%d key=%s value=%s\n",
			m.Partition, m.Offset, string(m.Key), string(m.Value))
	}

	// Step 4: Long-running consumer (runs for 5 seconds)
	fmt.Println("\nStarting long-running consumer (5s)...")

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			time.Sleep(time.Second)
			msg := fmt.Sprintf("live-message-%d", i)
			produceMessage(ctx, topic, fmt.Sprintf("live-%d", i), msg)
		}
	}()

	liveCtx, liveCancel := context.WithTimeout(ctx, 5*time.Second)
	defer liveCancel()

	consumeForever(liveCtx, topic, "live-group", func(m kafka.Message) {
		fmt.Printf("  [live] key=%s value=%s\n", string(m.Key), string(m.Value))
	})

	wg.Wait()
	fmt.Println("\nDone!")
}
