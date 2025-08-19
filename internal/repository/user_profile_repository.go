package repository

import (
	"database/sql"

	"github.com/Ablyamitov/notification-service/internal/entity"
	"github.com/jmoiron/sqlx"
)

type UserProfileRepository interface {
	GetByUserChatID(userChatID int) (entity.UserProfile, error)
	GetByEmail(email string) (entity.UserProfile, error)
	Add(userChatID int) error
	Update(userProfile entity.UserProfile) error
	GetAllReceived() ([]entity.UserProfile, error)
	GetReceivedAndConfirmedEmailsByUserChatIDs(userChatIDs []int) ([]string, error)
	DeleteByUserChatID(userChatID int) error
	GetAuthTokenByID(id int64) (string, error)
	CreateTokenByID(token string, id int64) (string, error)
}

type userProfileRepository struct {
	db *sqlx.DB
}

func NewUserProfileRepository(db *sqlx.DB) UserProfileRepository {
	return &userProfileRepository{db: db}
}

func (r *userProfileRepository) GetByUserChatID(userChatID int) (entity.UserProfile, error) {
	up := entity.UserProfile{}
	var email, password, smtpHost, authToken sql.NullString
	var smtpPort sql.NullInt64

	query := `
		SELECT id, user_chat_id, email, password, smtp_host, smtp_port, receive_email, is_confirmed, auth_token 
		FROM user_profiles 
		WHERE user_chat_id = $1
	`
	err := r.db.QueryRow(query, userChatID).Scan(
		&up.ID, &up.UserChatID,
		&email, &password,
		&smtpHost, &smtpPort,
		&up.ReceiveEmail,
		&up.IsConfirmed,
		&authToken,
	)
	if err != nil {
		return entity.UserProfile{}, err
	}

	// Заменяем NULL на пустые значения
	up.Email = email.String
	up.Password = password.String
	up.SmtpHost = smtpHost.String
	up.SmtpPort = int(smtpPort.Int64)
	up.AuthToken = authToken.String

	return up, nil
}

func (r *userProfileRepository) GetByEmail(email string) (entity.UserProfile, error) {
	up := entity.UserProfile{}
	var emailDB, password, smtpHost sql.NullString
	var smtpPort sql.NullInt64

	query := `
		SELECT id, user_chat_id, email, password, smtp_host, smtp_port, receive_email, is_confirmed 
		FROM user_profiles 
		WHERE email = $1
	`
	err := r.db.QueryRow(query, email).Scan(
		&up.ID, &up.UserChatID,
		&emailDB, &password,
		&smtpHost, &smtpPort,
		&up.ReceiveEmail,
		&up.IsConfirmed,
	)
	if err != nil {
		return entity.UserProfile{}, err
	}

	up.Email = emailDB.String
	up.Password = password.String
	up.SmtpHost = smtpHost.String
	up.SmtpPort = int(smtpPort.Int64)

	return up, nil
}

func (r *userProfileRepository) Add(userChatID int) error {
	query := `INSERT INTO user_profiles (user_chat_id, receive_email, is_confirmed) VALUES ($1, false, false)
			  ON CONFLICT (user_chat_id) DO NOTHING;`
	_, err := r.db.Exec(query, userChatID)
	return err
}

func (r *userProfileRepository) Update(up entity.UserProfile) error {
	query := `UPDATE user_profiles SET email = $1, password = $2, smtp_host = $3, smtp_port = $4, receive_email = $5, is_confirmed = $6, auth_token = $7 WHERE user_chat_id = $8`
	_, err := r.db.Exec(query, up.Email, up.Password, up.SmtpHost, up.SmtpPort, up.ReceiveEmail, up.IsConfirmed, up.AuthToken, up.UserChatID)
	return err
}

func (r *userProfileRepository) GetAllReceived() ([]entity.UserProfile, error) {
	var userProfiles []entity.UserProfile

	query := `
		SELECT id, user_chat_id, email, password, smtp_host, smtp_port, receive_email FROM user_profiles 
		WHERE receive_email = true
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var up entity.UserProfile
		if err := rows.Scan(&up.ID, &up.UserChatID, &up.Email, &up.Password, &up.SmtpHost, &up.SmtpPort, &up.ReceiveEmail); err != nil {
			continue
		}
		userProfiles = append(userProfiles, up)
	}
	return userProfiles, nil
}

func (r *userProfileRepository) GetReceivedAndConfirmedEmailsByUserChatIDs(userChatIDs []int) ([]string, error) {
	var emails []string

	query := `SELECT email FROM user_profiles WHERE user_chat_id IN (?) AND receive_email = true AND is_confirmed = true`
	query, args, err := sqlx.In(query, userChatIDs)
	if err != nil {
		return nil, err
	}

	query = r.db.Rebind(query)

	err = r.db.Select(&emails, query, args...)
	if err != nil {
		return nil, err
	}

	return emails, nil
}

func (r *userProfileRepository) DeleteByUserChatID(userChatID int) error {
	query := `
		DELETE FROM user_profiles 
		WHERE user_chat_id = $1
	`
	_, err := r.db.Exec(query, userChatID)
	if err != nil {
		return err
	}
	return nil
}

func (r *userProfileRepository) GetAuthTokenByID(id int64) (string, error) {
	var authToken sql.NullString
	query := `
		SELECT auth_token FROM user_profiles 
		WHERE user_chat_id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&authToken,
	)
	if err != nil {
		return "", err
	}
	return authToken.String, err

}

func (r *userProfileRepository) CreateTokenByID(token string, id int64) (string, error) {
	var authToken sql.NullString
	query := `UPDATE user_profiles  SET (auth_token) VALUES ($1) WHERE `
	err := r.db.QueryRow(query, id).Scan(
		&authToken,
	)
	if err != nil {
		return "", err
	}
	return authToken.String, err

}
