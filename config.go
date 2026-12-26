package hoshimisdk

import "os"

type config struct {
	//Environment
	HoshimiJobId       string
	HoshimiApiUrl      string
	JobCompletionIndex string
	PodIP              string
	HoshimiServerPort  string
	//Hosihmi Managed
	WorkerId string
	//Hosihmi IO
	Config map[string]any
}

var Config = config{
	HoshimiJobId:       os.Getenv("HOSHIMI_JOB_ID"),
	HoshimiApiUrl:      os.Getenv("HOSHIMI_SERVER_URL"),
	JobCompletionIndex: os.Getenv("JOB_COMPLETION_INDEX"),
	PodIP:              os.Getenv("POD_IP"),
	HoshimiServerPort:  os.Getenv("HOSHIMI_SERVER_PORT"),
	WorkerId:           "",
	Config:             map[string]any{},
}