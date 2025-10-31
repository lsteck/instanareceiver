package main

import (
	"fmt"
	"log"
	"os"

	"github.com/lsteck/instanareceiver/internal/instrumentation"

	"github.com/lsteck/instanareceiver/internal/metrics"

	"github.com/dotenv-org/godotenvvault"
)

func main() {
	err := godotenvvault.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	fmt.Println("Start extractor main")
	testENV := os.Getenv("TEST_ENV")
	fmt.Println("TEST_ENV: ", testENV)
	instrumentation.ExtractInstrumentation()
	metrics.ExtractMetrics()

}
