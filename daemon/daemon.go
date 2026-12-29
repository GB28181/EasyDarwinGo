package daemon

import (
	"fmt"
	"log"
	"time"

	"github.com/GB28181/EasyDarwin/models"
	"github.com/GB28181/EasyDarwin/routers"
	"github.com/GB28181/EasyDarwin/rtsp"
)

// StartStreamDaemon starts the stream recovery daemon.
// It periodically checks Redis for streams that need to be restarted.
func StartStreamDaemon() {
	log.Printf("demon pull streams")
	for {
		streams, err := models.GetAllStream()
		if err != nil {
			log.Printf("find stream err:%v", err)
			time.Sleep(10 * time.Second)
			continue
		}
		for _, v := range streams {
			if nil != rtsp.Instance.GetPusher(v.CustomPath, nil) {
				continue
			}

			agent := fmt.Sprintf("EasyDarwinGo/%s", routers.BuildVersion)
			if routers.BuildDateTime != "" {
				agent = fmt.Sprintf("%s(%s)", agent, routers.BuildDateTime)
			}
			client, err := rtsp.NewRTSPClient(
				rtsp.GetServer(), v.ID, v.URL, int64(v.HeartbeatInterval)*1000, agent)
			if err != nil {
				continue
			}
			client.CustomPath = v.CustomPath

			pusher := rtsp.NewClientPusher(client)
			err = client.Start(time.Duration(v.IdleTimeout) * time.Second)
			if err != nil {
				log.Printf("Pull stream err :%v", err)
				continue
			}
			rtsp.GetServer().AddPusher(pusher, true)
		}
		time.Sleep(10 * time.Second)
	}
}

// StartRecorderDaemon starts the recorder recovery daemon.
// It periodically checks Redis for recording tasks that need to be restarted.
func StartRecorderDaemon() {
	log.Printf("demon pull recorders")
	for {
		tasks := models.GetAllTasks()
		for _, task := range tasks {
			log.Print(task.String())
			pusher := rtsp.Instance.GetPusher(task.PlayPath, nil)
			if nil == pusher {
				continue
			}
			if nil != pusher.GetPlayer(task.ID) {
				continue
			}
			log.Printf("Task[%s] off, restarting", task.ID)
			recorder, err := rtsp.NewRecorder(task, pusher)
			if nil != err {
				log.Printf("NewRecorder error[%v]", err)
				continue
			}
			if err = pusher.AddPlayer(recorder); nil != err {
				log.Printf("Addplayer error[%v]", err)
				continue
			}
		}
		time.Sleep(10 * time.Second)
	}
}
