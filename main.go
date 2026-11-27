package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	openai "github.com/sashabaranov/go-openai"

	"testgent/internal/tools"
)

func main() {
	configPath := flag.String("config", "config.json", "path to the inference configuration")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: go run . [-config config.json] \"your question\"")
		flag.PrintDefaults()
	}
	flag.Parse()
	prompt := strings.TrimSpace(strings.Join(flag.Args(), " "))
	if prompt == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*configPath, prompt); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(configPath, prompt string) error {
	settings, err := loadConfig(configPath)
	if err != nil {
		return err
	}
	files, err := os.OpenRoot("data")
	if err != nil {
		return fmt.Errorf("open data directory: %w", err)
	}
	defer files.Close()

	httpClient := &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	clientConfig := openai.DefaultConfig(settings.apiKey)
	clientConfig.BaseURL = settings.BaseURL
	clientConfig.HTTPClient = httpClient
	client := openai.NewClientWithConfig(clientConfig)

	interrupt, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(interrupt, time.Minute)
	defer cancel()

	request := openai.ChatCompletionRequest{
		Model:           settings.Model,
		MaxTokens:       settings.MaxTokens,
		ReasoningEffort: settings.ReasoningEffort,
	}
	answer, err := ask(ctx, client, request, prompt, []tools.Tool{
		tools.ReadFile{Root: files},
		tools.Python{},
		tools.Weather{Client: httpClient},
	})
	if err != nil {
		return err
	}
	fmt.Println(answer)
	return nil
}
