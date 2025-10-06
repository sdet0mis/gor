package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type RequestBody struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Choice struct {
	Message Message `json:"message"`
}

type ResponseBody struct {
	Choices []Choice `json:"choices"`
}

func init() {
	if err := godotenv.Load(); err != nil {
	}
}

func main() {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите ваш запрос: ")
	userInput, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Ошибка чтения ввода: %v\n", err)
		os.Exit(1)
	}

	requestBody := RequestBody{
		Model: "openai/gpt-4o-mini",
		Messages: []Message{
			{
				Role:    "user",
				Content: userInput,
			},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		fmt.Printf("Ошибка создания JSON: %v\n", err)
		os.Exit(1)
	}

	req, err := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Ошибка создания запроса: %v\n", err)
		os.Exit(1)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Ошибка выполнения запроса: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Ошибка чтения ответа: %v\n", err)
		os.Exit(1)
	}

	var response ResponseBody
	err = json.Unmarshal(body, &response)
	if err != nil {
		fmt.Printf("Ошибка парсинга JSON ответа: %v\n", err)
		fmt.Printf("Полный ответ: %s\n", string(body))
		os.Exit(1)
	}

	fmt.Println(response.Choices[0].Message.Content)
}