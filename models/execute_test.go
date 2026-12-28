package models_test

import (
	"testing"

	"github.com/EasyDarwin/EasyDarwin/models"
	"github.com/stretchr/testify/assert"
)

func TestExecuteTask(t *testing.T) {
	assert := assert.New(t)

	task := &models.Task{ID: "exec01", PlayPath: "/live"}
	assert.Nil(models.AddTask(task))

	te, err := models.ExecuteTask(task, "sdp-raw-data")
	assert.Nil(err)
	assert.NotNil(te)
	assert.Equal("exec01", te.TaskID)
	assert.Equal("sdp-raw-data", te.SDPRaw)
	assert.True(te.StartTime > 0)

	// GetExecuteTask
	te2 := &models.TaskExecute{TaskID: te.TaskID, ID: te.ID}
	assert.Nil(models.GetExecuteTask(te2))
	assert.Equal(te.StartTime, te2.StartTime)

	// UpdateExecuteTaskEndTime
	assert.Nil(models.UpdateExecuteTaskEndTime(te2, 12345))
	te3 := &models.TaskExecute{TaskID: te.TaskID, ID: te.ID}
	assert.Nil(models.GetExecuteTask(te3))
	assert.Equal(int64(12345), te3.EndTime)

	// GenerateBlockID
	id1, err := te.GenerateBlockID()
	assert.Nil(err)
	id2, err := te.GenerateBlockID()
	assert.Nil(err)
	assert.Equal(id1+1, id2)

	// Cleanup
	models.RemoveTask("exec01")
}

func TestBlockIndex(t *testing.T) {
	assert := assert.New(t)

	task := &models.Task{ID: "blk01", PlayPath: "/live"}
	assert.Nil(models.AddTask(task))
	te, err := models.ExecuteTask(task, "sdp")
	assert.Nil(err)

	block := &models.Block{
		ID:         1,
		TaskExecute: te,
		StartTime:  1000,
		EndTime:    2000,
		Size:       4096,
		Path:       "/tmp/test-block",
	}

	assert.Nil(models.AddBlockIndex(block))

	// GetBlockByID
	got := &models.Block{TaskExecute: &models.TaskExecute{TaskID: te.TaskID, ID: te.ID}, ID: 1}
	assert.Nil(models.GetBlockByID(got))
	assert.Equal(int64(1000), got.StartTime)
	assert.Equal(int64(2000), got.EndTime)

	// GetBlockByTime
	got2 := &models.Block{TaskExecute: &models.TaskExecute{TaskID: te.TaskID, ID: te.ID}}
	assert.Nil(models.GetBlockByTime(got2, 500))
	assert.Equal(int64(1), got2.ID)

	// Cleanup
	models.RemoveTask("blk01")
}
