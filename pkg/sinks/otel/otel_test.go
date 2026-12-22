package otel

import (
	"log/slog"
	"testing"
)

func TestParseLogLevel(t *testing.T) {
	cases := []struct {
		line string
		want slog.Level
	}{
		{"2026-12-10T18:45:36.104+00:00 ktranslate/snmp-srl-hq [Warn] KTranslate>leaf1 timeout", slog.LevelWarn},
		{"2026-12-10T18:45:36.104+00:00 ktranslate/snmp-srl-hq [Error] failed to walk", slog.LevelError},
		{"2026-12-10T18:45:36.104+00:00 ktranslate/snmp-srl-hq [Panic] crash", slog.LevelError},
		{"2026-12-10T18:45:36.104+00:00 ktranslate/snmp-srl-hq [Fatal] exit", slog.LevelError},
		{"2026-12-10T18:45:36.104+00:00 ktranslate/snmp-srl-hq [Debug] poll took 12ms", slog.LevelDebug},
		{"2026-12-10T18:45:36.104+00:00 ktranslate/snmp-srl-hq [Info] started", slog.LevelInfo},
		{"plain unstructured line", slog.LevelInfo},
		// RFC 5424/3164 syslog JSON lines (numeric severity 0-7)
		{`{"device_name":"leaf1","severity":0,"message":"system unusable"}`, slog.LevelError},
		{`{"device_name":"leaf1","severity":3,"message":"interface error"}`, slog.LevelError},
		{`{"device_name":"leaf1","severity":4,"message":"Unable to retrieve TLS profile"}`, slog.LevelWarn},
		{`{"device_name":"leaf1","severity":5,"message":"config committed"}`, slog.LevelInfo},
		{`{"device_name":"leaf1","severity":6,"message":"peer up"}`, slog.LevelInfo},
		{`{"device_name":"leaf1","severity":7,"message":"packet trace"}`, slog.LevelDebug},
		// String severity fallback and missing severity
		{`{"device_name":"leaf1","severity":"warning","message":"high temp"}`, slog.LevelWarn},
		{`{"device_name":"leaf1","severity":"ERR","message":"link down"}`, slog.LevelError},
		{`{"device_name":"leaf1","message":"no severity field"}`, slog.LevelInfo},
		// Body markers must not override header severity or JSON without severity
		{"2026-12-10T18:45:36.104+00:00 ktranslate/snmp-srl-hq [Warn] device reported [Error] in body", slog.LevelWarn},
		{"2026-12-10T18:45:36.104+00:00 ktranslate/snmp-srl-hq [Info] forwarded [Warn] and [Error] text", slog.LevelInfo},
		{`{"device_name":"leaf1","message":"no severity field [Error] in body"}`, slog.LevelInfo},
		{`{"device_name":"leaf1","severity":"unknown","message":"body has [Error] marker"}`, slog.LevelInfo},
	}
	for _, tc := range cases {
		if got := parseLogLevel(tc.line); got != tc.want {
			t.Errorf("parseLogLevel(%q) = %v, want %v", tc.line, got, tc.want)
		}
	}
}
