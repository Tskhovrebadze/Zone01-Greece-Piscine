package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	// Check if there is piped input
	if isPipedInput() {
		// Read the pattern from stdin (piped input)
		input := readInput()

		// Send the input to quadchecker executable
		output, err := runQuadChecker("./quadchecker", input)
		if err != nil {
			fmt.Printf("Error running quadchecker: %v\n", err)
			return
		}

		// Output the result from quadchecker
		fmt.Printf(" %s", output)

		return
	}

	// Otherwise, generate executables
	quadSources := map[string]string{
		"quadA":       quadASource,
		"quadB":       quadBSource,
		"quadC":       quadCSource,
		"quadD":       quadDSource,
		"quadE":       quadESource,
		"quadchecker": quadCheckerSource,
	}

	for name, source := range quadSources {
		if err := compileExecutable(name, source); err != nil {
			fmt.Printf("Failed to compile %s: %v\n", name, err)
			return
		}
	}

	fmt.Println("All executables have been created successfully.")

	moveGoMod()
}

// Check if there is piped input
func isPipedInput() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		fmt.Printf("Error checking stdin: %v\n", err)
		return false
	}
	return (info.Mode() & os.ModeCharDevice) == 0 // True if input is from a pipe
}

// Function to send input to quadchecker and capture its output
func runQuadChecker(executable string, input string) (string, error) {
	cmd := exec.Command(executable) // Specify the quadchecker executable

	// Pipe the input string into quadchecker
	cmd.Stdin = bytes.NewBufferString(input)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr // Print any errors to standard error

	// Run the command
	err := cmd.Run()
	if err != nil {
		return "", err
	}

	// Return the captured output
	return out.String(), nil
}

