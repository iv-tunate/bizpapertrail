package subscription

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type PaystackService struct {
	apiSecretKey string
	client       *http.Client
}

type PaystackSubscriptionPayload struct {
	SuscriberEmail string `json:"customer"`
	PlanCode       string `json:"plan"`
}

type PaystackInitializationRequest struct {
	Email    string         `json:"email"`
	PlanCode string         `json:"plan"`
	Amount   int64          `json:"amount"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type PaystackInitializationResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		AuthorizationURL string `json:"authorization_url"`
		AccessCode       string `json:"access_code"`
		Reference        string `json:"reference"`
		Plan             string `json:"plan"`
		Customer         struct {
			ID    int    `json:"id"`
			Email string `json:"email"`
		}
	}
}

func NewPaystackService() (*PaystackService, error) {
	apiKey := os.Getenv("PAYSTACK_SECRET_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("failed to get paystack secret key")
	}

	return &PaystackService{
		apiSecretKey: apiKey,
		client: &http.Client{
			Timeout: time.Second * 10,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 20,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}, nil
}

func (p *PaystackService) IntializePaystackSubscription(ctx context.Context, payload *PaystackInitializationRequest) (PaystackInitializationResponse, error) {
	url := "https://api.paystack.co/transaction/initialize"

	body, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Failed to marshal subscription payload", "Error Details", map[string]any{
			"Error":   err,
			"Context": ctx,
			"Handler": "IntializePaystackSubscription",
		})
		return PaystackInitializationResponse{}, fmt.Errorf("failed to marshal subscription payload: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		slog.Error("An error occured while creating a request with the client", "Error Details", map[string]any{
			"Error":   err,
			"Context": ctx,
			"Handler": "IntializePaystackSubscription",
		})
		return PaystackInitializationResponse{}, fmt.Errorf("failed to create subscription initialization request: %v", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.apiSecretKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		slog.Error("An error occured while sending a request with the client", "Error Details", map[string]any{
			"Error":   err,
			"Context": ctx,
			"Handler": "IntializePaystackSubscription",
		})
		return PaystackInitializationResponse{}, fmt.Errorf("failed to send subscription initialization request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error("Http status code is not 200", "Error Details", map[string]any{
			"Error":        resp.Status,
			"Context":      ctx,
			"ResponseBody": resp.Body,
			"Handler":      "IntializePaystackSubscription",
		})
		return PaystackInitializationResponse{}, fmt.Errorf("failed to initialize subscription: %s", resp.Status)
	}

	var initResp PaystackInitializationResponse
	if err := json.NewDecoder(resp.Body).Decode(&initResp); err != nil {
		slog.Error("Failed to decode subscription initialization response", "Error Details", map[string]any{
			"Error":        err,
			"Context":      ctx,
			"ResponseBody": resp.Body,
			"Handler":      "IntializePaystackSubscription",
		})
		return PaystackInitializationResponse{}, fmt.Errorf("failed to decode subscription initialization response: %v", err)
	}

	if !initResp.Status {
		slog.Error("Subscription initialization failed", "Error Details", map[string]any{
			"Error":        initResp.Message,
			"Context":      ctx,
			"ResponseBody": resp.Body,
			"Handler":      "IntializePaystackSubscription",
		})
		return PaystackInitializationResponse{}, fmt.Errorf("subscription initialization failed: %s", initResp.Message)
	}
	return initResp, nil
}

func (p *PaystackService) SuscribeToProPlanViaPaystack(ctx context.Context, suscriberEmail, planCode string) error {
	url := "https://api.paystack.co/subscription"

	payload := &PaystackSubscriptionPayload{
		SuscriberEmail: suscriberEmail,
		PlanCode:       planCode,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Failed to marshal subscription payload", "Error Details", map[string]any{
			"Error":   err,
			"Context": ctx,
			"Handler": "SuscribeToProPlanViaPaystack",
		})
		return fmt.Errorf("failed to marshal subscription payload: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		slog.Error("Failed to create subscription request", "Error Details", map[string]any{
			"Error":   err,
			"Context": ctx,
			"Handler": "SuscribeToProPlanViaPaystack",
		})
		return fmt.Errorf("failed to create subscription request: %v", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.apiSecretKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send subscription request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to subscribe to pro plan via paystack: %s", resp.Status)
	}

	return nil
}

func (p *PaystackService) VerifyPaystackSignature(payload []byte, signature string) bool {
	h := hmac.New(sha512.New, []byte(p.apiSecretKey))
	h.Write(payload)
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

type PaystackVerifyResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Status    string `json:"status"`
		Reference string `json:"reference"`
		Amount    int64  `json:"amount"`
		Currency  string `json:"currency"`
	} `json:"data"`
}

func (p *PaystackService) VerifyTransaction(ctx context.Context, reference string) (*PaystackVerifyResponse, error) {
	url := fmt.Sprintf("https://api.paystack.co/transaction/verify/%s", reference)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create verify request: %v", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.apiSecretKey))

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send verify request: %v", err)
	}
	defer resp.Body.Close()

	var result PaystackVerifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode verify response: %v", err)
	}

	if resp.StatusCode != http.StatusOK || !result.Status {
		return nil, fmt.Errorf("paystack verify failed: %s", result.Message)
	}

	return &result, nil
}

func (p *PaystackService) DisableSubscription(ctx context.Context, subscriptionCode string) error {
	getReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.paystack.co/subscription/"+subscriptionCode, nil)
	if err != nil {
		return fmt.Errorf("failed to build fetch subscription request: %v", err)
	}
	getReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.apiSecretKey))

	getResp, err := p.client.Do(getReq)
	if err != nil {
		return fmt.Errorf("failed to fetch subscription: %v", err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch subscription returned %s", getResp.Status)
	}

	var fetchedData struct {
		Status bool `json:"status"`
		Data   struct {
			EmailToken string `json:"email_token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(getResp.Body).Decode(&fetchedData); err != nil || !fetchedData.Status || fetchedData.Data.EmailToken == "" {
		return fmt.Errorf("could not read the subscription email token")
	}

	body, _ := json.Marshal(map[string]string{"code": subscriptionCode, "token": fetchedData.Data.EmailToken})
	postReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.paystack.co/subscription/disable", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to build disable request: %v", err)
	}
	postReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.apiSecretKey))
	postReq.Header.Set("Content-Type", "application/json")

	postResp, err := p.client.Do(postReq)
	if err != nil {
		return fmt.Errorf("failed to disable subscription: %v", err)
	}
	defer postResp.Body.Close()
	if postResp.StatusCode != http.StatusOK {
		return fmt.Errorf("disable subscription returned %s", postResp.Status)
	}
	return nil
}
