package mailer

type BrevoRecipient struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type BrevoAttachment struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type BrevoPayload struct {
	Sender      BrevoRecipient    `json:"sender"`
	To          []BrevoRecipient  `json:"to"`
	Subject     string            `json:"subject"`
	HtmlContent string            `json:"htmlContent"`
	Attachments []BrevoAttachment `json:"attachment,omitempty"`
}
