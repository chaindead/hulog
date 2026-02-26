package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"sort"
	"strings"
	"time"

	flag "github.com/spf13/pflag"
)

var ansiColors = []string{
	"\033[38;5;204m",
	"\033[38;5;114m",
	"\033[38;5;215m",
	"\033[38;5;117m",
	"\033[38;5;183m",
	"\033[38;5;180m",
	"\033[38;5;109m",
	"\033[38;5;217m",
	"\033[38;5;150m",
	"\033[38;5;146m",
}

const (
	ansiReset   = "\033[0m"
	ansiBold    = "\033[1m"
	ansiDim     = "\033[2m"
	ansiRed     = "\033[31m"
	ansiGreen   = "\033[32m"
	ansiYellow  = "\033[33m"
	ansiBlue    = "\033[34m"
	ansiMagenta = "\033[35m"
	ansiCyan    = "\033[36m"
	ansiWhite   = "\033[37m"
)

var levelStyles = map[string]struct {
	tag   string
	color string
}{
	"trace":   {"TRC", ansiMagenta},
	"debug":   {"DBG", ansiBlue},
	"info":    {"INF", ansiGreen},
	"warn":    {"WRN", ansiYellow},
	"warning": {"WRN", ansiYellow},
	"error":   {"ERR", ansiRed},
	"fatal":   {"FTL", ansiBold + ansiRed},
	"panic":   {"PNC", ansiBold + ansiRed},
}

var tsFormats = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02T15:04:05.000Z",
	"2006-01-02T15:04:05.000Z07:00",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05.000",
	"2006-01-02 15:04:05",
}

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

	for scanner.Scan() {
		fmt.Println(processLine(scanner.Text(), &cfg))
	}
}

func processLine(line string, cfg *config) string {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return line
	}

	var data any
	dec := json.NewDecoder(strings.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&data); err != nil {
		return line
	}

	obj, ok := data.(map[string]any)
	if !ok {
		return line
	}

	var b strings.Builder

	if tsRaw, ok := obj[cfg.tsField]; ok {
		b.WriteString(ansiDim)
		b.WriteString(formatTimestamp(tsRaw, cfg.tsFormat))
		b.WriteString(ansiReset)
		b.WriteByte(' ')
	}

	if lvlRaw, ok := obj[cfg.levelField]; ok {
		b.WriteString(formatLevel(fmt.Sprint(lvlRaw)))
		b.WriteByte(' ')
	}

	if msgRaw, ok := obj[cfg.msgField]; ok {
		b.WriteString(ansiBold)
		b.WriteString(fmt.Sprint(msgRaw))
		b.WriteString(ansiReset)
	}

	skip := map[string]struct{}{
		cfg.tsField:    {},
		cfg.levelField: {},
		cfg.msgField:   {},
	}
	for k := range cfg.exclude {
		skip[k] = struct{}{}
	}

	var pairs []string
	flatten(obj, "", skip, &pairs)

	if len(pairs) > 0 {
		b.WriteByte(' ')
		b.WriteString(strings.Join(pairs, " "))
	}

	return b.String()
}

func formatTimestamp(raw any, outFormat string) string {
	s := fmt.Sprint(raw)

	for _, layout := range tsFormats {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format(outFormat)
		}
	}

	if n, ok := raw.(json.Number); ok {
		if epoch, err := n.Int64(); err == nil {
			return time.Unix(epoch, 0).Format(outFormat)
		}
		if epoch, err := n.Float64(); err == nil {
			sec := int64(epoch)
			nsec := int64((epoch - float64(sec)) * 1e9)
			return time.Unix(sec, nsec).Format(outFormat)
		}
	}

	return s
}

func formatLevel(level string) string {
	lower := strings.ToLower(level)
	if style, ok := levelStyles[lower]; ok {
		return style.color + "[" + style.tag + "]" + ansiReset
	}
	return "[" + strings.ToUpper(level) + "]"
}

func flatten(obj map[string]any, prefix string, skip map[string]struct{}, pairs *[]string) {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		topKey := k
		if prefix == "" {
			if _, ok := skip[topKey]; ok {
				continue
			}
		}

		fullKey := k
		if prefix != "" {
			fullKey = prefix + "." + k
		}

		if _, ok := skip[fullKey]; ok {
			continue
		}

		switch val := obj[k].(type) {
		case map[string]any:
			flatten(val, fullKey, skip, pairs)
		default:
			*pairs = append(*pairs, colorForKey(fullKey)+fullKey+ansiReset+"="+formatScalar(obj[k]))
		}
	}
}

func colorForKey(key string) string {
	h := fnv.New32a()
	h.Write([]byte(key))
	idx := h.Sum32() % uint32(len(ansiColors))
	return ansiColors[idx]
}

func formatScalar(v any) string {
	switch val := v.(type) {
	case string:
		if strings.ContainsAny(val, " \t\"\\") {
			return fmt.Sprintf("%q", val)
		}
		return val
	case json.Number:
		return val.String()
	case bool:
		if val {
			return "true"
		}
		return "false"
	case nil:
		return "null"
	case []any:
		b, _ := json.Marshal(val)
		return string(b)
	default:
		return fmt.Sprintf("%v", val)
	}
}
