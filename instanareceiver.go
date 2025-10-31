package main

import (
	"fmt"

	"github.com/lsteck/instanareceiver/internal/instrumentation"

	"github.com/lsteck/instanareceiver/internal/metrics"
)

func main() {
	fmt.Println("Start extractor main")
	instrumentation.ExtractInstrumentation()
	metrics.ExtractMetrics()

}
