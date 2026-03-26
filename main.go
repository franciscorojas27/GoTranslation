package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type MyMemoryResponse struct {
	ResponseData struct {
		TranslatedText string `json:"translatedText"`
	} `json:"responseData"`
	ResponseDetails string      `json:"responseDetails"`
	ResponseStatus  interface{} `json:"responseStatus"`
}

func main() {
	text := flag.String("t", "", "Text to translate")
	flag.Parse()

	if *text == "" {
		fmt.Println("Usage: gtrans -t \"your text\"")
		return
	}

	result, err := translate(*text)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Original: %s\n", *text)
	fmt.Printf("Translation: %s\n", result)
}

func translate(text string) (string, error) {
	encodedText := url.QueryEscape(text)

	apiURL := fmt.Sprintf("https://api.mymemory.translated.net/get?q=%s&langpair=en|es", encodedText)

	resp, err := http.Get(apiURL)
	if err != nil {
		return "", fmt.Errorf("connection failed")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body")
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("server is currently unavailable")
	}

	var res MyMemoryResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return "", fmt.Errorf("unexpected response format from server")
	}

	status := fmt.Sprintf("%v", res.ResponseStatus)
	if status != "200" {
		return "", fmt.Errorf("%s", res.ResponseDetails)
	}

	return res.ResponseData.TranslatedText, nil
}
