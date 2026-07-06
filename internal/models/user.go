package models

import (
	"context"
	"database/sql"
	"time"
)

type UserModel struct {
	DB *sql.DB
}

type User struct {
	ID       int    `json:"id"`
	UserName string `json:"username" binding:"required,min=3,max=15"`
	PassWord string `json:"password" binding:"required,min=3,max=15"`
}

func (um *UserModel) Create(user *User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `INSERT INTO users(username , password)VALUES($1 , $2)RETURNING id`

	return um.DB.QueryRowContext(ctx, query, user.UserName, user.PassWord).Scan(&user.ID)

}
func (um *UserModel) ListUser() ([]*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
SELECT id, username
FROM users
`

	row, err := um.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer row.Close()
	users := []*User{}
	for row.Next() {
		var user User
		err := row.Scan(&user.ID, &user.UserName)
		if err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	return users, nil

}

func (um *UserModel) GetById(id int) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `SELECT id, username FROM users WHERE id = $1`
	var user User
	err := um.DB.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.UserName)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &user, nil
}
func (um *UserModel) GetByUserName(name string) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `SELECT * FROM users WHERE username = $1`
	var user User
	err := um.DB.QueryRowContext(ctx, query, name).Scan(&user.ID, &user.UserName)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (um *UserModel) UpdateUser(user *User) (*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `UPDATE users SET username = $1 WHERE id = $2`
	_, err := um.DB.ExecContext(ctx, query, user.UserName, user.ID)
	if err != nil {
		return nil, err
	}
	return user, nil
}
func (um *UserModel) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `DELETE  FROM users WHERE id = $1`
	_, err := um.DB.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	return nil
}
