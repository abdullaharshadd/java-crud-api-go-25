package model

import (
	"testing"
	"errors"
)

var newUserData = []struct {
	name     string
	email    string
	password string
	role     string
	about    string
	wantErr  bool
}{
	{"Alice", "alice@example.com", "password123", "admin", "About Alice", false},
	{"", "alice@example.com", "password123", "admin", "About Alice", true},
	{"Alice", "", "password123", "admin", "About Alice", true},
	{"Alice", "alice@example.com", "", "admin", "About Alice", true},
	{"Alice", "alice@example.com", "password123", "", "About Alice", true},
}

func TestNewUser(t *testing.T) {
	for _, tt := range newUserData {
		got, err := NewUser(tt.name, tt.email, tt.password, tt.role, tt.about)
		if (err != nil) != tt.wantErr {
			t.Errorf("NewUser(%q, %q, %q, %q, %q) error = %v, wantErr %v", tt.name, tt.email, tt.password, tt.role, tt.about, err, tt.wantErr)
			continue
		}
		if !tt.wantErr {
			if got.Name != tt.name || got.Email != tt.email || got.Password != tt.password || got.Role != tt.role || got.About != tt.about {
				t.Errorf("NewUser(%q, %q, %q, %q, %q) = %+v, want %+v", tt.name, tt.email, tt.password, tt.role, tt.about, got, &User{Name: tt.name, Email: tt.email, Password: tt.password, Role: tt.role, About: tt.about})
			}
		}
	}
}

var setAndGetTests = []struct {
	setFunc func(*User, interface{})
	getFunc func(*User) interface{}
	value   interface{}
}{
	{(*User).SetID, (*User).GetID, 42},
	{(*User).SetName, (*User).GetName, "Bob"},
	{(*User).SetEmail, (*User).GetEmail, "bob@example.com"},
	{(*User).SetPassword, (*User).GetPassword, "securepassword"},
	{(*User).SetRole, (*User).GetRole, "user"},
	{(*User).SetAbout, (*User).GetAbout, "About Bob"},
}

func TestSetAndGet(t *testing.T) {
	user, err := NewUser("Alice", "alice@example.com", "password123", "admin", "About Alice")
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	for _, tt := range setAndGetTests {
		tt.setFunc(user, tt.value)
		if got := tt.getFunc(user); got != tt.value {
			t.Errorf("%s(%#v) = %#v, want %#v", tt.setFunc, tt.value, got, tt.value)
		}
	}
}

func TestSetAboutMaxLength(t *testing.T) {
	user, err := NewUser("Alice", "alice@example.com", "password123", "admin", "About Alice")
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	longString := make([]byte, 501)
	for i := range longString {
		longString[i] = 'a'
	}

	user.SetAbout(string(longString))
	if len(user.GetAbout()) > 500 {
		t.Errorf("SetAbout(%q) should not exceed 500 characters, but was %d", string(longString), len(user.GetAbout()))
	}
}