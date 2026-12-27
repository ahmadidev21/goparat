package mailers

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"time"

	"go.laravel.com/mail"
)

type Gmail struct {
	Host     string
	Port     int
	Username string
	Password string
}

func (g *Gmail) Send(ctx context.Context, email *mail.Email) error {
	if email == nil {
		return fmt.Errorf("gmail: email is nil")
	}

	if g.Host == "" || g.Username == "" || g.Password == "" {
		return fmt.Errorf("gmail: SMTP configuration is incomplete")
	}

	if email.From.Email == "" {
		return fmt.Errorf("gmail: sender address is empty")
	}

	// Collect all envelope recipients.
	recipients := make([]string, 0,
		len(email.To)+len(email.CC)+len(email.BCC),
	)

	for _, group := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, address := range group {
			if address.Email != "" {
				recipients = append(recipients, address.Email)
			}
		}
	}

	if len(recipients) == 0 {
		return fmt.Errorf("gmail: no recipients specified")
	}

	// Convert the Laravel Go email to RFC 5322 MIME.
	message, err := email.MIME(ctx)
	if err != nil {
		return fmt.Errorf("gmail: build MIME message: %w", err)
	}

	address := net.JoinHostPort(g.Host, strconv.Itoa(g.Port))

	// Connect using the request/job context.
	dialer := net.Dialer{Timeout: 15 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("gmail: connect: %w", err)
	}
	defer conn.Close()

	// Close the connection if the context is cancelled.
	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer stop()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, g.Host)
	if err != nil {
		return fmt.Errorf("gmail: create SMTP client: %w", err)
	}
	defer client.Close()

	// Gmail SMTP on port 587 requires STARTTLS.
	tlsConfig := &tls.Config{
		ServerName: g.Host,
		MinVersion: tls.VersionTLS12,
	}

	if err := client.StartTLS(tlsConfig); err != nil {
		return fmt.Errorf("gmail: STARTTLS: %w", err)
	}

	// Authenticate with Google's App Password.
	auth := smtp.PlainAuth("", g.Username, g.Password, g.Host)

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("gmail: authentication: %w", err)
	}

	if err := client.Mail(email.From.Email); err != nil {
		return fmt.Errorf("gmail: set sender: %w", err)
	}

	for _, recipient := range recipients {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("gmail: set recipient %s: %w", recipient, err)
		}
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("gmail: begin message data: %w", err)
	}

	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("gmail: write message: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("gmail: finish message: %w", err)
	}

	return nil
}
