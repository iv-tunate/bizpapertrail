package subscription

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type PaystackService struct {
	apiSecretKey string
	client       *http.Client
}

type PaystackSubscriptionPayload struct{
	SuscriberEmail string `json:"customer"`
	PlanCode string	`json:"plan"`
}

type PaystackInitializationRequest struct {
	Email        string `json:"email"`
	PlanCode   string `json:"plan"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

type PaystackInitializationResponse struct {
	Status   bool   `json:"status"`
	Message  string `json:"message"`
	Data     struct {
		AuthorizationURL string `json:"authorization_url"`
		AccessCode       string `json:"access_code"`
		Reference        string `json:"reference"`
		Plan             string `json:"plan"`
		Customer         struct {
			ID        int    `json:"id"`
			Email     string `json:"email"`
		}
	}
}

func NewPaystackService() (*PaystackService, error){
	apiKey := os.Getenv("PAYSTACK_SECRET_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("failed to get paystack secret key")
	}

	secretKey := fmt.Sprintf("Bearer %s", apiKey)	
	return  &PaystackService{
		apiSecretKey: secretKey,
		client: &http.Client{
			Timeout: time.Second * 10,
			Transport: &http.Transport{
				MaxIdleConns: 100,
				MaxIdleConnsPerHost: 20,
				IdleConnTimeout: 90 * time.Second,
			},
		},
	}, nil
}

func(p *PaystackService)IntializePaystackSubscription(ctx context.Context, payload *PaystackInitializationRequest) (PaystackInitializationResponse, error){
	url := "https://api.paystack.co/transaction/initialize"

	body, err := json.Marshal(payload)
	if err != nil {
		return PaystackInitializationResponse{}, fmt.Errorf("failed to marshal subscription payload: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil{
		return PaystackInitializationResponse{}, fmt.Errorf("failed to create subscription initialization request: %v", err)
	}
	req.Header.Set("Authorization", p.apiSecretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil{
		return PaystackInitializationResponse{}, fmt.Errorf("failed to send subscription initialization request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return PaystackInitializationResponse{}, fmt.Errorf("failed to initialize subscription: %s", resp.Status)
	}

	var initResp PaystackInitializationResponse
	if err := json.NewDecoder(resp.Body).Decode(&initResp); err != nil{
		return PaystackInitializationResponse{}, fmt.Errorf("failed to decode subscription initialization response: %v", err)
	}

	if !initResp.Status {
		return PaystackInitializationResponse{}, fmt.Errorf("subscription initialization failed: %s", initResp.Message)
	}
	return initResp, nil
}

func (p *PaystackService)SuscribeToProPlanViaPaystack(ctx context.Context, suscriberEmail, planCode string) error{
	url := "https://api.paystack.co/subscription"

	payload := &PaystackSubscriptionPayload{
		SuscriberEmail: suscriberEmail,
		PlanCode:       planCode,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal subscription payload: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to create subscription request: %v", err)
	}

	req.Header.Set("Authorization", p.apiSecretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil{
		return fmt.Errorf("failed to send subscription request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to subscribe to pro plan via paystack: %s", resp.Status)
	}

	return nil
}

func (p *PaystackService) VerifyPaystackSignature(payload []byte, signature string) bool{
	h := hmac.New(sha512.New, []byte(p.apiSecretKey))
	h.Write(payload)
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	return  hmac.Equal([]byte(signature), []byte(expectedSignature)) 
}