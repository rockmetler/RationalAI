// +build ignore

package main

import (
	"fmt"
	"log"
	"os"

	"codegen/cli"
)

func TestMain() {
	fmt.Println("STEP 1: Starting...")
	os.Stdout.Sync()
	fmt.Println("STEP 2: Creating app...")
	os.Stdout.Sync()
	app := cli.NewApp()
	fmt.Println("STEP 3: App created!")
	os.Stdout.Sync()
	fmt.Println("STEP 4: Running app...")
	os.Stdout.Sync()
	if err := app.Run(); err != nil {
		log.Fatalf("Error: %v", err)
	}
}
