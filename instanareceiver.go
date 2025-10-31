package main

import (
	"fmt"

	"instanareceiver/internal/instrumentation"
	"instanareceiver/internal/metrics"
)

func main() {
	fmt.Println("Start extractor main")
	instrumentation.ExtractInstrumentation()
	metrics.ExtractMetrics()

}
