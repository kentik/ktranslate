package otel

import (
	"context"
	"log/slog"
	"strings"

	jsoniter "github.com/json-iterator/go"
	go_metrics "github.com/kentik/go-metrics"

	"github.com/kentik/ktranslate/pkg/eggs/logger"
	"github.com/kentik/ktranslate/pkg/formats"
	"github.com/kentik/ktranslate/pkg/kt"
)

/**
This is a stub sink because otel format handles most of the outputs.

Just here to allow logs and syslog values from the logTee to go outbound.
*/

var json = jsoniter.ConfigFastest

const (
	HttpHostname = "ktranslate"
)

type OtelSink struct {
	logger.ContextL

	registry go_metrics.Registry
	metrics  *OtelMetric
	logTee   chan string
}

type OtelMetric struct {
	DeliveryLogs go_metrics.Meter
}

func NewSink(log logger.Underlying, registry go_metrics.Registry, logTee chan string) (*OtelSink, error) {
	nr := OtelSink{
		ContextL: logger.NewContextLFromUnderlying(logger.SContext{S: "otelSink"}, log),
		registry: registry,
		metrics: &OtelMetric{
			DeliveryLogs: go_metrics.GetOrRegisterMeter("delivery_logs_otel", registry),
		},
		logTee: logTee,
	}

	return &nr, nil
}

func (s *OtelSink) Init(ctx context.Context, format formats.Format, compression kt.Compression, fmtr formats.Formatter) error {

	// Send logs on if this is set.
	if s.logTee != nil {
		go s.watchLogs(ctx)
	}

	s.Infof("Exporting logs via otel")
	return nil
}

func (s *OtelSink) Send(ctx context.Context, payload *kt.Output) {
	// Noop here because we don't expect to send anything from otel format.
}

func (s *OtelSink) Close() {}

func (s *OtelSink) HttpInfo() map[string]float64 {
	return map[string]float64{
		"DeliveryLogs": s.metrics.DeliveryLogs.Rate1(),
	}
}

func parseSyslogSeverity(line string) (slog.Level, bool) {
	sev := json.Get([]byte(line), "severity")
	switch sev.ValueType() {
	case jsoniter.NumberValue:
		switch sev.ToInt() {
		case 0, 1, 2, 3: // Emergency, Alert, Critical, Error
			return slog.LevelError, true
		case 4: // Warning
			return slog.LevelWarn, true
		case 5, 6: // Notice, Informational
			return slog.LevelInfo, true
		case 7: // Debug
			return slog.LevelDebug, true
		}
	case jsoniter.StringValue:
		switch strings.ToLower(strings.TrimSpace(sev.ToString())) {
		case "emerg", "emergency", "alert", "crit", "critical", "err", "error", "fatal", "panic":
			return slog.LevelError, true
		case "warn", "warning":
			return slog.LevelWarn, true
		case "debug", "trace":
			return slog.LevelDebug, true
		case "notice", "info", "informational":
			return slog.LevelInfo, true
		}
	}
	return slog.LevelInfo, false
}

func parseLogLevel(line string) slog.Level {
	if strings.HasPrefix(line, "{") {
		if lvl, ok := parseSyslogSeverity(line); ok {
			return lvl
		}
		return slog.LevelInfo
	}
	// ktranslate log header format: "<timestamp> <service> [<Level>] <message>"
	fields := strings.SplitN(line, " ", 4)
	if len(fields) < 3 {
		return slog.LevelInfo
	}
	switch fields[2] {
	case "[Error]", "[Panic]", "[Fatal]":
		return slog.LevelError
	case "[Warn]":
		return slog.LevelWarn
	case "[Debug]":
		return slog.LevelDebug
	default:
		return slog.LevelInfo
	}
}

// Forwards any logs recieved to the NR log API.
func (s *OtelSink) watchLogs(ctx context.Context) {
	s.Infof("Receiving logs...")
	for {
		select {
		case log := <-s.logTee:
			slog.LogAttrs(ctx, parseLogLevel(log), log)
			s.metrics.DeliveryLogs.Mark(1)
		case <-ctx.Done():
			s.Infof("Logs received")
			return
		}
	}
}
