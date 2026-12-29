package models

import (
	"context"
	"encoding/json"
	"fmt"
)

// User represents a system user.
type User struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Password string   `json:"password,omitempty"`
	Roles    []string `json:"roles,omitempty"`
}

func userKey(id string) string {
	return fmt.Sprintf("user:%s", id)
}

// AddUser persists a new user to Redis.
func AddUser(user *User) error {
	data, err := json.Marshal(user)
	if err != nil {
		return err
	}
	return db.Set(context.Background(), userKey(user.ID), data, 0).Err()
}

// GetUser retrieves a user by ID.
func GetUser(id string) (*User, error) {
	data, err := db.Get(context.Background(), userKey(id)).Bytes()
	if err != nil {
		return nil, err
	}
	user := &User{}
	if err := json.Unmarshal(data, user); err != nil {
		return nil, err
	}
	return user, nil
}

// GetUserByName retrieves a user by username.
func GetUserByName(name string) (*User, error) {
	id, err := db.Get(context.Background(), fmt.Sprintf("user:name:%s", name)).Result()
	if err != nil {
		return nil, err
	}
	return GetUser(id)
}

// ListUsers returns all users.
func ListUsers() ([]*User, error) {
	keys, err := db.Keys(context.Background(), "user:*").Result()
	if err != nil {
		return nil, err
	}
	users := make([]*User, 0)
	for _, key := range keys {
		if len(key) > 10 && key[:10] == "user:name:" {
			continue
		}
		data, err := db.Get(context.Background(), key).Bytes()
		if err != nil {
			continue
		}
		user := &User{}
		if err := json.Unmarshal(data, user); err != nil {
			continue
		}
		users = append(users, user)
	}
	return users, nil
}

// RemoveUser deletes a user by ID.
func RemoveUser(id string) error {
	user, err := GetUser(id)
	if err != nil {
		return err
	}
	if user != nil {
		db.Del(context.Background(), fmt.Sprintf("user:name:%s", user.Name))
	}
	return db.Del(context.Background(), userKey(id)).Err()
}

// SaveUser creates or updates a user.
func SaveUser(user *User) error {
	data, err := json.Marshal(user)
	if err != nil {
		return err
	}
	pipe := db.Pipeline()
	pipe.Set(context.Background(), userKey(user.ID), data, 0)
	pipe.Set(context.Background(), fmt.Sprintf("user:name:%s", user.Name), user.ID, 0)
	_, err = pipe.Exec(context.Background())
	return err
}

// GetUserPassword returns the MD5 password for a user by username.
func GetUserPassword(username string) (string, error) {
	user, err := GetUserByName(username)
	if err != nil {
		return "", err
	}
	return user.Password, nil
}
