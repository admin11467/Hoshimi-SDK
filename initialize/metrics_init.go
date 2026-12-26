package initialize

import(
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	//"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var Reg *prometheus.Registry

func MetricsInit() {
	Reg = prometheus.NewRegistry()

	http.Handle("/metrics", promhttp.HandlerFor(Reg, promhttp.HandlerOpts{}))
}