package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	_ "github.com/joho/godotenv/autoload"
	"gopkg.in/yaml.v3"
)

const (
	LocalEnv          = "local"
	AppEnv            = "APP_ENV"
	DefaultPath       = "./config/config."
	NotificationDBURL = "NOTIFICATION_DB_URL"

	PasswordKey = "PASSWORD_KEY"

	NotificationEmailFrom     = "NOTIFICATION_EMAIL_FROM"
	NotificationEmailPassword = "NOTIFICATION_EMAIL_PASSWORD"
	NotificationEmailSmtpHost = "NOTIFICATION_EMAIL_SMTP_HOST"
	NotificationEmailSmtpPort = "NOTIFICATION_EMAIL_SMTP_PORT"
	ConfirmEmailLinkKey       = "CONFIRM_EMAIL_LINK_KEY"
)

type Config struct {
	DB           DB         `yaml:"db"`
	Migration    Migration  `yaml:"migration"`
	GRPCServer   GRPCServer `yaml:"grpc_server"`
	Notification Notification
	Jwt          Jwt   `yaml:"jwt"`
	Kafka        Kafka `yaml:"kafka"`
}

type GRPCServer struct {
	Network string `yaml:"network"`
	Address string `yaml:"address"`
}

type DB struct {
	NotificationUrl string
	MaxOpenConns    int `yaml:"max_open_conns"`
	MaxIdleConns    int `yaml:"max_idle_conns"`
	ConnMaxLifetime int `yaml:"conn_max_lifetime"`
}

type Notification struct {
	From        string
	Password    string
	PasswordKey string
	Smtp        struct {
		Host string
		Port string
	}
}

type Jwt struct {
	ConfirmEmailLinkKey string `yaml:"confirm_email_link_key"`
}

type Migration struct {
	NotificationPath string `yaml:"notification_path"`
}

type Kafka struct {
	Brokers                   []string `yaml:"brokers"`
	EventNotificationsTopic   string   `yaml:"event_notifications_topic"`
	EventNotificationsGroupID string   `yaml:"event_notifications_group_id"`
}

func NewConfig() *Config {
	return &Config{}
}
func LoadConfig() (*Config, error) {

	config := NewConfig()

	env := os.Getenv(AppEnv)
	if env == "" {
		env = LocalEnv
	}
	configPath := fmt.Sprintf("%s%s.yaml", DefaultPath, env)

	configFile, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("error reading config.yaml: %v", err)
	}
	err = yaml.Unmarshal(configFile, &config)

	if err != nil {
		return nil, fmt.Errorf("error parsing config.yaml: %v", err)
	}

	config.DB.NotificationUrl = getEnv(NotificationDBURL, config.DB.NotificationUrl)

	config.Notification.PasswordKey = getEnv(PasswordKey, config.Notification.PasswordKey)

	config.Notification.From = getEnv(NotificationEmailFrom, config.Notification.From)
	config.Notification.Password = getEnv(NotificationEmailPassword, config.Notification.Password)
	config.Notification.Smtp.Host = getEnv(NotificationEmailSmtpHost, config.Notification.Smtp.Host)
	config.Notification.Smtp.Port = getEnv(NotificationEmailSmtpPort, config.Notification.Smtp.Port)

	config.Jwt.ConfirmEmailLinkKey = getEnv(ConfirmEmailLinkKey, config.Jwt.ConfirmEmailLinkKey)

	return config, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getIntEnv(key string, fallback int) (int, error) {

	if value, exists := os.LookupEnv(key); exists {
		value = strings.Trim(value, "\"")
		return strconv.Atoi(value)
	}
	return fallback, nil
}
