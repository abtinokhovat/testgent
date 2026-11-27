package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	openai "github.com/sashabaranov/go-openai"
)

type Weather struct {
	Client *http.Client
}

func (Weather) Definition() openai.FunctionDefinition {
	return definition("get_weather", "Get the current temperature in Celsius from Open-Meteo for a latitude and longitude.", `{
		"type": "object",
		"properties": {
			"latitude": {"type": "number"},
			"longitude": {"type": "number"}
		},
		"required": ["latitude", "longitude"],
		"additionalProperties": false
	}`)
}

func (tool Weather) Run(ctx context.Context, arguments string) (string, error) {
	var args struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
	}
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return "", fmt.Errorf("invalid weather arguments: %w", err)
	}
	if args.Latitude == nil || args.Longitude == nil ||
		*args.Latitude < -90 || *args.Latitude > 90 ||
		*args.Longitude < -180 || *args.Longitude > 180 {
		return "", fmt.Errorf("provide latitude from -90 to 90 and longitude from -180 to 180")
	}
	params := url.Values{
		"latitude":  {strconv.FormatFloat(*args.Latitude, 'f', -1, 64)},
		"longitude": {strconv.FormatFloat(*args.Longitude, 'f', -1, 64)},
		"current":   {"temperature_2m"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.open-meteo.com/v1/forecast?"+params.Encode(), nil)
	if err != nil {
		return "", err
	}
	response, err := tool.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %s", response.Status)
	}
	const maxBodySize = 64 * 1024
	data, err := io.ReadAll(io.LimitReader(response.Body, maxBodySize+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxBodySize {
		return "", fmt.Errorf("HTTP response exceeded 64 KiB")
	}
	return string(data), nil
}