// Function to compile an executable
func compileExecutable(name, source string) error {
	filename := name + ".go"
	defer os.Remove(filename) // Clean up temporary source file

	// Create the Go file
	if err := os.WriteFile(filename, []byte(source), 0644); err != nil {
		return fmt.Errorf("could not write file: %w", err)
	}

	// Compile the Go file into an executable
	cmd := exec.Command("go", "build", "-o", name, filename)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Read input from stdin
func readInput() string {
	scanner := bufio.NewScanner(os.Stdin)
	var result strings.Builder
	for scanner.Scan() {
		result.WriteString(scanner.Text() + "\n")
	}

	return strings.TrimSpace(result.String())
}

func moveGoMod() {
	// Move go.mod to the project root directory
	cmd := exec.Command("mv", "go.mod", "..")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Run()
}

// Quad A Source
const quadASource = `
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: ./quadA x y")
		return
	}

	x, _ := strconv.Atoi(os.Args[1])
	y, _ := strconv.Atoi(os.Args[2])

	if x <= 0 || y <= 0 {
		return
	}
	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {
			if (row == 0 && col == 0) || (row == 0 && col == x-1) || (row == y-1 && col == 0) || (row == y-1 && col == x-1) {
				fmt.Print("o")
			} else if row == 0 || row == y-1 {
				fmt.Print("-")
			} else if col == 0 || col == x-1 {
				fmt.Print("|")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
`

// Quad B Source
const quadBSource = `
package main

import (
	"fmt"
	"os"
	"strconv"
)

const (
	slashSymbol     = "/"
	backslashSymbol = "\\"
	starSymbol      = "*"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: ./quadB x y")
		return
	}

	x, _ := strconv.Atoi(os.Args[1])
	y, _ := strconv.Atoi(os.Args[2])


if x <= 0 || y <= 0 {
		return
	}
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			switch {
			case i == 0:
				if j == 0 {
					fmt.Print(slashSymbol)
				} else if j == x-1 {
					fmt.Print(backslashSymbol)
				} else {
					fmt.Print(starSymbol)
				}
			case i == y-1:
				if j == 0 {
					fmt.Print(backslashSymbol)
				} else if j == x-1 {
					fmt.Print(slashSymbol)
				} else {
					fmt.Print(starSymbol)
				}
			default:
				if j == 0 || j == x-1 {
					fmt.Print(starSymbol)
				} else {
					fmt.Print(' ')
				}
			}
		}
		fmt.Println()
	}
}
`

// Quad C Source
const quadCSource = `
package main

import (
	"fmt"
	"os"
	"strconv"
)

const (
	firstChar  = "A"
	middleChar = "B"
	lastChar   = "C"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: ./quadC x y")
		return
	}

	x, _ := strconv.Atoi(os.Args[1])
	y, _ := strconv.Atoi(os.Args[2])

		if x <= 0 || y <= 0 {
		return
	}
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			switch {
			case i == 0:
				if j == 0 || j == x-1 {
					fmt.Print(firstChar)
				} else {
					fmt.Print(middleChar)
				}
			case i == y-1:
				if j == 0 || j == x-1 {
					fmt.Print(lastChar)
				} else {
					fmt.Print(middleChar)
				}
			default:
				if j == 0 || j == x-1 {
					fmt.Print(middleChar)
				} else {
					fmt.Print(' ')
				}
			}
		}
		fmt.Println()
	}
}
`

// Quad D Source
const quadDSource = `
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: ./quadD x y")
		return
	}
	x, _ := strconv.Atoi(os.Args[1])
	y, _ := strconv.Atoi(os.Args[2])

	if x <= 0 || y <= 0 {
		return
	}
	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {
			if (row == 0 || row == y-1) && col == 0 {
				fmt.Print("A")
			} else if (row == 0 || row == y-1) && col == x-1 {
				fmt.Print("C")
			} else if row == 0 || row == y-1 {
				fmt.Print("B")
			} else if col == 0 || col == x-1 {
				fmt.Print("B")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
`

// Quad E Source
const quadESource = `
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		return
	}
	xStr := os.Args[1]
	yStr := os.Args[2]

	x, _ := strconv.Atoi(xStr)
	y, _ := strconv.Atoi(yStr)

	if x > 0 && y > 0 {
		for i := 1; i <= y; i++ {
			if i == 1 {
				for j := 1; j <= x; j++ {
					if j == 1 {
						fmt.Print("A")
					} else if j == x {
						fmt.Print("C")
					} else {
						fmt.Print("B")
					}
				}
				fmt.Println()
			} else if i == y {
				for j := 1; j <= x; j++ {
					if j == 1 {
						fmt.Print("C")
					} else if j == x {
						fmt.Print("A")
					} else {
						fmt.Print("B")
					}
				}
				fmt.Println()
			} else {
				for j := 1; j <= x; j++ {
					if j == x || j == 1 {
						fmt.Print("B")
					} else {
						fmt.Print(" ")
					}
				}
				fmt.Println()
			}
		}
	}
}
`
const quadCheckerSource = `
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
)

// Function to run the quadchecker logic
func main() {
	// Read the pattern from stdin (piped input)
	input, x, y := readInput()
	matches := []string{}

	// List of all quad executables to check
	quads := []string{"quadA", "quadB", "quadC", "quadD", "quadE"}

	// Check the input pattern against each quad executable with dynamic dimensions
	for _, quad := range quads {
		cmd := fmt.Sprintf("./%s %d %d", quad, x, y)
		output, err := runCommand(cmd)
		if err == nil && strings.TrimSpace(output) == input {
			matches = append(matches, fmt.Sprintf("[%s] [%d] [%d]", quad, x, y))
		}
	}

	if len(matches) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	// Sort and display results
	sort.Strings(matches)
	fmt.Println(strings.Join(matches, " || "))
}

// Read input from stdin
func readInput() (string, int, int) {
	scanner := bufio.NewScanner(os.Stdin)
	var result strings.Builder
	for scanner.Scan() {
		result.WriteString(scanner.Text() + "\n")
	}

	outputRune := []rune(result.String())
	x, y := counter(outputRune)

	return strings.TrimSpace(result.String()), x, y
}

// Run a command and capture its output
func runCommand(cmd string) (string, error) {
	output, err := exec.Command("bash", "-c", cmd).Output()
	return string(output), err
}

func counter(output []rune) (x, y int) {
	countX := 0
	countY := 0
	flag := true
	for _, s := range output {
		if s == '\n' {
			countY++
			flag = false
		} else {
			if flag {
				countX++
			}
		}
	}
	return countX, countY
}
`
