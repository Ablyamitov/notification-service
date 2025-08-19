package settings

import (
	"fmt"
	"strings"
)

var smtpSettings = map[string]struct {
	Host string
	Port int
}{
	"gmail.com":   {"smtp.gmail.com", 587},
	"yandex.ru":   {"smtp.yandex.ru", 465},
	"outlook.com": {"smtp.office365.com", 587},
	"mail.ru":     {"smtp.mail.ru", 465},
}

func GetSMTPSettings(email string) (string, int, error) {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("invalid email")
	}
	domain := parts[1]
	if settings, ok := smtpSettings[domain]; ok {
		return settings.Host, settings.Port, nil
	}
	return "", 0, fmt.Errorf("unknown smtp settings for domain %s", domain)
}
