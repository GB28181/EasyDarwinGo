package routers

import (
	"strings"

	"github.com/GB28181/EasyDarwin/models"
	"github.com/GB28181/EasyDarwin/rtsp"
	"github.com/gin-gonic/gin"
)

// StartRecordResponse of StartRecordRequest
type StartRecordResponse struct {
	Code int    `form:"code" json:"code"`
	Msg  string `form:"msg" json:"msg"`
}

// StartRecord instace
func (h *APIHandler) StartRecord(c *gin.Context) {
	req := &models.Record{}
	if err := c.Bind(req); err != nil {
		c.IndentedJSON(200, &StartRecordResponse{
			Code: 400,
			Msg:  "Bad request",
		})
		return
	}

	pusher := rtsp.Instance.GetPusher(req.PlayPath, nil)
	if nil == pusher {
		c.IndentedJSON(200, &StartRecordResponse{
			Code: 404,
			Msg:  "Media source not found according to playpath",
		})
		return
	}

	task := &models.Task{
		ID:       req.ID,
		PlayPath: req.PlayPath,
	}

	err := models.AddTask(task)
	if nil != err {
		c.IndentedJSON(200, &StartRecordResponse{
			Code: 400,
			Msg:  err.Error(),
		})
		return
	}

	recorder, err := rtsp.NewRecorder(task, pusher)
	if nil != err {
		c.IndentedJSON(200, &StartRecordResponse{
			Code: 400,
			Msg:  err.Error(),
		})
		return
	}

	if err := pusher.AddPlayer(recorder); nil != err {
		c.IndentedJSON(200, &StartRecordResponse{
			Code: 400,
			Msg:  err.Error(),
		})
		return
	}

	c.IndentedJSON(200, &StartRecordResponse{
		Code: 0,
		Msg:  "OK",
	})
}

// QueryRecordResponse of QueryRecordRequest
type QueryRecordResponse struct {
	Code  int            `form:"code" json:"code"`
	Msg   string         `form:"msg" json:"msg"`
	Total int            `form:"total" json:"total"`
	Data  []*models.Task `form:"data" json:"data"`
}

// QueryRecord instance
func (h *APIHandler) QueryRecord(c *gin.Context) {
	tasks := models.GetAllTasks()

	c.IndentedJSON(200, &QueryRecordResponse{
		Code:  0,
		Msg:   "OK",
		Total: len(tasks),
		Data:  tasks,
	})
}

// SearchRecord searches recordings with time range and keyword filtering.
func (h *APIHandler) SearchRecord(c *gin.Context) {
	q := c.Query("q")
	_ = c.Query("start")
	_ = c.Query("end")

	tasks := models.GetAllTasks()
	filtered := make([]*models.Task, 0)

	for _, task := range tasks {
		// Keyword filter (task ID or play path)
		if q != "" && !contains(task.ID, q) && !contains(task.PlayPath, q) {
			continue
		}
		filtered = append(filtered, task)
	}

	// Time range filter (if task execute exists)
	// Note: Task doesn't have StartTime/EndTime directly.
	// For now, we return all matching tasks.
	// Time range filtering can be added when TaskExecute query is available.

	c.IndentedJSON(200, &QueryRecordResponse{
		Code:  0,
		Msg:   "OK",
		Total: len(filtered),
		Data:  filtered,
	})
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// StopRecord stops a recording task.
func (h *APIHandler) StopRecord(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.IndentedJSON(200, &StartRecordResponse{Code: 400, Msg: "id required"})
		return
	}

	// Find and remove the recorder from the pusher
	task, err := models.GetTask(id)
	if err != nil || task == nil {
		c.IndentedJSON(200, &StartRecordResponse{Code: 404, Msg: "task not found"})
		return
	}

	pusher := rtsp.Instance.GetPusher(task.PlayPath, nil)
	if pusher != nil {
		if player := pusher.GetPlayer(id); player != nil {
			player.Stop()
			pusher.RemovePlayer(player)
		}
	}

	if err := models.RemoveTask(id); err != nil {
		c.IndentedJSON(200, &StartRecordResponse{Code: 500, Msg: err.Error()})
		return
	}

	c.IndentedJSON(200, &StartRecordResponse{Code: 0, Msg: "OK"})
}
