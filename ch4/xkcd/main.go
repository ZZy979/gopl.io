// Web comic xkcd (https://xkcd.com/) tool.
// Usage:
// (1) Download each URL and build an offline index.
//
//	xkcd -b -i <index-file> [-d <delay-ms>]
//	e.g. xkcd -b -i xkcd.jsonl
//
// (2) Prints the URL and transcript of each comic that matches a search term.
//
//	xkcd -i <index-file> <search-term>
//	e.g. xkcd -i xkcd.jsonl ???
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func main() {
	buildIndex := flag.Bool("b", false, "build index")
	indexFilename := flag.String("i", "", "index filename")
	delayMs := flag.Int("d", 500, "download delay in milliseconds")
	flag.Parse()
	if *buildIndex {
		if err := buildIndexFile(*indexFilename, *delayMs); err != nil {
			log.Fatal(err)
		}
	} else {
		searchComics(*indexFilename, flag.Arg(0))
	}
}

// getNumComics returns current total number of comics on xkcd.com
func getNumComics() (int, error) {
	resp, err := http.Get("https://xkcd.com/archive/")
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("get num comics failed: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	linkPattern := regexp.MustCompile(`<a href="/(\d+)/"`)
	// Links are in descending order of id, so the first id is the number of comics
	m := linkPattern.FindSubmatch(body)
	if m == nil {
		return 0, fmt.Errorf("comic links not found")
	}
	return strconv.Atoi(string(m[1]))
}

// getComicJson returns JSON content of xkcd comic with specified id
func getComicJson(id int) ([]byte, error) {
	resp, err := http.Get(fmt.Sprintf("https://xkcd.com/%d/info.0.json", id))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get comic %d failed: %s", id, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// buildIndexFile downloads all comics from xkcd.com, and save to index file
func buildIndexFile(indexFilename string, delayMs int) error {
	numComics, err := getNumComics()
	if err != nil {
		return err
	}
	log.Printf("total number of comics: %d\n", numComics)

	indexFile, err := os.OpenFile(indexFilename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer indexFile.Close()

	w := bufio.NewWriter(indexFile)
	defer w.Flush()

	numSuccess := 0
	for i := 1; i <= numComics; i++ {
		comicJson, err := getComicJson(i)
		if err != nil {
			log.Println(err)
		} else {
			w.Write(comicJson)
			w.WriteString("\n")
			numSuccess++
			log.Printf("get comic %d successfully\n", i)
		}
		time.Sleep(time.Duration(delayMs) * time.Millisecond)
	}
	log.Printf("%d comics written to index file: %s\n", numSuccess, indexFilename)
	return nil
}

type Comic struct {
	Num        int
	Title      string
	Alt        string
	Img        string
	Transcript string
}

type Comics []Comic

// loadIndexFile loads all comics from index file in JSON lines format
func loadIndexFile(indexFilename string) (Comics, error) {
	indexFile, err := os.Open(indexFilename)
	if err != nil {
		return nil, err
	}
	defer indexFile.Close()

	var comics Comics
	decoder := json.NewDecoder(indexFile)
	for decoder.More() {
		var comic Comic
		if err := decoder.Decode(&comic); err != nil {
			log.Println(err)
			continue
		}
		comics = append(comics, comic)
	}
	return comics, nil
}

// searchComics prints the URL and transcript of each comic that matches a search term
func searchComics(indexFilename string, term string) {
	if term == "" {
		fmt.Println("search term is empty")
		return
	}

	comics, err := loadIndexFile(indexFilename)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("successfully loaded index file, total number of comics: %d\n", len(comics))

	var result Comics
	for _, comic := range comics {
		if strings.Contains(strings.ToLower(comic.Title), strings.ToLower(term)) {
			result = append(result, comic)
		}
	}

	fmt.Printf("%d results\n", len(result))
	for _, comic := range result {
		fmt.Printf("URL: https://xkcd.com/%d/\n", comic.Num)
		fmt.Printf("Title: %s\n", comic.Title)
		fmt.Printf("Transcript:\n%s\n\n", comic.Transcript)
	}
}
