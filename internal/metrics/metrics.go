package metrics

import "github.com/prometheus/client_golang/prometheus"

var OrdersIssuedTotal = prometheus.NewCounter(prometheus.CounterOpts{
	Namespace: "pvz",
	Name:      "orders_issued_total",
	Help:      "total successfully issued orders",
})

func MustRegister() {
	_ = prometheus.Register(OrdersIssuedTotal)
}
