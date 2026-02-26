package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	flag "github.com/spf13/pflag"
)

type config struct {
	tsField    string
	tsFormat   string
	levelField string
	msgField   string
	exclude    map[string]struct{}
}

func main() {
	var (
		tsField    string
		tsFormat   string
		levelField string
		msgField   string
		excludes   []string
	)

	flag.StringVar(&tsField, "ts-field", "ts", "JSON field name for timestamp")
	flag.StringVar(&tsFormat, "ts-format", "15:04:05", "Go time format for output")
	flag.StringVar(&levelField, "level-field", "level", "JSON field name for log level")
	flag.StringVar(&msgField, "msg-field", "msg", "JSON field name for message")
	flag.StringArrayVarP(&excludes, "exclude", "e", nil, "fields to exclude (separated by comma)")
	flag.Parse()

	excludeSet := make(map[string]struct{}, len(excludes))
	for _, e := range excludes {
		fields := strings.Split(e, ",")
		for _, field := range fields {
			excludeSet[strings.TrimSpace(field)] = struct{}{}
		}
	}

	cfg := config{
		tsField:    tsField,
		tsFormat:   tsFormat,
		levelField: levelField,
		msgField:   msgField,
		exclude:    excludeSet,
	}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	formatTime := formatTimeFn(cfg.tsFormat)

	for scanner.Scan() {
		fmt.Println(processLine(scanner.Text(), &cfg, formatTime))
	}
}
