package models_test

import (
	"testing"

	"github.com/EasyDarwin/EasyDarwin/models"
	"github.com/stretchr/testify/assert"
)

func TestTaskCURD(t *testing.T) {
	assert := assert.New(t)

	task := &models.Task{
		ID:       "test01",
		PlayPath: "/test01",
	}

	err := models.AddTask(task)
	assert.Nil(err)

	task, err = models.GetTask("test02")
	assert.Nil(err)
	assert.Nil(task)

	task, err = models.GetTask("test01")
	assert.Nil(err)
	assert.NotNil(task)
	assert.Equal("test01", task.ID)
	assert.Equal("/test01", task.PlayPath)

	tasks := models.GetAllTasks()
	assert.Equal(1, len(tasks))
	assert.Equal("test01", tasks[0].ID)
	assert.Equal("/test01", tasks[0].PlayPath)

	err = models.RemoveTask("test01")
	assert.Nil(err)
	task, err = models.GetTask("test01")
	assert.Nil(err)
	assert.Nil(task)
}
