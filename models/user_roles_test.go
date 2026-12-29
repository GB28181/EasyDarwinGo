package models_test

import (
	"testing"

	"github.com/GB28181/EasyDarwin/models"
	"github.com/stretchr/testify/assert"
)

func TestUserWithRoles(t *testing.T) {
	assert := assert.New(t)

	user := &models.User{
		ID:       "role01",
		Name:     "roletest",
		Password: "hashed-pwd",
		Roles:    []string{"viewer", "editor"},
	}

	assert.Nil(models.SaveUser(user))

	got, err := models.GetUser("role01")
	assert.Nil(err)
	assert.NotNil(got)
	assert.Equal("roletest", got.Name)
	assert.Equal([]string{"viewer", "editor"}, got.Roles)

	// Cleanup
	models.RemoveUser("role01")
}

func TestGetDefaultCredentials(t *testing.T) {
	username := models.GetDefaultUsername()
	password := models.GetDefaultPassword()

	assert.NotEmpty(t, username)
	assert.NotEmpty(t, password)
	assert.Equal(t, "admin", username)
	assert.Equal(t, "admin", password)
}
