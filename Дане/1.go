package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Message struct {
	Sender  string
	Content string
}

func user(name string, chatChannel chan<- Message, wg *sync.WaitGroup, messages int) {
	defer wg.Done()

	for i := 1; i <= messages; i++ {
		chatChannel <- Message{
			Sender:  name,
			Content: fmt.Sprintf("Message %d from %s", i, name),
		}
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(200)))
	}
}

func main() {
	chatChannel := make(chan Message, 10)
	var wg sync.WaitGroup

	users := []string{"User1", "User2", "User3"}
	messagesPerUser := 5

	for _, userName := range users {
		wg.Add(1)
		go user(userName, chatChannel, &wg, messagesPerUser)
	}

	go func() {
		wg.Wait()
		close(chatChannel)
	}()

	for msg := range chatChannel {
		fmt.Printf("[%s]: %s\n", msg.Sender, msg.Content)
	}
}
