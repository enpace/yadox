package main

import (
	"fmt"

	"github.com/enpace/jsondoc/cmd"
)

func main() {
	// You can perform any pre-run wiring here
	fmt.Println("jsondoc CLI starting...")
	cmd.Execute()
}
