package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Game struct {
	ID              int     `json:"id"`
	Name            string  `json:"name"`
	Released        string  `json:"released"`
	BackgroundImage string  `json:"background_image"`
	Rating          float64 `json:"rating"`
}

type GamesResponse struct {
	Count   int    `json:"count"`
	Next    string `json:"next"`
	Results []Game `json:"results"`
}

func fetchGames(resultChan chan<- GamesResponse, errChan chan<- error, doneChan chan<- bool) {
	apiKey := "4783d12f6aad449c97286e04d1ac64dd"
	url := fmt.Sprintf("https://api.rawg.io/api/games?key=%s", apiKey)

	fmt.Println("Đang fetch dữ liệu từ RAWG API...")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		errChan <- fmt.Errorf("lỗi khi gọi API: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errChan <- fmt.Errorf("API trả về status code: %d", resp.StatusCode)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		errChan <- fmt.Errorf("lỗi khi đọc response: %v", err)
		return
	}

	var gamesResp GamesResponse
	err = json.Unmarshal(body, &gamesResp)
	if err != nil {
		errChan <- fmt.Errorf("lỗi khi parse JSON: %v", err)
		return
	}

	resultChan <- gamesResp
	doneChan <- true
}

func RunAPIFetch() {
	resultChan := make(chan GamesResponse)
	errChan := make(chan error)
	doneChan := make(chan bool)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	timeoutChan := time.After(15 * time.Second)

	go fetchGames(resultChan, errChan, doneChan)

	fmt.Println("Đang chờ kết quả...")

	for {
		select {
		case result := <-resultChan:
			fmt.Println("\n Fetch dữ liệu thành công!")
			fmt.Printf(" Tổng số games: %d\n\n", result.Count)

			limit := 5
			if len(result.Results) < limit {
				limit = len(result.Results)
			}

			fmt.Printf("Top %d games:\n", limit)
			for i, game := range result.Results[:limit] {
				fmt.Printf("%d. %s\n", i+1, game.Name)
				fmt.Printf("   Rating: %.1f\n", game.Rating)
				fmt.Printf("   Released: %s\n", game.Released)
				fmt.Println()
			}
			return

		case err := <-errChan:
			fmt.Printf("\n Lỗi: %v\n", err)
			return

		case <-doneChan:
			continue

		case <-sigChan:
			fmt.Println("\n  Nhận được signal ngắt! Đang dừng...")
			return

		case <-timeoutChan:
			fmt.Println("\n Timeout! Quá trình fetch mất quá nhiều thời gian.")
			return
		}
	}
}

func main() {
	fmt.Println("=== RAWG API Fetcher ===")
	fmt.Println()
	RunAPIFetch()
	fmt.Println()
	fmt.Println(" Chương trình kết thúc!")
}
