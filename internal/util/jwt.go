package util

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/smtp"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// TokenPayload is the payload we store in token (keeps small and explicit)
type TokenPayload struct {
	UserID       int
	Email        string
	Role         string
	CompanyID    int
	IsSuperAdmin bool
}

// secrets are read from env with sensible dev defaults (override in production)
var (
	jwtSecret     = []byte(getEnv("JWT_SECRET", "replace-me-change-in-prod"))
	refreshSecret = []byte(getEnv("REFRESH_SECRET", "replace-me-refresh-in-prod"))
)

// Get env helper with fallback
func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

//
// JWT helpers (unchanged)
//
func GenerateToken(payload TokenPayload, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id":       payload.UserID,
		"email":         payload.Email,
		"role":          payload.Role,
		"company_id":    payload.CompanyID,
		"is_superadmin": payload.IsSuperAdmin,
		"exp":           time.Now().Add(duration).Unix(),
		"iat":           time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func ParseToken(tokenStr string) (*TokenPayload, error) {
	if tokenStr == "" {
		return nil, errors.New("empty token")
	}

	tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		// ensure signing method
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecret, nil
	})
	if err != nil || !tok.Valid {
		return nil, err
	}

	m, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	payload := &TokenPayload{}
	if v, ok := m["user_id"].(float64); ok {
		payload.UserID = int(v)
	}
	if s, ok := m["email"].(string); ok {
		payload.Email = s
	}
	if s, ok := m["role"].(string); ok {
		payload.Role = s
	}
	if v, ok := m["company_id"].(float64); ok {
		payload.CompanyID = int(v)
	}
	if b, ok := m["is_superadmin"].(bool); ok {
		payload.IsSuperAdmin = b
	}

	return payload, nil
}

func GenerateAccessToken(p TokenPayload, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id":       p.UserID,
		"email":         p.Email,
		"role":          p.Role,
		"company_id":    p.CompanyID,
		"is_superadmin": p.IsSuperAdmin,
		"exp":           time.Now().Add(duration).Unix(),
		"typ":           "access",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func GenerateRefreshToken(userID int, duration time.Duration) (string, string, error) {
	jti := uuid.NewString()
	claims := jwt.MapClaims{
		"user_id": userID,
		"jti":     jti,
		"exp":     time.Now().Add(duration).Unix(),
		"typ":     "refresh",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(refreshSecret)
	return signed, jti, err
}

func ValidateAccessToken(tokenStr string) (jwt.MapClaims, error) {
	if tokenStr == "" {
		return nil, errors.New("token empty")
	}
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

func ValidateRefreshToken(tokenStr string) (int, string, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return refreshSecret, nil
	})
	if err != nil {
		return 0, "", err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		uidFloat, ok := claims["user_id"].(float64)
		if !ok {
			return 0, "", errors.New("invalid user id in refresh token")
		}
		userID := int(uidFloat)
		jti, _ := claims["jti"].(string)
		return userID, jti, nil
	}
	return 0, "", errors.New("invalid refresh token")
}

//
// Verification helpers - 6-digit code generation & email sending
//

// GenerateVerificationCode returns a zero-padded 6-digit numeric code as a string (e.g. "034291").
func GenerateVerificationCode() string {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		// fallback to uuid substring (rare)
		return uuid.NewString()[:6]
	}
	return fmt.Sprintf("%06d", n.Int64())
}

// SendVerificationEmail sends either a numeric code or a verification link.
// Priority:
// 1) If SENDGRID_API_KEY is set -> use SendGrid v3 API
// 2) Else if SMTP_HOST/SMTP_USER/SMTP_PASS are set -> use SMTP
// 3) Else -> log to stdout (dev)
func SendVerificationEmail(toEmail, token string) error {
	appURL := getEnv("APP_URL", "http://localhost:5173")

	// detect 6-digit numeric codes and send code message; otherwise send link
	isSixDigit := false
	if len(token) == 6 {
		isSixDigit = true
		for i := 0; i < 6; i++ {
			ch := token[i]
			if ch < '0' || ch > '9' {
				isSixDigit = false
				break
			}
		}
	}

	var subject, body string
	if isSixDigit {
		subject = "Your verification code"
		body = fmt.Sprintf("Your verification code is: %s\n\nEnter this code in the app to verify your account.\nIf you did not request this, ignore this email.", token)
	} else {
		link := fmt.Sprintf("%s/verify?token=%s", appURL, token)
		subject = "Verify your email"
		body = fmt.Sprintf("Click the link to verify your account:\n\n%s\n\nIf you did not register, ignore this email.", link)
	}

	// 1) SendGrid
	if sgKey := os.Getenv("SENDGRID_API_KEY"); sgKey != "" {
		from := getEnv("SENDGRID_FROM", os.Getenv("SMTP_FROM"))
		if from == "" {
			// very small fallback
			from = "no-reply@" + getEnv("APP_HOST", "localhost")
		}

		sgPayload := map[string]interface{}{
			"personalizations": []map[string]interface{}{
				{
					"to": []map[string]string{
						{"email": toEmail},
					},
				},
			},
			"from": map[string]string{"email": from},
			"subject": subject,
			"content": []map[string]string{
				{
					"type":  "text/plain",
					"value": body,
				},
			},
		}
		b, _ := json.Marshal(sgPayload)
		req, _ := http.NewRequest("POST", "https://api.sendgrid.com/v3/mail/send", bytes.NewBuffer(b))
		req.Header.Set("Authorization", "Bearer "+sgKey)
		req.Header.Set("Content-Type", "application/json")
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("sendgrid send failed: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}
		return fmt.Errorf("sendgrid returned status %d", resp.StatusCode)
	}

	// 2) SMTP
	smtpHost := os.Getenv("SMTP_HOST")
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASS")
	if smtpHost != "" && smtpUser != "" && smtpPass != "" {
		smtpPort := getEnv("SMTP_PORT", "587")
		from := getEnv("SMTP_FROM", smtpUser)

		msg := []byte("To: " + toEmail + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"\r\n" +
			body + "\r\n")

		addr := smtpHost + ":" + smtpPort
		auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)
		if err := smtp.SendMail(addr, auth, from, []string{toEmail}, msg); err != nil {
			return fmt.Errorf("smtp send failed: %w", err)
		}
		return nil
	}

	// 3) fallback — dev mode: log to stdout
	fmt.Printf("Verification for %s: %s\n", toEmail, body)
	return nil
}
