//go:build ignore

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// Exercise 22: Kafka with Go
//
// Prerequisites: Run `docker compose up -d` from the repo root to start Kafka.
//
// Learn how to:
// 1. Create a Kafka topic programmatically
// 2. Produce messages to a Kafka topic
// 3. Consume messages from a Kafka topic
// 4. Use consumer groups
// 5. Handle graceful shutdown with context cancellation
//
// TODO: Implement each function below. The main() function will test your implementations.

const (
	broker = "localhost:9092"
	topic  = "go-exercises"
)

// TODO 1: Create a Kafka topic programmatically.
// Use kafka.Conn to create a topic with the given name, numPartitions, and replicationFactor.
// Hint: Use kafka.DialLeader() to connect, then conn.CreateTopics().
func createTopic(ctx context.Context, topicName string, numPartitions, replicationFactor int) error {
	// YOUR CODE HERE
	return fmt.Errorf("not implemented")
}

// TODO 2: Produce a single message to a Kafka topic.
// Use kafka.Writer with the broker address and topic.
// The key and value should be set from the parameters.
func produceMessage(ctx context.Context, topicName, key, value string) error {
	// YOUR CODE HERE
	return fmt.Errorf("not implemented")
}

// TODO 3: Produce multiple messages in a batch.
// Use kafka.Writer.WriteMessages() to send all messages at once.
// Each message should use the provided key-value pairs.
func produceBatch(ctx context.Context, topicName string, messages map[string]string) error {
	// YOUR CODE HERE
	return fmt.Errorf("not implemented")
}

// TODO 4: Consume messages from a Kafka topic using a reader (consumer group).
// Create a kafka.Reader with the given groupID, read up to maxMessages, and return them.
// Use reader.ReadMessage() in a loop.
// Hint: Set a deadline on the context to avoid waiting forever.
func consumeMessages(ctx context.Context, topicName, groupID string, maxMessages int) ([]kafka.Message, error) {
	// YOUR CODE HERE
	return nil, fmt.Errorf("not implemented")
}

// TODO 5: Create a long-running consumer that processes messages until the context is cancelled.
// For each message, call the handler function.
// This demonstrates the typical consumer pattern used in production.
func consumeForever(ctx context.Context, topicName, groupID string, handler func(kafka.Message)) error {
	// YOUR CODE HERE
	// Hint: Loop calling reader.ReadMessage(ctx), exit when ctx.Err() != nil
	return fmt.Errorf("not implemented")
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

	// Produce some more messages in the background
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
