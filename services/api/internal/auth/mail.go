package auth

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

type Message struct {
	To       string    `json:"to"`
	Template string    `json:"template"`
	Subject  string    `json:"subject"`
	Text     string    `json:"text"`
	SentAt   time.Time `json:"sent_at"`
}

// Mailer delivers transactional email. No provider is chosen yet
// (docs/engineering/ARCHITECTURE.md); DevMailer stands in during development.
type Mailer interface {
	Send(ctx context.Context, m Message) error
}

// DevMailer logs messages and keeps the latest ones in memory so a developer
// can open verification and reset links locally. Never use it in production:
// it writes links (which act as credentials) to the log.
type DevMailer struct {
	mu   sync.Mutex
	last []Message
}

func (d *DevMailer) Send(_ context.Context, m Message) error {
	m.SentAt = time.Now().UTC()
	d.mu.Lock()
	d.last = append(d.last, m)
	if len(d.last) > 50 {
		d.last = d.last[len(d.last)-50:]
	}
	d.mu.Unlock()
	slog.Info("dev email", "to", m.To, "template", m.Template, "text", m.Text)
	return nil
}

// Recent returns the newest messages first, optionally filtered by recipient.
func (d *DevMailer) Recent(to string) []Message {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []Message
	for i := len(d.last) - 1; i >= 0; i-- {
		if to == "" || d.last[i].To == to {
			out = append(out, d.last[i])
		}
	}
	return out
}

// Copy is interface text, written in both languages; no research content.
func verifyEmailMessage(to, locale, link string) Message {
	if locale == "en" {
		return Message{To: to, Template: "verify_email", Subject: "Confirm your FURSA email",
			Text: fmt.Sprintf("Confirm your email address to finish setting up FURSA:\n\n%s\n\nThis link works once and expires in 24 hours. If you did not sign up, ignore this email.", link)}
	}
	return Message{To: to, Template: "verify_email", Subject: "أكّد بريدك الإلكتروني في فرصة",
		Text: fmt.Sprintf("أكّد عنوان بريدك الإلكتروني لإكمال إعداد حسابك في فرصة:\n\n%s\n\nيعمل هذا الرابط مرة واحدة وتنتهي صلاحيته خلال 24 ساعة. إذا لم تنشئ حساباً، فتجاهل هذه الرسالة.", link)}
}

func resetPasswordMessage(to, locale, link string) Message {
	if locale == "en" {
		return Message{To: to, Template: "reset_password", Subject: "Reset your FURSA password",
			Text: fmt.Sprintf("Use this link to choose a new password:\n\n%s\n\nIt works once and expires in 1 hour. Resetting signs you out on every device. If you did not ask for this, ignore this email.", link)}
	}
	return Message{To: to, Template: "reset_password", Subject: "إعادة تعيين كلمة المرور في فرصة",
		Text: fmt.Sprintf("استخدم هذا الرابط لاختيار كلمة مرور جديدة:\n\n%s\n\nيعمل مرة واحدة وتنتهي صلاحيته خلال ساعة. ستُسجَّل خارج حسابك على جميع الأجهزة. إذا لم تطلب ذلك، فتجاهل هذه الرسالة.", link)}
}

func alreadyRegisteredMessage(to, appURL string) Message {
	return Message{To: to, Template: "already_registered", Subject: "FURSA sign-up attempt | محاولة تسجيل في فرصة",
		Text: fmt.Sprintf("Someone tried to create a FURSA account with this email, which already has one. To sign in or reset your password, go to %s\n\nحاول أحدهم إنشاء حساب في فرصة بهذا البريد، وهو مسجّل مسبقاً. لتسجيل الدخول أو إعادة تعيين كلمة المرور، انتقل إلى %s", appURL, appURL)}
}

func InviteMessage(to, workspace, link string) Message {
	return Message{To: to, Template: "invite", Subject: "FURSA workspace invitation | دعوة إلى مساحة عمل في فرصة",
		Text: fmt.Sprintf("You have been invited to join the FURSA workspace \"%s\":\n%s\n\nتمت دعوتك للانضمام إلى مساحة العمل \"%s\" في فرصة:\n%s\n\nThe link expires in 7 days. | تنتهي صلاحية الرابط خلال 7 أيام.", workspace, link, workspace, link)}
}
