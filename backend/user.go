package main

import (
	"database/sql"
	"errors"
	"unicode"

	"github.com/alexedwards/argon2id"
	"gofr.dev/pkg/gofr"
)

func HashPassword(plain string) (string, error) {
	return argon2id.CreateHash(plain, argon2id.DefaultParams)
}

func VerifyPassword(plain, storedHash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(plain, storedHash)
}

func ValidatePassword(pwd string) error {
	if len([]rune(pwd)) < 10 {
		return errors.New("密码长度至少 10 位")
	}
	var hasLetter, hasDigit, hasSymbol bool
	for _, ch := range pwd {
		switch {
		case unicode.IsLetter(ch):
			hasLetter = true
		case unicode.IsDigit(ch):
			hasDigit = true
		case unicode.IsPunct(ch) || unicode.IsSymbol(ch):
			hasSymbol = true
		}
	}
	if !hasLetter || !hasDigit {
		return errors.New("密码需同时包含字母和数字")
	}
	if !hasSymbol {
		return errors.New("密码需包含至少一个符号")
	}
	return nil
}

type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Realname     string `json:"realname"`
	Role         string `json:"role"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type RegisterRequest struct {
	Password string `json:"password"`
	Realname string `json:"realname"`
}

const (
	userCreate = `
		INSERT INTO users (password_hash, realname)
	  VALUES (?, ?)
	`
	userSelect = `
		SELECT id, username, password_hash, realname, user_role, created_at, updated_at
	  FROM users
		WHERE id = ?
	`
	userSelectByName = `
		SELECT id, username, password_hash, realname, user_role, created_at, updated_at
		FROM users
		WHERE username = ?
	`
)

func createUser(ctx *gofr.Context, req *RegisterRequest) (*User, error) {
	if req.Realname == "" {
		return nil, errors.New("姓名非法")
	}
	if err := ValidatePassword(req.Password); err != nil {
		return nil, err
	}
	pwd_hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	ans, err := ctx.SQL.ExecContext(ctx, userCreate, pwd_hash, req.Realname)
	if err != nil {
		return nil, err
	}
	id, err := ans.LastInsertId()
	if err != nil {
		return nil, err
	}
	var user User
	err = ctx.SQL.QueryRowContext(ctx, userSelect, id).Scan(
		&user.ID,
		&user.Username, &user.PasswordHash, &user.Realname,
		&user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func loginUser(ctx *gofr.Context, req *LoginRequest) (*User, error) {
	if req.Username == "" || req.Password == "" {
		return nil, errors.New("用户名或密码错误")
	}
	var user User
	err := ctx.SQL.QueryRowContext(ctx, userSelectByName, req.Username).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Realname,
		&user.Role, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}
	ok, err := VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !ok {
		return nil, errors.New("用户名或密码错误")
	}
	return &user, nil
}

func registerUserRoutes(app *gofr.App) {
	app.POST("/register", func(ctx *gofr.Context) (any, error) {
		var userReq RegisterRequest
		if err := ctx.Bind(&userReq); err != nil {
			return nil, err
		}
		user, err := createUser(ctx, &userReq)
		if err != nil {
			return nil, err
		}
		return user, nil
	})
	app.POST("/login", func(ctx *gofr.Context) (any, error) {
		var req LoginRequest
		if err := ctx.Bind(&req); err != nil {
			return nil, err
		}
		user, err := loginUser(ctx, &req)
		if err != nil {
			return nil, err
		}
		return user, nil
	})
}
