package service

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"github.com/Ablyamitov/notification-service/internal/dto"
	"github.com/Ablyamitov/notification-service/internal/encryption"
	"github.com/Ablyamitov/notification-service/internal/entity"
	emailerrors "github.com/Ablyamitov/notification-service/internal/errors"
	"github.com/Ablyamitov/notification-service/internal/repository"
	"github.com/Ablyamitov/notification-service/internal/settings"
	"github.com/golang-jwt/jwt/v5"
)

var verificationCodes = make(map[string]string)
var sendCodeMu sync.Mutex

type EmailService struct {
	BotMailFrom           string
	BotMailPassword       string
	BotSmtpHost           string
	BotSmtpPort           string
	UserProfileRepository repository.UserProfileRepository
	PasswordKey           string
	ConfirmEmailLinkKey   string
}

func NewEmailService(userProfileRepository repository.UserProfileRepository,
	botMailFrom, botMailPassword, botSmtpHost, botSmtpPort,
	passwordKey, confirmEmailLinkKey string) *EmailService {
	es := &EmailService{
		BotMailFrom:           botMailFrom,
		BotMailPassword:       botMailPassword,
		BotSmtpHost:           botSmtpHost,
		BotSmtpPort:           botSmtpPort,
		UserProfileRepository: userProfileRepository,
		PasswordKey:           passwordKey,
		ConfirmEmailLinkKey:   confirmEmailLinkKey,
	}
	return es
}

func (s *EmailService) HandleEventNotification(event dto.EventWithUsersDTO) error {
	userIDs := make([]int, len(event.UserIDs))
	for i, id := range event.UserIDs {
		userIDs[i] = int(id)
	}
	return s.SendEventNotification(userIDs, &event.Event)
}

func (s *EmailService) ConfirmEmail(token string) error {
	email, err := validateEmailConfirmationToken(s.ConfirmEmailLinkKey, token)
	if err != nil {
		return fmt.Errorf("неверный токен")
	}
	userProfile, err := s.UserProfileRepository.GetByEmail(email)
	if err != nil {
		return fmt.Errorf("ошибка сервера")
	}
	userProfile.IsConfirmed = true
	userProfile.ReceiveEmail = true
	err = s.UserProfileRepository.Update(userProfile)
	if err != nil {
		log.Println("update ошибка БД: ", err)
		return fmt.Errorf("ошибка сервера")
	}
	return nil
}

func (s *EmailService) ProcessEmail(email string, smtpPassword string, userChatID int64) error {
	userProfile, err := s.UserProfileRepository.GetByUserChatID(int(userChatID))

	if err != nil {
		log.Printf("ошибка сервера: %v", err)
		return emailerrors.ServerErr

	}
	//if strings.EqualFold(userProfile.Email, email) {
	//	log.Println("пользователь с таким email уже зарегистрирован")
	//	return emailerrors.AlreadyExist
	//}
	userProfile.Email = email
	userProfile.Password = ""
	userProfile.SmtpHost = ""
	userProfile.SmtpPort = 0
	userProfile.ReceiveEmail = false
	userProfile.IsConfirmed = false

	if smtpPassword != "" {
		encodedPassword, err := encryption.EncryptPassword(s.PasswordKey, smtpPassword)
		if err != nil {
			log.Println("ошибка шифрования пароля: ", err)
			return emailerrors.ServerErr
		}
		smtpHost, smtpPort, err := settings.GetSMTPSettings(email)
		if err != nil {
			log.Printf("ошибка извлечения smtp конфигурации: %v", err)
			return emailerrors.ServerErr
		}
		userProfile.Password = encodedPassword
		userProfile.SmtpHost = smtpHost
		userProfile.SmtpPort = smtpPort
		err = s.UserProfileRepository.Update(userProfile)
		if err != nil {
			log.Println("update ошибка БД: ", err)
			return emailerrors.ServerErr
		}
	}

	token, err := generateEmailConfirmationToken(s.ConfirmEmailLinkKey, email)
	if err != nil {
		log.Printf("не удалось сгенерировать токен: %v", err)
		return emailerrors.ServerErr
	}

	//confirmationLink := fmt.Sprintf("https://organizerbot.dev.stagingmonster.com/#/confirm-email?token=%s", token)
	confirmationLink := fmt.Sprintf("https://organizerbot.dev.stagingmonster.com/confirm-email?token=%s", token)
	subject := "Подтверждение email"
	body := fmt.Sprintf(`
		<p>Для подтверждения вашего email, перейдите по следующей ссылке:</p>
		<p><a href="%s">%s</a></p>
	`, confirmationLink, confirmationLink)
	err = s.sendEmail(email, s.BotMailFrom, s.BotMailPassword, s.BotSmtpHost, s.BotSmtpPort, subject, body)
	if err != nil {
		return emailerrors.ServerErr
	}
	return nil
}

