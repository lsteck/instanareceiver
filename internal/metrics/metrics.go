package metrics

import (
	"fmt"
	"os"
)

func ExtractMetrics() {
	fmt.Println("Extracting Metrics Update")
	testENV := os.Getenv("TEST_ENV")
	fmt.Println("TEST_ENV:", testENV)

}
