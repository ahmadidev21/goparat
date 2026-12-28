package mails

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/mail"
)

type VerificationCode struct {
	Code string
	TTL  time.Duration
}

func (m VerificationCode) Build(ctx context.Context) mail.Message {
	ttlText := formatTTL(m.TTL)

	return mail.Message{
		Subject: "کد فعال‌سازی حساب Goparat",

		HTML: fmt.Sprintf(`
			<div style="font-family: Arial, sans-serif; direction: rtl; text-align: center;">
				<h2>فعال‌سازی حساب کاربری</h2>

				<p>برای فعال‌سازی حساب خود، کد زیر را وارد کنید:</p>

				<h1 style="letter-spacing: 8px; color: #2563eb;">
					%s
				</h1>

				<p>این کد تا %s اعتبار دارد.</p>

				<p>اگر شما درخواست ثبت‌نام نداده‌اید، این ایمیل را نادیده بگیرید.</p>
			</div>
		`, m.Code, ttlText),

		Text: fmt.Sprintf(
			"کد فعال‌سازی حساب Goparat: %s\nاین کد تا %s اعتبار دارد.",
			m.Code,
			ttlText,
		),
	}
}

func formatTTL(ttl time.Duration) string {
	seconds := int64(ttl / time.Second)

	if seconds >= 3600 && seconds%3600 == 0 {
		return fmt.Sprintf("%d ساعت", seconds/3600)
	}

	if seconds >= 60 && seconds%60 == 0 {
		return fmt.Sprintf("%d دقیقه", seconds/60)
	}

	return fmt.Sprintf("%d ثانیه", seconds)
}
