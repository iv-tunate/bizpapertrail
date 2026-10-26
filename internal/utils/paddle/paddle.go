package paddle

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Service struct {
	apiKey        string
	webhookSecret string
	baseURL       string
	client        *http.Client
}

func New() (*Service, error) {
	apiKey := os.Getenv("PADDLE_API_KEY")
	if apiKey == "" {
		return nil, nil
	}

	secret := os.Getenv("PADDLE_WEBHOOK_SECRET")
	if secret == "" {
		return nil, errors.New("PADDLE_WEBHOOK_SECRET is required")
	}

	base := "https://sandbox-api.paddle.com"
	if strings.EqualFold(os.Getenv("PADDLE_ENV"), "production") {
		base = "https://api.paddle.com"
	}

	return &Service{
		apiKey:        apiKey,
		webhookSecret: secret,
		baseURL:       base,
		client:        &http.Client{Timeout: 10 * time.Second},
	}, nil
}

type createTransactionRequest struct {
	Items      []transactionItem `json:"items"`
	CustomData map[string]any    `json:"custom_data,omitempty"`
}

type transactionItem struct {
	PriceID  string `json:"price_id"`
	Quantity int    `json:"quantity"`
}

type transactionResponse struct {
	Data struct {
		ID       string `json:"id"`
		Checkout *struct {
			URL string `json:"url"`
		} `json:"checkout"`
	} `json:"data"`
}

func (s *Service) CreateTransaction(ctx context.Context, priceID string, customData map[string]any) (transactionID, checkoutURL string, err error) {
	payload, err := json.Marshal(createTransactionRequest{
		Items:      []transactionItem{{PriceID: priceID, Quantity: 1}},
		CustomData: customData,
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to marshal paddle transaction: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/transactions", bytes.NewReader(payload))
	if err != nil {
		return "", "", err
	}
	s.headers(req)

	resp, err := s.client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("failed to reach paddle: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("paddle returned %s: %s", resp.Status, string(raw))
	}

	var out transactionResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", "", fmt.Errorf("failed to decode paddle response: %w", err)
	}
	if out.Data.Checkout == nil || out.Data.Checkout.URL == "" {
		return "", "", errors.New("paddle gave no checkout url: set a Default payment link in Paddle > Checkout settings")
	}
	return out.Data.ID, out.Data.Checkout.URL, nil
}

func (s *Service) CancelSubscription(ctx context.Context, subscriptionID string) error {
	body, _ := json.Marshal(map[string]string{"effective_from": "immediately"})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/subscriptions/"+subscriptionID+"/cancel", bytes.NewReader(body))
	if err != nil {
		return err
	}
	s.headers(req)

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		return fmt.Errorf("paddle cancel returned %s: %s", resp.Status, string(raw))
	}
	return nil
}

func (s *Service) headers(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Paddle-Version", "1")
}

func (s *Service) VerifySignature(header string, rawBody []byte, now time.Time) bool {
	var ts, h1 string
	for _, part := range strings.Split(header, ";") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch k {
		case "ts":
			ts = v
		case "h1":
			h1 = v
		}
	}
	if ts == "" || h1 == "" {
		return false
	}

	unix, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return false
	}
	age := now.Sub(time.Unix(unix, 0))
	if age > 5*time.Minute || age < -5*time.Minute {
		return false
	}

	mac := hmac.New(sha256.New, []byte(s.webhookSecret))
	mac.Write([]byte(ts + ":"))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(h1))
}
