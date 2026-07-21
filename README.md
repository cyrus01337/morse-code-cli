# Morse Code CLI

CLI tool written in Go to act as a codec for morse code for the sake of
experimentation and to practice writing Golang.

### Usage
```sh
# Convert text to morse code
go run . --encode Hello, world!

# Convert morse code back to readable text
go run . --decode .... . .-.. .-.. --- --..-- / .-- --- .-. .-.. -.. -.-.--
```
