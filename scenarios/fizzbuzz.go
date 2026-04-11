package scenarios

import "fmt"

func FizzBuzz(n int) error {
	if n <= 0 {
		return fmt.Errorf("n must be positive")
	}

	for i := 1; i <= n; i++ {
		output := ""
		if i%3 == 0 {
			output += "Fizz"
		}
		if i%5 == 0 {
			output += "Buzz"
		}
		if output == "" {
			output = fmt.Sprintf("%d", i)
		}
		fmt.Println(output)
	}
	return nil
}
