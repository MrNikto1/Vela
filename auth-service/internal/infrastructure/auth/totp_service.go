package auth

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

type totpService struct {
	issuer  string
	digits  otp.Digits
	period  uint
}

func NewTOTPService(issuer string) *totpService {
	return &totpService{
		issuer:  issuer,
		digits:  otp.Digits(6),
		period:  30,
	}
}

func (s *totpService) GenerateSecret(email string) (secret, qrCodeURL string) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      s.issuer,
		AccountName: email,
		Period:      s.period,
		SecretSize:  20,
		Digits:      s.digits,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to generate TOTP key: %v", err))
	}
	return key.Secret(), key.URL()
}

func (s *totpService) VerifyCode(secret, code string) bool {
	valid, err := totp.ValidateCustom(code, secret, time.Now().UTC(), totp.ValidateOpts{
		Period:    s.period,
		Digits:    s.digits,
		Skew:      2,
		Algorithm: otp.AlgorithmSHA1,
	})
	if err != nil {
		return false
	}
	return valid
}

func (s *totpService) GenerateBackupCodes() []string {
	codes := make([]string, 10)
	for i := range codes {
		part1 := rand.Intn(9000) + 1000
		part2 := rand.Intn(9000) + 1000
		codes[i] = fmt.Sprintf("%04d-%04d", part1, part2)
	}
	return codes
}