func (s *EmailService) VerifyCode(email, code string) error {

	sendCodeMu.Lock()
	validCode, exists := verificationCodes[email]
	sendCodeMu.Unlock()
	if !exists || validCode != code {
		return fmt.Errorf("неверный код")
	}
	delete(verificationCodes, email)
	return nil
}

func (s *EmailService) SendCode(email string) error {
	code := generateCode()

	sendCodeMu.Lock()
	verificationCodes[email] = code
	sendCodeMu.Unlock()

	subject := "Ваш код подтверждения"
	body := fmt.Sprintf("Ваш код: %s\r\n", code)
	err := s.sendEmail(email, s.BotMailFrom, s.BotMailPassword, s.BotSmtpHost, s.BotSmtpPort, subject, body)
	if err != nil {
		return err
	}
	return nil
}

func (s *EmailService) sendEmail(to, from, password, smtpHost string, smtpPort string, subject, body string) error {
	auth := smtp.PlainAuth("", from, password, smtpHost)
	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)
	var sb strings.Builder
	sb.WriteString("MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\r\n")
	sb.WriteString("To: " + to + "\r\n")
	sb.WriteString("Subject: " + subject + "\r\n\r\n")
	sb.WriteString(body)
	message := sb.String()
	err := smtp.SendMail(addr, auth, from, []string{to}, []byte(message))
	if err != nil {
		return fmt.Errorf("не удалось отправить email")
	}

	log.Println("E-mail отправлен:", to)
	return nil
}

func (s *EmailService) CreateUserProfile(userChatID int) error {

	err := s.UserProfileRepository.Add(userChatID)
	if err != nil {
		log.Printf("error to create user profile: %v", err)
		return fmt.Errorf("error to create user profile: %v", err)
	}
	return nil
}

func (s *EmailService) SetUserProfile(userChatID int, email string, password string) error {
	encryptedPassword, err := encryption.EncryptPassword(s.PasswordKey, password)
	if err != nil {
		log.Println("error encrypting password:", err)
		return err
	}
	smtpHost, smtpPort, err := settings.GetSMTPSettings(email)
	if err != nil {
		log.Printf("error to getting smtp settings: %v", err)
		return err
	}
	userProfile := entity.UserProfile{
		UserChatID:   userChatID,
		Email:        email,
		Password:     encryptedPassword,
		SmtpHost:     smtpHost,
		SmtpPort:     smtpPort,
		ReceiveEmail: true,
	}
	err = s.UserProfileRepository.Update(userProfile)
	if err != nil {
		log.Printf("error to add user profile: %v", err)
		return err
	}
	return nil
}

func (s *EmailService) UpdateUserProfileReceiveEmail(userChatID int) (bool, error) {
	userProfile, err := s.UserProfileRepository.GetByUserChatID(userChatID)
	if err != nil {
		return false, err
	}
	if userProfile.Email == "" {
		return false, emailerrors.NotExist
	}
	userProfile.ReceiveEmail = !userProfile.ReceiveEmail
	err = s.UserProfileRepository.Update(userProfile)
	if err != nil {
		return false, err
	}
	return userProfile.ReceiveEmail, nil
}

