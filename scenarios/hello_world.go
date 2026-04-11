package scenarios

import "fmt"

func PrintHello() error {
	name := "World"
	if name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	fmt.Printf("Hello, %s!\n", name)
	return nil
}
