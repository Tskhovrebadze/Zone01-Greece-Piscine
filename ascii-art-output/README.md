# ASCII Art Generator

A Go program that transforms strings into ASCII art representations.

## Description

ASCII Art Generator is a program that converts input strings into graphical ASCII art representations. It can handle various input characters including:
- Letters (uppercase and lowercase)
- Numbers
- Special characters
- Spaces
- Newlines (`\n`)

## Special Characters and Escape Sequences

Be aware that when entering input into the program, special characters (such as newline \n, backslash \\, etc.) and escape sequences may alter how the string is processed and displayed.

For example:

    Escape sequences like \n (newline) will be interpreted as their respective actions which might result in unexpected outputs.
    Backslashes (\) are treated as escape characters, and if not used properly, they may cause unintended behavior.

If you wish to include a literal backslash or special character in the string, consider escaping it by using double backslashes (\\), or ensure the input string is formatted as expected.

## Features

- Converts text to ASCII art graphics
- Handles various input characters
- Processes newline characters for multi-line output
- Input validation and error handling
- Handles Output flag (Define the name of the file to create and write to ex --output="test.txt")

## Requirements

- Banner file in the project directory:
  - `standard.txt`
  - `shadow.txt`
  - `thinkertoy.txt`


## Installation

1. Clone the repository:
```bash
git clone https://platform.zone01.gr/git/atskhovre/ascii-art-output
cd ascii-art
```

2. Ensure banner file is present in the project directory ascii-art/Data/standard.txt



## Usage

```bash
go run main.go [STRING]
go run main.go [STRING][BANNER]
go run main.go [--output=(fileName)][STRING][BANNER]
```

Example:
```bash
go run main.go "Hello\nWorld"
```


## Testing

Inside the Utils folder, run:
```bash
go test -v
```
