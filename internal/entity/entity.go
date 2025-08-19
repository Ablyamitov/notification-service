package entity

type UserProfile struct {
	ID           int    `db:"id" json:"id"`
	UserChatID   int    `db:"user_chat_id" json:"user_chat_id"`
	Email        string `db:"email" json:"email"`
	Password     string `db:"password" json:"password"`
	SmtpHost     string `db:"smtp_host" json:"smtp_host"`
	SmtpPort     int    `db:"smtp_port" json:"smtp_port"`
	ReceiveEmail bool   `db:"receive_email" json:"receive_email"`
	IsConfirmed  bool   `db:"is_confirmed" json:"is_confirmed"`
	AuthToken    string `db:"auth_token" json:"auth_token"`
}
