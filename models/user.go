package models

import (
	"errors"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        uint       `json:"id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	Username  string     `json:"username"`
	Password  string     `json:"-"`
	Email     string     `json:"email"`
}

type UserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

var (
	users     = make(map[uint]*User)
	usernames = make(map[string]uint)
	emails    = make(map[string]uint)
	nextID    = uint(1)
	mu        sync.RWMutex
)

func (u *User) HashPassword() error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

func CreateUser(user *User) error {
	mu.Lock()
	defer mu.Unlock()

	if _, exists := usernames[user.Username]; exists {
		return errors.New("用户名已存在")
	}

	if _, exists := emails[user.Email]; exists {
		return errors.New("邮箱已存在")
	}

	user.ID = nextID
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	if err := user.HashPassword(); err != nil {
		return err
	}

	users[user.ID] = user
	usernames[user.Username] = user.ID
	emails[user.Email] = user.ID
	nextID++

	return nil
}

func GetUserByID(id uint) (*User, error) {
	mu.RLock()
	defer mu.RUnlock()

	user, exists := users[id]
	if !exists {
		return nil, errors.New("用户不存在")
	}

	return user, nil
}

func GetUserByUsername(username string) (*User, error) {
	mu.RLock()
	defer mu.RUnlock()

	id, exists := usernames[username]
	if !exists {
		return nil, errors.New("用户不存在")
	}

	return users[id], nil
}

func GetAllUsers() ([]User, error) {
	mu.RLock()
	defer mu.RUnlock()

	var result []User
	for _, user := range users {
		result = append(result, *user)
	}

	return result, nil
}

func UpdateUser(user *User) error {
	mu.Lock()
	defer mu.Unlock()

	existingUser, exists := users[user.ID]
	if !exists {
		return errors.New("用户不存在")
	}

	if user.Username != existingUser.Username {
		if _, exists := usernames[user.Username]; exists {
			return errors.New("用户名已存在")
		}
		delete(usernames, existingUser.Username)
		usernames[user.Username] = user.ID
	}

	if user.Email != existingUser.Email {
		if _, exists := emails[user.Email]; exists {
			return errors.New("邮箱已存在")
		}
		delete(emails, existingUser.Email)
		emails[user.Email] = user.ID
	}

	user.UpdatedAt = time.Now()
	users[user.ID] = user

	return nil
}

func DeleteUser(id uint) error {
	mu.Lock()
	defer mu.Unlock()

	user, exists := users[id]
	if !exists {
		return errors.New("用户不存在")
	}

	delete(users, id)
	delete(usernames, user.Username)
	delete(emails, user.Email)

	return nil
}

func AuthenticateUser(username, password string) (*User, error) {
	user, err := GetUserByUsername(username)
	if err != nil {
		return nil, errors.New("用户不存在")
	}

	if !user.CheckPassword(password) {
		return nil, errors.New("密码错误")
	}

	return user, nil
}
