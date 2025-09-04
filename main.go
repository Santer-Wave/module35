package main

import (
	"fmt"
	"math/rand"
	"net"
	"strings"
	"time"
)

var goProverbs = []string{
	"Don't communicate by sharing memory, share memory by communicating.",
	"Concurrency is not parallelism.",
	"Channels orchestrate; mutexes serialize.",
	"The bigger the interface, the weaker the abstraction.",
	"Make the zero value useful.",
	"interface{} says nothing.",
	"Gofmt's style is no one's favorite, yet gofmt is everyone's favorite.",
	"A little copying is better than a little dependency.",
	"Syscall must always be guarded with build tags.",
	"Cgo must always be guarded with build tags.",
	"Cgo is not Go.",
	"With the unsafe package there are no guarantees.",
	"Clear is better than clever.",
	"Reflection is never clear.",
	"Errors are values.",
	"Don't just check errors, handle them gracefully.",
	"Design the architecture, name the components, document the details.",
	"Documentation is for users.",
	"Don't panic.",
}

func main() {
	rand.Seed(time.Now().UnixNano())

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
		return
	}
	defer listener.Close()

	fmt.Printf("Сервер запущен на %s\n", listener.Addr().String())
	fmt.Println("Ожидание подключений...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Ошибка принятия подключения: %v\n", err)
			continue
		}

		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	clientAddr := conn.RemoteAddr().String()
	fmt.Printf("Новое подключение: %s\n", clientAddr)

	welcomeMsg := "GoProverbs server\r\n" +
		"Every 3 seconds you'll get random Go proverb\r\n\r\n"

	conn.Write([]byte(welcomeMsg))

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			proverb := getRandomProverb()

			clearLine := "\r\033[K"
			message := fmt.Sprintf("%s[%s] %s\r\n", clearLine, time.Now().Format("15:04:05"), proverb)

			_, err := conn.Write([]byte(message))
			if err != nil {
				fmt.Printf("Клиент отключился: %s\n", clientAddr)
				return
			}
		}
	}
}

// getRandomProverb возвращает случайную Go-поговорку
func getRandomProverb() string {
	proverb := goProverbs[rand.Intn(len(goProverbs))]

	if len(proverb) > 60 {
		words := strings.Fields(proverb)
		var lines []string
		var currentLine string

		for _, word := range words {
			if len(currentLine)+len(word)+1 > 60 {
				lines = append(lines, currentLine)
				currentLine = word
			} else {
				if currentLine != "" {
					currentLine += " "
				}
				currentLine += word
			}
		}
		if currentLine != "" {
			lines = append(lines, currentLine)
		}
		return strings.Join(lines, "\r\n   ")
	}

	return proverb
}