func (s *EmailService) SendEventNotification(toUserIDs []int, event *dto.Event) error {
	toEmails, err := s.UserProfileRepository.GetReceivedAndConfirmedEmailsByUserChatIDs(toUserIDs)
	if err != nil {
		return err
	}
	log.Printf("toUserIDs=%v, toEmails=%v", toUserIDs, toEmails)
	auth := smtp.PlainAuth("", s.BotMailFrom, s.BotMailPassword, s.BotSmtpHost)
	addr := fmt.Sprintf("%s:%s", s.BotSmtpHost, s.BotSmtpPort)

	var sb strings.Builder
	sb.WriteString("MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\r\n")
	sb.WriteString("Subject: Новое событие!\n\n")
	if event.URL != "" {
		sb.WriteString(fmt.Sprintf(`
					<p>
						<b>Название:</b> %s <br />
						<b>Начало:</b> %s <br />
						<b>Ссылка:</b> %s <br />
						<b>Перейти к сообщению:</b> %s <br />
					</p>
					<hr>`,
			event.Title,
			event.StartTime,
			event.URL,
			event.Link))
	} else {
		sb.WriteString(fmt.Sprintf(`
					<p>
						<b>Название:</b> %s <br />
						<b>Начало:</b> %s <br />
						<b>Перейти к сообщению:</b> %s <br />
					</p>
					<hr>`,
			event.Title,
			event.StartTime,
			event.Link))
	}

	message := sb.String()
	log.Printf("addr: %s\nfrom: %s\nmessage: %s", addr, s.BotMailFrom, message)
	err = smtp.SendMail(addr, auth, s.BotMailFrom, toEmails, []byte(message))
	if err != nil {
		return err
	}

	log.Println("E-mail отправлены:", toEmails)
	return nil
}

func (s *EmailService) SendEmailFromUser(to, from, password string, events []dto.Event) error {
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	auth := smtp.PlainAuth("", from, password, smtpHost)

	var sb strings.Builder

	sb.WriteString("MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\r\n")
	sb.WriteString("Subject: Мои доступные события\n\n")
	for _, event := range events {
		sb.WriteString(fmt.Sprintf(`
					<p>
						<b>Название:</b> %s <br />
						<b>Начало:</b> %s <br />
						<b>Ссылка:</b> %s <br />
						<b>Перейти к сообщению:</b> %s <br />
					</p>
					<hr>`,
			event.Title,
			event.StartTime,
			event.URL,
			event.Link))
	}

	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, []byte(sb.String()))
	if err != nil {
		return err
	}
	log.Println("E-mail отправлен:", to)
	return nil
}

func (s *EmailService) SetUpAuthToken(id int64) (string, error) {
	userProfile, err := s.UserProfileRepository.GetByUserChatID(int(id))
	if err != nil {
		return "", err
	}
	if userProfile.AuthToken == "" {
		token, err := generateAuthToken(s.ConfirmEmailLinkKey)
		if err != nil {
			return "", err
		}
		userProfile.AuthToken = token
	} else if ok, err := validateAuthToken(s.ConfirmEmailLinkKey, userProfile.AuthToken); !ok {
		if err != nil && !errors.Is(err, jwt.ErrTokenInvalidClaims) {
			return "", err
		}

		token, err := generateAuthToken(s.ConfirmEmailLinkKey)
		if err != nil {
			return "", err
		}
		userProfile.AuthToken = token

	}
	err = s.UserProfileRepository.Update(userProfile)
	if err != nil {
		return "", err
	}
	return userProfile.AuthToken, nil
}

func (s *EmailService) ValidateAuthToken(id int64, token string) error {
	userProfile, err := s.UserProfileRepository.GetByUserChatID(int(id))
	if err != nil {
		log.Printf("err to get user profile: %v", err)
		return err
	}

	if ok, err := validateAuthToken(s.ConfirmEmailLinkKey, token); !ok {
		if err != nil {
			log.Printf("err to validate token: %v", err)
			return err

		}
		token, err := generateAuthToken(s.ConfirmEmailLinkKey)
		if err != nil {
			log.Printf("err to genarete token: %v", err)
			return err
		}
		userProfile.AuthToken = token
	}
	if userProfile.AuthToken == token && int(id) == userProfile.UserChatID {
		log.Println("token and chat id is valid")
		return nil
	}
	return fmt.Errorf("error validation token")
}

