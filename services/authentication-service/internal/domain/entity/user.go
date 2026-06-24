package entity

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	userRole = "user"
	adminRole = "admin"
)


type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string 
	Role 		 string
	CreatedAt    time.Time
}

type TokenPair struct {
	AccessToken  string 
	RefreshToken string
}

type Claims struct {
	JTI       string
	UserID uuid.UUID
	Email  string
	Role   string
	ExpiresAt time.Time
}

// NewUser создает нового пользователя. Хэширование пароля происходит здесь.
func NewUser(email, password string, isAdmin bool) (*User, error) {
	// Хэшируем пароль с использованием bcrypt.
	// bcrypt.DefaultCost - это хороший баланс между скоростью и безопасностью.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	var role string
	if isAdmin {
		role = adminRole
	} else {
		role = userRole
	}

	return &User{
		ID:           uuid.New(),
		Email:        strings.ToLower(email) ,
		PasswordHash: string(hashedPassword),
		Role:         role,
		CreatedAt:    time.Now().UTC(),
	}, nil
}

// CheckPassword сравнивает предоставленный пароль с хэшем, хранящимся у пользователя.
func (u *User) CheckPassword(password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	if err != nil {
		return err
	}
	return nil
}