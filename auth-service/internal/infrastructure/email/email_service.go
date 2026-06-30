package email

import (
	"context"
	"fmt"
	"log"

	"github.com/vela-platform/auth-service/internal/domain/services"
	"github.com/vela-platform/auth-service/internal/infrastructure/config"
	"gopkg.in/gomail.v2"
)

type emailService struct {
	cfg    config.EmailConfig
	dialer *gomail.Dialer
}

func NewEmailService(cfg config.EmailConfig) services.EmailService {
	return &emailService{
		cfg:    cfg,
		dialer: gomail.NewDialer("smtp.sendgrid.net", 587, "apikey", cfg.APIKey),
	}
}

func (s *emailService) SendWelcomeEmail(ctx context.Context, email, username, displayName string) error {
	if s.cfg.UseMock {
		log.Printf("[MOCK] Welcome email to %s: username=%s, displayName=%s", email, username, displayName)
		return nil
	}

	subject := fmt.Sprintf("Welcome to Vela, %s!", displayName)
	body := fmt.Sprintf(`<html><body><h1>Welcome to Vela, %s!</h1><p>Your account has been created successfully.</p><p>Username: %s</p><p>If you have any questions, contact us at %s</p></body></html>`, displayName, username, s.cfg.SupportEmail)

	return s.send(email, subject, body)
}

func (s *emailService) SendPasswordResetEmail(ctx context.Context, email, resetLink string) error {
	if s.cfg.UseMock {
		log.Printf("[MOCK] Password reset email to %s: link=%s", email, resetLink)
		return nil
	}

	subject := "Reset your Vela password"
	body := fmt.Sprintf(`<html><body><h1>Password Reset</h1><p>Click the link below to reset your password:</p><a href="%s">Reset Password</a><p>This link expires in 30 minutes.</p><p>If you didn't request this, ignore this email.</p></body></html>`, resetLink)

	return s.send(email, subject, body)
}

func (s *emailService) Send2FACodeEmail(ctx context.Context, email, code string) error {
	if s.cfg.UseMock {
		log.Printf("[MOCK] 2FA code email to %s: code=%s", email, code)
		return nil
	}

	subject := "Your Vela 2FA verification code"
	body := fmt.Sprintf(`<html><body><h1>Your verification code</h1><p style="font-size:24px;font-weight:bold;">%s</p><p>This code expires in 10 minutes.</p><p>If you didn't request this, ignore this email.</p></body></html>`, code)

	return s.send(email, subject, body)
}

func (s *emailService) send(to, subject, body string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", fmt.Sprintf("%s <%s>", s.cfg.FromName, s.cfg.FromEmail))
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	if err := s.dialer.DialAndSend(m); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}
	return nil
}
