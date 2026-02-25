package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"log-analyzer/messages"
	"net"
	"net/url"
	"os"
	"strings"
)

func handleTask(msgHandler *messages.MessageHandler, request *messages.Wrapper_Task) {
	// handle task request
	taskId := request.Task.TaskId
	data := request.Task.ChunkData
	log.Printf("Task %d received: %d bytes to process\n", taskId, len(data))
	urlCounts, domainCount, crawlerCounts := processChunks(data)
	log.Printf("Task %d done: %d URLs, %d domains, %d crawlers\n", taskId, len(urlCounts), len(domainCount), len(crawlerCounts))
	msgHandler.SendResult(taskId, urlCounts, domainCount, crawlerCounts)
}

func processChunks(data []byte) (map[string]uint64, map[string]uint64, map[string]uint64) {
	urlCounts := make(map[string]uint64)
	domainCounts := make(map[string]uint64)
	crawlerCounts := make(map[string]uint64)

	reader := bytes.NewReader(data)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {

		line := scanner.Text()
		parts := strings.Split(line, "\t")
		if len(parts) >= 4 {
			parsedURL, err := url.Parse(parts[3])
			if err != nil {
				fmt.Print("Error while parsing the URL")
			}

			urlCounts[parsedURL.String()]++
			domainCounts[parsedURL.Host]++
			crawlerCounts[parts[2]]++
		}
	}
	return urlCounts, domainCounts, crawlerCounts
}

func handleClient(msgHandler *messages.MessageHandler) {
	defer msgHandler.Close()

	for {
		wrapper, err := msgHandler.Receive()
		if err != nil {
			log.Println("Client disconnected:", err)
			return
		}

		switch msg := wrapper.Msg.(type) {
		case *messages.Wrapper_Task:
			handleTask(msgHandler, msg)
			continue
		case nil:
			log.Println("Received an empty message, terminating client")
			return
		default:
			log.Printf("Unexpected message type: %T", msg)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Not enough arguments. Usage: %s port", os.Args[0])
		os.Exit(1)
	}

	port := os.Args[1]
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalln(err.Error())
	}
	defer listener.Close()

	fmt.Println("Listening on port:", port)
	for {
		if conn, err := listener.Accept(); err == nil {
			log.Println("Accepted connection", conn.RemoteAddr())
			handler := messages.NewMessageHandler(conn)
			go handleClient(handler)
		}
	}
}
