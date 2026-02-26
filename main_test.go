package main

import "testing"

var benchCfg = &config{
	tsField:    "ts",
	tsFormat:   "15:04:05",
	levelField: "level",
	msgField:   "msg",
	exclude: map[string]struct{}{
		"ex":  {},
		"ex2": {},
		"ex3": {},
	},
}

var lines = map[string]string{
	"Simple":     `{"ts":"2025-06-15T10:32:01Z","level":"info","msg":"server started","port":8080}`,
	"Exclude":    `{"ts":"2025-06-15T10:32:01Z","level":"info","msg":"server started","port":8080,"ex":1,"ex2":1,"ex3":1}`,
	"Nested":     `{"ts":"2025-06-15T10:32:01Z","level":"error","msg":"request failed","http":{"method":"POST","path":"/api/v1/users","status":500},"latency":0.235}`,
	"ManyFields": `{"ts":"2025-06-15T10:32:01Z","level":"warn","msg":"slow query","db":"postgres","query":"SELECT *","duration":1.23,"rows":1000,"user":"admin","host":"db-1","region":"us-east-1","trace_id":"abc123"}`,
	"NonJSON":    `this is just a plain text log line with no JSON`,
}

// BenchmarkProcessLineV2
// BenchmarkProcessLineV2/Nested
// BenchmarkProcessLineV2/Nested-12         	  820203	      1399 ns/op
// BenchmarkProcessLineV2/ManyFields
// BenchmarkProcessLineV2/ManyFields-12     	  574364	      2056 ns/op
// BenchmarkProcessLineV2/NonJSON
// BenchmarkProcessLineV2/NonJSON-12        	397190538	         3.016 ns/op
// BenchmarkProcessLineV2/Simple
// BenchmarkProcessLineV2/Simple-12         	 1488984	       804.6 ns/op
// BenchmarkProcessLineV2/Exclude
// BenchmarkProcessLineV2/Exclude-12        	 1302651	       920.4 ns/op
func BenchmarkProcessLineV2(b *testing.B) {
	ft := formatTimeFn("15:04:05")
	for name, line := range lines {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				processLine(line, benchCfg, ft)
			}
		})
	}
}
