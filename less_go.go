package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

const pageSize = 10

type FileData struct {
	name  string
	lines []string
}

func readFile(name string) ([]string, error) {
	file, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, nil
}

func clear() {
	fmt.Print("\033[H\033[2J")
}

func display(file FileData, start int, showNumbers bool, index, total int) {
	clear()
	end := start + pageSize
	if end > len(file.lines) {
		end = len(file.lines)
	}

	for i := start; i < end; i++ {
		if showNumbers {
			fmt.Printf("%4d %s\n", i+1, file.lines[i])
		} else {
			fmt.Println(file.lines[i])
		}
	}

	fmt.Printf("\n%s (file %d of %d)\n", file.name, index+1, total)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("Missing filename")
		return
	}

	showNumbers := false
	var filenames []string

	for _, a := range args {
		if a == "-n" {
			showNumbers = true
		} else {
			filenames = append(filenames, a)
		}
	}

	if len(filenames) == 0 {
		fmt.Println("Missing filename")
		return
	}

	var files []FileData
	for _, name := range filenames {
		lines, err := readFile(name)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		files = append(files, FileData{name, lines})
	}

	oldState, _ := term.MakeRaw(int(os.Stdin.Fd()))
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	reader := bufio.NewReader(os.Stdin)

	fileIndex := 0
	pos := 0

	for {
		display(files[fileIndex], pos, showNumbers, fileIndex, len(files))

		key, _ := reader.ReadByte()

		switch key {
		case 'q':
			return
		case ' ':
			pos += pageSize
		case 'b':
			pos -= pageSize
		case 'g':
			pos = 0
		case 'G':
			pos = len(files[fileIndex].lines) - pageSize
		case ':':
			cmd, _ := reader.ReadString('\n')
			cmd = strings.TrimSpace(cmd)
			if cmd == "n" && fileIndex < len(files)-1 {
				fileIndex++
				pos = 0
			} else if cmd == "p" && fileIndex > 0 {
				fileIndex--
				pos = 0
			} else if cmd == "x" {
				fileIndex = 0
				pos = 0
			}
		case 27: // arrows
			reader.ReadByte()
			dir, _ := reader.ReadByte()
			switch dir {
			case 'A':
				pos--
			case 'B':
				pos++
			}
		}

		if pos < 0 {
			pos = 0
		}
		if pos > len(files[fileIndex].lines)-pageSize {
			pos = len(files[fileIndex].lines) - pageSize
		}
		if pos < 0 {
			pos = 0
		}
	}
}
