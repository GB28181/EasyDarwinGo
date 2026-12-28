package models_test

import (
	"testing"

	"github.com/EasyDarwin/EasyDarwin/models"
	"github.com/stretchr/testify/assert"
)

func TestUserCRUD(t *testing.T) {
	assert := assert.New(t)

	user := &models.User{
		ID:       "u001",
		Name:     "testuser",
		Password: "e10adc3949ba59abbe56e057f20f883e", // md5("123456")
	}

	// Create
	err := models.SaveUser(user)
	assert.Nil(err)

	// Read by ID
	got, err := models.GetUser("u001")
	assert.Nil(err)
	assert.NotNil(got)
	assert.Equal("testuser", got.Name)

	// Read by name
	got, err = models.GetUserByName("testuser")
	assert.Nil(err)
	assert.NotNil(got)
	assert.Equal("u001", got.ID)

	// List
	users, err := models.ListUsers()
	assert.Nil(err)
	assert.True(len(users) >= 1)

	// GetPassword
	pwd, err := models.GetUserPassword("testuser")
	assert.Nil(err)
	assert.Equal("e10adc3949ba59abbe56e057f20f883e", pwd)

	// Delete
	err = models.RemoveUser("u001")
	assert.Nil(err)

	got, err = models.GetUser("u001")
	assert.NotNil(err)
}

func TestStreamCRUD(t *testing.T) {
	assert := assert.New(t)

	stream := &models.Stream{
		ID:         "s001",
		URL:        "rtsp://example.com/live",
		CustomPath: "/live/test",
	}

	err := models.AddStream(stream)
	assert.Nil(err)

	streams, err := models.GetAllStream()
	assert.Nil(err)
	assert.True(len(streams) >= 1)

	found := false
	for _, s := range streams {
		if s.ID == "s001" {
			assert.Equal("rtsp://example.com/live", s.URL)
			assert.Equal("/live/test", s.CustomPath)
			found = true
		}
	}
	assert.True(found)

	err = models.RemoveStream("s001")
	assert.Nil(err)
}
