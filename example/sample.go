package example

import(
	"hoshimi"
	"net/http"
)

func main(){
	hoshimi.Initialize()

	user := hosihmi.io.Get.Config("User")
	url := hosihmi.io.Get.Config("URL")
	
	jsonBody := []byte(`{"UID": 1}`)

	hoshimi.isReady() //サーバー通知用

	hoshimi.Runtime.Start() //開始

	for i := 0,i < 10,i++{

		req, err := http.NewRequest("GET", url, bytes.NewBuffer(jsonBody))
		if err != nil {
			panic(err)
			hosimi.api.Break()
		}

		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			panic(err)
			hosimi.api.Break()
		}
	}
}