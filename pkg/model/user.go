// pkg/model/user.go
package model

import (
	"errors"
)

type User struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
	Password string `json:"password"`
	Role string `json:"role"`
	About string `json:"about"`
}

func NewUser(name, email, password, role, about string) (*User, error) {
	if name == "" {
		return nil, errors.New("name cannot be blank")
	}
	if email == "" {
		return nil, errors.New("email cannot be blank")
	}
	if password == "" {
		return nil, errors.New("password cannot be blank")
	}
	if role == "" {
		return nil, errors.New("role cannot be blank")
	}

	return &User{
		Name: name,
		Email: email,
		Password: password,
		Role: role,
		About: about,
	}, nil
}

func (u *User) SetID(id int) {
	u.ID = id
}

func (u *User) GetID() int {
	return u.ID
}

func (u *User) SetName(name string) {
	u.Name = name
}

func (u *User) GetName() string {
	return u.Name
}

func (u *User) SetEmail(email string) {
	u.Email = email
}

func (u *User) GetEmail() string {
	return u.Email
}

func (u *User) SetPassword(password string) {
	u.Password = password
}

func (u *User) GetPassword() string {
	return u.Password
}

func (u *User) SetRole(role string) {
	u.Role = role
}

func (u *User) GetRole() string {
	return u.Role
}

func (u *User) SetAbout(about string) {
	u.About = about
}

func (u *User) GetAbout() string {
	return u.About
}