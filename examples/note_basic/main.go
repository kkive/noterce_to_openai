package main

import (
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

const noteBaseURL = "https://note.ms/"

func main() {
	noteID := flag.String("id", "", "note.ms identifier (path segment after the slash)")
	message := flag.String("message", "", "text to upload to the note")
	read := flag.Bool("read", false, "fetch and print the current note contents")
	write := flag.Bool("write", false, "upload the provided message to the note")
	flag.Parse()

	if err := run(*noteID, *message, *read, *write); err != nil {
		log.Fatal(err)
	}
}

func run(noteID, message string, read, write bool) error {
	if noteID == "" {
		return errors.New("missing required -id")
	}

	switch {
	case write:
		if err := writeNote(noteID, message); err != nil {
			return err
		}
		fmt.Println("note updated")
	case read:
		text, err := readNote(noteID)
		if err != nil {
			return err
		}
		fmt.Println(text)
	default:
		return errors.New("specify -read or -write")
	}

	return nil
}

func writeNote(noteID, message string) error {
	form := url.Values{}
	form.Set("t", message)

	req, err := http.NewRequest(http.MethodPost, noteBaseURL+noteID, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", noteBaseURL+noteID)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("note.ms returned %s", resp.Status)
	}

	return nil
}

func readNote(noteID string) (string, error) {
	resp, err := http.Get(noteBaseURL + noteID)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("note.ms returned %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	htmlText := string(body)
	startTag := strings.Index(htmlText, "<textarea")
	if startTag == -1 {
		return "", errors.New("textarea tag not found")
	}

	startContent := strings.Index(htmlText[startTag:], ">")
	if startContent == -1 {
		return "", errors.New("textarea start not found")
	}
	startContent += startTag + 1

	endTag := strings.Index(htmlText[startContent:], "</textarea>")
	if endTag == -1 {
		return "", errors.New("textarea end not found")
	}

	raw := htmlText[startContent : startContent+endTag]
	return html.UnescapeString(raw), nil
}
