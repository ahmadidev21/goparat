package mails

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
)

type VerificationCode struct {
	Code string
}

func (m VerificationCode) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: "کد فعال‌سازی حساب Goparat",

		HTML: fmt.Sprintf(`
			<div style="font-family: Arial, sans-serif; direction: rtl; text-align: center;">
				<h2>فعال‌سازی حساب کاربری</h2>

				<p>برای فعال‌سازی حساب خود، کد زیر را وارد کنید:</p>

				<h1 style="letter-spacing: 8px; color: #2563eb;">
					%s
				</h1>

				<p>این کد تا ۱۰ دقیقه اعتبار دارد.</p>

				<p>اگر شما درخواست ثبت‌نام نداده‌اید، این ایمیل را نادیده بگیرید.</p>
			</div>
		`, m.Code),

		Text: fmt.Sprintf(
			"کد فعال‌سازی حساب Goparat: %s\nاین کد تا ۱۰ دقیقه اعتبار دارد.",
			m.Code,
		),
	}
}
