package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
	"sync"
)

var urlSeen = make(map[string]bool)
var domainCount = make(map[string]int)
var ipaddrCount = make(map[string]int)

type CountItem struct {
	Name  string
	Count int
}

func readfile(filename string,wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Reading %s....\n", filename)
	file, err := os.Open(filename)
	if err != nil {
		// log.Fatal(err)
		fmt.Printf("Error opening file %s: %v\n", filename, err)
		fmt.Printf("DEBUG: file value is: %v\n", file)
	} else {
		scanner := bufio.NewScanner(file)

		for scanner.Scan() {
			line := scanner.Text()
			parts := strings.Split(line, "\t")
			if len(parts) >= 4 {
				parsedURL, err := url.Parse(parts[3])
				if err != nil {
					fmt.Print("Error while parsing the URL")
				}

				urlSeen[parsedURL.String()] = true
				domainCount[parsedURL.Host]++
				ipaddrCount[parts[2]]++

			}
		}
		defer file.Close()
	}
}

func main() {
	start := time.Now()
	var file_count int = len(os.Args)
	if file_count < 2 {
		fmt.Println("Invalid usage...!")
		fmt.Println("Basic usage: \"go run lab01.go <file1> <file2> ...\"")
		return
	}

	var wg sync.WaitGroup
	
	i := 1
	for i < file_count {
		filename := os.Args[i]
		wg.Add(1)
		go readfile(filename,&wg)
		i++
	}

	wg.Wait()

	fmt.Println()

	domainSlice := []CountItem{}
	for domain, count := range domainCount {
		domainSlice = append(domainSlice, CountItem{Name: domain, Count: count})
	}

	ipaddrSlice := []CountItem{}

	for ipaddr, count := range ipaddrCount {
		ipaddrSlice = append(ipaddrSlice, CountItem{Name: ipaddr, Count: count})
	}

	sort.Slice(ipaddrSlice, func(i, j int) bool {
		return ipaddrSlice[i].Count > ipaddrSlice[j].Count
	})

	sort.Slice(domainSlice, func(i, j int) bool {
		return domainSlice[i].Count > domainSlice[j].Count
	})

	fmt.Print("* Unique URLs: ", len(urlSeen), "\n")
	fmt.Print("* Unique Domains: ", len(domainCount), "\n")
	fmt.Println("\nTop 10 Websites:")
	for i := 0; i < 10 && i < len(domainSlice); i++ {
		fmt.Printf("  - %s\n", domainSlice[i].Name)
	}

	fmt.Println("\nTop 5 Crawlers:")
	for i := 0; i < 5 && i < len(ipaddrSlice); i++ {
		fmt.Printf("  - %s\n", ipaddrSlice[i].Name)
	}

	elasped := time.Since(start)

	fmt.Printf("\nCompleted in %.7fs\n", elasped.Seconds())

}
