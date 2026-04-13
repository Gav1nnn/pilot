package ui

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func PickOne(prompt string, options []string) (int, error) {
	if len(options) == 0 {
		return -1, errors.New("no options")
	}
	if len(options) == 1 {
		return 0, nil
	}
	if !isInteractive() {
		return -1, errors.New("multiple matches in non-interactive mode; provide a more specific query")
	}

	fmt.Fprintln(os.Stderr, prompt)
	for i, option := range options {
		fmt.Fprintf(os.Stderr, "  %d) %s\n", i+1, option)
	}
	fmt.Fprint(os.Stderr, "Select an item by number: ")

	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return -1, err
	}
	line = strings.TrimSpace(line)
	idx, err := strconv.Atoi(line)
	if err != nil {
		return -1, fmt.Errorf("invalid selection: %s", line)
	}
	if idx < 1 || idx > len(options) {
		return -1, fmt.Errorf("selection out of range: %d", idx)
	}
	return idx - 1, nil
}

func isInteractive() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}