func generateCode() string {
	rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}
func validateSMTPTLS(email, password, smtpHost string, smtpPort int) bool {
	addr := fmt.Sprintf("%s:%d", smtpHost, smtpPort)

	// Устанавливаем защищённое соединение
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true, // Убери, если нужен строгий сертификат
		ServerName:         smtpHost,
	}

	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		log.Println("Ошибка TLS-соединения:", err)
		return false
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, smtpHost)
	if err != nil {
		log.Println("Ошибка создания клиента SMTP:", err)
		return false
	}
	defer client.Close()

	// Аутентификация
	auth := smtp.PlainAuth("", email, password, smtpHost)
	if err := client.Auth(auth); err != nil {
		log.Println("Ошибка аутентификации SMTP:", err)
		return false
	}

	log.Println("SMTP подключение успешно!")
	return true
}
func validateSMTPSTARTTLS(email, password, smtpHost string, smtpPort int) bool {
	addr := fmt.Sprintf("%s:%d", smtpHost, smtpPort)

	// Подключаемся без TLS
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Println("Ошибка подключения:", err)
		return false
	}
	defer conn.Close()

	// Создаём SMTP-клиент
	client, err := smtp.NewClient(conn, smtpHost)
	if err != nil {
		log.Println("Ошибка создания SMTP-клиента:", err)
		return false
	}
	defer client.Close()

	// Делаем STARTTLS
	tlsConfig := &tls.Config{ServerName: smtpHost}
	if err := client.StartTLS(tlsConfig); err != nil {
		log.Println("Ошибка STARTTLS:", err)
		return false
	}

	// Аутентификация
	auth := smtp.PlainAuth("", email, password, smtpHost)
	if err := client.Auth(auth); err != nil {
		log.Println("Ошибка аутентификации SMTP:", err)
		return false
	}

	log.Println("SMTP подключение успешно!")
	return true
}

func generateEmailConfirmationToken(confirmEmailLinkKey, email string) (string, error) {

	claims := jwt.MapClaims{
		"email": email,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(confirmEmailLinkKey))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func validateEmailConfirmationToken(confirmEmailLinkKey, signedToken string) (string, error) {

	token, err := jwt.Parse(signedToken, func(token *jwt.Token) (interface{}, error) {

		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неверный метод подписи")
		}
		return []byte(confirmEmailLinkKey), nil
	})

	if err != nil {
		return "", fmt.Errorf("ошибка при разборе токена: %v", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {

		expirationTime, err := claims.GetExpirationTime()
		if err != nil {
			return "", fmt.Errorf("не удалось извлечь время токена")
		}
		if time.Now().Unix() > expirationTime.Unix() {
			return "", fmt.Errorf("срок действия токена истек")
		}

		email := claims["email"].(string)
		return email, nil
	}

	return "", fmt.Errorf("неверный токен")
}

func generateAuthToken(confirmEmailLinkKey string) (string, error) {

	claims := jwt.MapClaims{
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(confirmEmailLinkKey))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func validateAuthToken(confirmEmailLinkKey, signedToken string) (bool, error) {

	token, err := jwt.Parse(signedToken, func(token *jwt.Token) (interface{}, error) {

		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неверный метод подписи")
		}
		return []byte(confirmEmailLinkKey), nil
	})
	if token != nil && token.Valid == false {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("ошибка при разборе токена: %v", err)
	}

	//check
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {

		expirationTime, err := claims.GetExpirationTime()
		if err != nil {
			return false, fmt.Errorf("не удалось извлечь время токена")
		}
		if time.Now().Unix() > expirationTime.Unix() {
			return false, nil
		}

		return true, nil
	}

	return false, fmt.Errorf("неверный токен")
}
