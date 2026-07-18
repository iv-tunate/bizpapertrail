package models

type PaystackWebhookPayload struct {
    Event string `json:"event"`
    Data  struct {
        Reference string `json:"reference"` 
        Amount    int64  `json:"amount"`    
        Currency  string `json:"currency"`
        Status    string `json:"status"` 

        Metadata map[string]any `json:"metadata"`
        
        Customer struct {
            Email string `json:"email"`
        } `json:"customer"`
        Plan struct {
            PlanCode string `json:"plan_code"`
            Interval string `json:"interval"`
        } `json:"plan"`
        SubscriptionCode string `json:"subscription_code"`
        NextPaymentDate  string `json:"next_payment_date"`
    } `json:"data"`
}