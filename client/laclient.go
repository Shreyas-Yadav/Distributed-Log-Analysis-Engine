package main

import (
	"bufio"
	"fmt"
	"io"
	"log-analyzer/messages"
	"net"
	"os"
	"sort"
	"time"
)

func main() {
	start_time := time.Now()
	var file_count int = len(os.Args)
	if file_count < 3 {
		fmt.Println("Invalid usage...!")
		fmt.Println("Basic usage: \"go run lab01.go <logfile> <server1_IP:port> <server2_IP:port>...\"")
		return
	}

	filename := os.Args[1]
	servers := os.Args[2:]
	fileInfo, err := os.Stat(filename)
	if err != nil {
		fmt.Println("Error occured while opening file...!")
		return
	}

	fileSize := fileInfo.Size()
	numServers := len(servers)
	chunkSize := fileSize / int64(numServers)

	file, _ := os.Open(filename)
	defer file.Close()

	starts := make([]int64, numServers)
	ends := make([]int64, numServers)

	for i := 0; i < numServers; i++ {
		if i == 0 {
			starts[i] = int64(i) * chunkSize
		}

		if i == numServers-1 {
			ends[i] = fileSize
		} else {
			roughEnd := int64(i+1) * chunkSize
			file.Seek(roughEnd, io.SeekStart)
			reader := bufio.NewReader(file)
			line, _ := reader.ReadString('\n')
			ends[i] = roughEnd + int64(len(line))
			starts[i+1] = ends[i]
		}
	}

	resultChan := make(chan *messages.Result, numServers)

	finalUrlCounts := make(map[string]uint64)
	finalDomainCounts := make(map[string]uint64)
	finalCrawlerCounts := make(map[string]uint64)

	for i := 0; i < numServers; i++ {
		go func(serverAddr string, taskId int, start, end int64) {
			buf := make([]byte, end-start)
			file.ReadAt(buf, start)

			conn, _ := net.Dial("tcp", serverAddr)
			handler := messages.NewMessageHandler(conn)
			defer handler.Close()

			handler.TaskRequest(uint64(taskId), buf)

			wrapper, _ := handler.Receive()
			resultChan <- wrapper.GetResult()
		}(servers[i], i, starts[i], ends[i])
	}

	for i := 0; i < numServers; i++ {
		result := <-resultChan

		for url, count := range result.UrlCounts {
			finalUrlCounts[url] += count
		}
		for domain, count := range result.DomainCounts {
			finalDomainCounts[domain] += count
		}
		for crawler, count := range result.CrawlerCounts {
			finalCrawlerCounts[crawler] += count
		}

	}

	type CountItem struct {
		Name  string
		Count uint64
	}

	domainSlice := []CountItem{}
	crawlerSlice := []CountItem{}

	for domain, count := range finalDomainCounts {
		domainSlice = append(domainSlice, CountItem{domain, count})
	}

	for crawler, count := range finalCrawlerCounts {
		crawlerSlice = append(crawlerSlice, CountItem{crawler, count})
	}

	sort.Slice(domainSlice, func(i, j int) bool {
		return domainSlice[i].Count > domainSlice[j].Count
	})

	sort.Slice(crawlerSlice, func(i, j int) bool {
		return crawlerSlice[i].Count > crawlerSlice[j].Count
	})

	fmt.Print("* Unique URLs: ", len(finalUrlCounts), "\n")
	fmt.Print("* Unique Domains: ", len(domainSlice), "\n")
	fmt.Println("\nTop 10 Websites:")
	for i := 0; i < 10 && i < len(domainSlice); i++ {
		fmt.Printf("  - %s\n", domainSlice[i].Name)
	}

	fmt.Println("\nTop 5 Crawlers:")
	for i := 0; i < 5 && i < len(crawlerSlice); i++ {
		fmt.Printf("  - %s\n", crawlerSlice[i].Name)
	}

	end_time := time.Since(start_time)
	fmt.Printf("Time taken to execution: %s\n", end_time)

}
