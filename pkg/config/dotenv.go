package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		if lineNum == 1 {
			line = strings.TrimSpace(strings.TrimPrefix(line, "\uFEFF"))
		}

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "export ") || strings.HasPrefix(line, "export\t") {
			line = strings.TrimSpace(line[len("export"):])
		}

		rawKey, rawVal, found := strings.Cut(line, "=")
		if !found {
			return fmt.Errorf("%s:%d: invalid syntax, missing '='", path, lineNum)
		}

		key := strings.TrimSpace(rawKey)
		if key == "" {
			return fmt.Errorf("%s:%d: empty variable name", path, lineNum)
		}

		val, err := parseEnvValue(rawVal)
		if err != nil {
			return fmt.Errorf("%s:%d: %w", path, lineNum, err)
		}

		if _, exits := os.LookupEnv(key); !exits {
			if err := os.Setenv(key, val); err != nil {
				return fmt.Errorf("%s:%d: setenv %q: %w", path, lineNum, key, err)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("%s: read error: %w", path, err)
	}

	return nil
}

func parseEnvValue(raw string) (string, error) {
	val := strings.TrimSpace(raw)
	if val == "" {
		return "", nil
	}

	if val[0] == '"' {
		var b strings.Builder
		escaped := false

		for i := 1; i < len(val); i++ {
			ch := val[i]

			if escaped {
				switch ch {
				case 'n':
					b.WriteByte('\n')
				case 'r':
					b.WriteByte('\r')
				case 't':
					b.WriteByte('\t')
				case '"':
					b.WriteByte('"')
				case '\\':
					b.WriteByte('\\')
				default:
					b.WriteByte('\\')
					b.WriteByte(ch)
				}
				escaped = false
				continue
			}

			if ch == '\\' {
				escaped = true
				continue
			}

			if ch == '"' {
				rest := strings.TrimSpace(val[i+1:])
				if rest != "" && !strings.HasPrefix(rest, "#") {
					return "", fmt.Errorf("unexpected characters after closing double quote")
				}
				return b.String(), nil
			}
			b.WriteByte(ch)
		}
		return "", fmt.Errorf("unclosed double quote")
	}

	if val[0] == '\'' {
		end := strings.IndexByte(val[1:], '\'')

		if end == -1 {
			return "", fmt.Errorf("unclosed single quote")
		}

		rest := strings.TrimSpace(val[end+2:])
		if rest != "" && !strings.HasPrefix(rest, "#") {
			return "", fmt.Errorf("unexpected characters after closing single quote")
		}
		return val[1 : end+1], nil
	}

	for i := 0; i < len(val); i++ {
		if val[i] == '#' && i > 0 && (val[i-1] == ' ' || val[i-1] == '\t') {
			val = strings.TrimSpace(val[:i])
			break
		}
	}

	return val, nil
}
