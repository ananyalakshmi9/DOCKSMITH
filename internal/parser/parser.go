package parser

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Instruction struct {
	Op       string
	Raw      string
	Args     string
	JSONArgs []string
}

func Parse(filePath string) ([]Instruction, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var insts []Instruction
	scanner := bufio.NewScanner(f)
	line := 0

	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}

		parts := strings.SplitN(text, " ", 2)
		op := strings.ToUpper(parts[0])
		var arg string
		if len(parts) > 1 {
			arg = strings.TrimSpace(parts[1])
		}

		inst := Instruction{Op: op, Raw: text, Args: arg}

		switch op {
		case "FROM", "COPY", "RUN", "WORKDIR", "ENV":
			// valid
		case "CMD":
			if err := json.Unmarshal([]byte(arg), &inst.JSONArgs); err != nil {
				return nil, fmt.Errorf("line %d: CMD must be valid JSON array", line)
			}
		default:
			return nil, fmt.Errorf("line %d: unrecognized instruction %s", line, op)
		}
		insts = append(insts, inst)
	}

	return insts, scanner.Err()
}
