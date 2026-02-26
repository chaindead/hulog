package main

import (
	"hash/fnv"
	"strings"
	"time"

	"github.com/fatih/color"
)

var tsFormats = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02T15:04:05.000Z",
	"2006-01-02T15:04:05.000Z07:00",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05.000",
	"2006-01-02 15:04:05",
}

func formatTimeFn(outFormat string) func(string) string {
	var layout string

	return func(timeStr string) string {
		if layout != "" {
			if t, err := time.Parse(timeStr, layout); err == nil {
				return t.Format(outFormat)
			}
		}

		for _, l := range tsFormats {
			if t, err := time.Parse(l, timeStr); err == nil {
				layout = l

				return t.Format(outFormat)
			}
		}

		return timeStr
	}
}

var keyColors = []*color.Color{
	color.RGB(255, 51, 102),
	color.RGB(102, 204, 102),
	color.RGB(255, 153, 51),
	color.RGB(102, 204, 255),
	color.RGB(204, 153, 255),
	color.RGB(204, 153, 102),
	color.RGB(102, 153, 153),
	color.RGB(255, 153, 153),
	color.RGB(153, 204, 102),
	color.RGB(153, 153, 204),
}

func coloredKey(key string) string {
	h := fnv.New32a()
	h.Write([]byte(key))

	return keyColors[h.Sum32()%uint32(len(keyColors))].Sprint(key)
}

var levelStyles = map[string]struct {
	tag   string
	style *color.Color
}{
	"trace":   {"TRC", color.New(color.FgMagenta)},
	"debug":   {"DBG", color.New(color.FgBlue)},
	"info":    {"INF", color.New(color.FgGreen)},
	"warn":    {"WRN", color.New(color.FgYellow)},
	"warning": {"WRN", color.New(color.FgYellow)},
	"error":   {"ERR", color.New(color.FgRed)},
	"fatal":   {"FTL", color.New(color.Bold, color.FgRed)},
	"panic":   {"PNC", color.New(color.Bold, color.FgRed)},
}

func formatLevel(level string) string {
	lower := strings.ToLower(level)
	if style, ok := levelStyles[lower]; ok {
		return style.style.Sprint("[" + style.tag + "]")
	}
	return "[" + strings.ToUpper(level) + "]"
}
