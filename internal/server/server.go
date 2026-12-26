package internal

import(
	"net/http"
	"github.com/admin11467/Hoshimi-SDK/runtime"
	Hoshimi "github.com/admin11467/Hoshimi-SDK"
)

func ServerSetUp(){
	mux := http.NewServeMux()
	mux.HandleFunc("POST /h/runtime/start",startJob)

	http.ListenAndServe(Hoshimi.Config.HoshimiServerPort,mux)
}

func startJob(w http.ResponseWriter, r *http.Request){
	close(runtime.StartChannel)
	w.WriteHeader(http.StatusOK)
}