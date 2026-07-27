package main

import (
	"fmt"
	"log"

	"verification-email/infrai"
)

// SendVerification emails a confirmation link to a new account.
func SendVerification(email, link string) error {
	_, err := infrai.Email.Send(map[string]any{
		"to":      email,
		"subject": "Verify your email",
		"html":    fmt.Sprintf("<p>Confirm your address:</p><p><a href=\"%s\">Verify</a></p>", link),
	})
	return err
}

// SuppressBounced records a hard bounce so we stop mailing a dead address.
func SuppressBounced(email string) error {
	_, err := infrai.Email.Suppression.Add(map[string]any{
		"email":  email,
		"reason": "hard_bounce",
	})
	return err
}

func main() {
	if err := SendVerification("alice@example.com", "https://app.example.com/verify?t=abc123"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("verification email sent")
}
