package metrics

import(
	//"github.com/prometheus/client_golang/prometheus"
	//"github.com/prometheus/client_golang/prometheus/collectors"
	//"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/admin11467/Hoshimi-SDK/initialize"
)

var Prometheus =  initialize.Reg

func New(){
	Prometheus.Gather()
}