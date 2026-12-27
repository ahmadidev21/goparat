package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/mail"
)

type MailProbe struct {
	to string
}

func (*MailProbe) Name() string {
	return "mail:probe"
}

func (*MailProbe) Description() string {
	return "Send a test email using the configured mailer"
}

func (cmd *MailProbe) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.to, "to", "", "Recipient email address")
}

func (cmd *MailProbe) Run(ctx context.Context, c *console.Console) error {
	if cmd.to == "" {
		return fmt.Errorf("recipient is required: --to=email@example.com")
	}

	err := mail.To(mail.Addr(cmd.to)).Send(ctx, mail.Message{
		Subject: "Goparat Gmail Test",
		HTML:    `<h2>Goparat Gmail Test</h2><p>Your Gmail SMTP transport is working.</p>`,
		Text:    "Your Gmail SMTP transport is working.",
	})
	if err != nil {
		return err
	}

	c.Success("Test email sent successfully.")
	return nil
}
