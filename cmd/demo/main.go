package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-agriculture-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "observation", Priority: 5},
		{ID: "secondary", Action: "observation", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Agricultural operations: %v\n", result.Accepted)
}
