package internal

import(
	"net/http"
	"github.com/admin11467/Hoshimi-SDK/runtime"
	Hoshimi "github.com/admin11467/Hoshimi-SDK"
	metrics "github.com/admin11467/Hoshimi-SDK/metrics"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func ServerSetUp(){
	mux := http.NewServeMux()
	mux.HandleFunc("POST /h/runtime/start",startJob)

	mux.Handle("/metrics", promhttp.HandlerFor(metrics.Prometheus, promhttp.HandlerOpts{}))

	http.ListenAndServe(Hoshimi.Config.HoshimiServerPort,mux)
}

func startJob(w http.ResponseWriter, r *http.Request){
	close(runtime.StartChannel)
	w.WriteHeader(http.StatusOK)
}