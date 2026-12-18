// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package logs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/log"
	sdk "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.uber.org/zap"
)

// createLogsSDK creates a new logs SDK instance (internal function for singleton)
func createLogsSDK(ctx context.Context, config Config) (*logsSDK, error) {
	var provider *sdk.LoggerProvider

	// Determine values with fallbacks
	source := config.Source
	if source == "" {
		source = getSource() // fallback: os.Hostname()
	}

	site := config.Site
	if site == "" {
		site = config.ServiceName // fallback: ServiceName
	}

	cloudProvider := config.CloudProvider
	if cloudProvider == "" {
		cloudProvider = "aws" // fallback: aws
	}

	application := config.Application
	if application == "" {
		application = config.ServiceName // fallback: ServiceName
	}

	priority := config.Priority
	if priority == "" {
		priority = "low" // fallback: low
	}

	typeStr := config.Type
	if typeStr == "" {
		typeStr = "logs" // fallback: logs
	}

	standardRef := config.StandardRef
	if len(standardRef) == 0 {
		standardRef = map[string]string{"spec": "OpenTelemetry"} // fallback: OpenTelemetry
	}

	// Build base attributes
	attrs := []attribute.KeyValue{
		// Standard OpenTelemetry semantic conventions
		semconv.ServiceNameKey.String(config.ServiceName),
		semconv.ServiceVersionKey.String(config.ServiceVersion),

		// IPCei-specific service metadata
		attribute.String("source", source),
		attribute.String("site", site),
		attribute.String("cloud_provider", cloudProvider),
		attribute.String("application", application),
		attribute.String("priority", priority),
		attribute.String("type", typeStr),
	}
	attrs = append(attrs, flattenMapToAttributes(standardRef, "standard_ref")...)

	// Initialize labels with default values if not set
	if config.Labels == nil {
		config.Labels = make(map[string]string)
	}

	// Set default label values if not already present
	// These functions try multiple sources: Kubernetes files, env vars, then "unknown"
	if _, exists := config.Labels["node"]; !exists {
		config.Labels["node"] = getNodeName()
	}
	if _, exists := config.Labels["pod"]; !exists {
		config.Labels["pod"] = getPodName()
	}
	if _, exists := config.Labels["namespace"]; !exists {
		config.Labels["namespace"] = getNamespace()
	}

	// Flatten labels as labels.<key> attributes (not a JSON blob)
	attrs = append(attrs, flattenMapToAttributes(config.Labels, "labels")...)

	// Create resource with service-level fields (static, set once during initialization)
	res, err := resource.New(ctx,
		resource.WithAttributes(attrs...),
	)
	if err != nil {
		return nil, errors.New("failed to create resource for logs SDK")
	}

	// Set environment variable for OTLP exporter
	os.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", config.OTLPEndpoint)

	// Create OTLP HTTP exporter using environment variable
	exporter, err := otlploghttp.New(ctx)
	if err != nil {
		zap.L().Debug("Failed to create OTLP exporter, continuing without it", zap.Error(err))
		// Create logger provider without exporter
		provider = sdk.NewLoggerProvider(
			sdk.WithResource(res),
		)
	} else {
		zap.L().Info("OTLP exporter created successfully")
		// Create logger provider with batch processor
		provider = sdk.NewLoggerProvider(
			sdk.WithResource(res),
			sdk.WithProcessor(sdk.NewBatchProcessor(exporter)),
		)
	}

	// Set global logger provider
	//otel.SetLoggerProvider(provider)
	// Create logger directly from provider (no global setting needed)
	logger := provider.Logger("ipcei-observability-sdk-logs")

	// Set default values for local logging
	enableLocalLogging := true // Default to true
	if config.EnableLocalLogging != nil {
		enableLocalLogging = *config.EnableLocalLogging
	}

	logFormat := config.LogFormat
	if logFormat == "" {
		logFormat = FormatSimple
	}

	showAttributes := true // Default to true
	if config.ShowAttributes != nil {
		showAttributes = *config.ShowAttributes
	}

	showOutputChannel := true // Default to true
	if config.ShowOutputChannel != nil {
		showOutputChannel = *config.ShowOutputChannel
	}

	enableDebug := true // Default to true
	if config.EnableDebug != nil {
		enableDebug = *config.EnableDebug
	}

	return &logsSDK{
		ctx:                ctx,
		logger:             logger,
		provider:           provider,
		enableLocalLogging: enableLocalLogging,
		logFormat:          logFormat,
		showAttributes:     showAttributes,
		showOutputChannel:  showOutputChannel,
		enableDebug:        enableDebug,
	}, nil
}

// Lifecycle methods
// Close gracefully shuts down the logs service
func (s *logsSDK) Close() error {
	if s.provider != nil {
		if err := s.provider.Shutdown(s.ctx); err != nil {
			return errors.New("failed to shutdown logger provider")
		}
	}

	zap.L().Info("Logs service closed successfully")
	return nil
}

// RecordLogInfo records an info level log
func (s *logsSDK) RecordLogInfo(msg string, keyAndValues ...any) error {
	// Replace placeholders in message
	formattedMsg := replacePlaceholders(msg, keyAndValues...)

	// Local logging
	s.logLocally("info", formattedMsg, keyAndValues...)

	record := log.Record{}
	record.SetBody(log.StringValue(formattedMsg))
	record.SetSeverity(log.SeverityInfo)
	record.SetSeverityText("INFO")

	// Set timestamp natively on the record (more efficient)
	now := time.Now()
	record.SetTimestamp(now)

	// Add message-specific attributes (generated dynamically)
	record.AddAttributes(
		log.String("uuid", getUUID()),
		log.String("timestamp", now.UTC().Format(time.RFC3339Nano)),
	)

	// Add user-provided attributes
	record.AddAttributes(s.convertKeyValues(keyAndValues...)...)

	s.logger.Emit(s.ctx, record)
	return nil
}

// RecordLogWarn records a warning level log
func (s *logsSDK) RecordLogWarn(msg string, keyAndValues ...any) error {
	// Replace placeholders in message
	formattedMsg := replacePlaceholders(msg, keyAndValues...)

	// Local logging
	s.logLocally("warn", formattedMsg, keyAndValues...)

	record := log.Record{}
	record.SetBody(log.StringValue(formattedMsg))
	record.SetSeverity(log.SeverityWarn)
	record.SetSeverityText("WARN")

	// Set timestamp natively on the record (more efficient)
	now := time.Now()
	record.SetTimestamp(now)

	// Add message-specific attributes (generated dynamically)
	record.AddAttributes(
		log.String("uuid", getUUID()),
		log.String("timestamp", now.UTC().Format(time.RFC3339Nano)),
	)

	// Add user-provided attributes
	record.AddAttributes(s.convertKeyValues(keyAndValues...)...)

	s.logger.Emit(s.ctx, record)
	return nil
}

// RecordLogDebug records a debug level log
func (s *logsSDK) RecordLogDebug(msg string, keyAndValues ...any) error {
	// Replace placeholders in message
	formattedMsg := replacePlaceholders(msg, keyAndValues...)

	// Local logging (only if debug is enabled)
	if s.enableDebug {
		s.logLocally("debug", formattedMsg, keyAndValues...)
	}

	record := log.Record{}
	record.SetBody(log.StringValue(formattedMsg))
	record.SetSeverity(log.SeverityDebug)
	record.SetSeverityText("DEBUG")

	// Set timestamp natively on the record (more efficient)
	now := time.Now()
	record.SetTimestamp(now)

	// Add message-specific attributes (generated dynamically)
	record.AddAttributes(
		log.String("uuid", getUUID()),
		log.String("timestamp", now.UTC().Format(time.RFC3339Nano)),
	)

	// Add user-provided attributes
	record.AddAttributes(s.convertKeyValues(keyAndValues...)...)

	s.logger.Emit(s.ctx, record)
	return nil
}

// RecordLogError records an error level log
func (s *logsSDK) RecordLogError(msg string, err error, keyAndValues ...any) error {
	// Use recover to prevent panic from crashing the application
	defer func() {
		if r := recover(); r != nil {
			// Log the panic locally but don't crash
			fmt.Fprintf(os.Stderr, "[logs SDK] panic recovered in RecordLogError: %v\n", r)
		}
	}()

	// Early return if SDK instance is nil (should not happen, but be safe)
	if s == nil {
		fmt.Fprintf(os.Stderr, "[logs SDK] RecordLogError called with nil SDK instance\n")
		return nil
	}

	// Handle nil error case
	var errorMsg string
	if err != nil {
		errorMsg = err.Error()
	} else {
		errorMsg = "no error details provided"
	}

	// Replace placeholders in message (including %error if present)
	errorKeyValues := append(keyAndValues, "error", errorMsg)
	formattedMsg := replacePlaceholders(msg, errorKeyValues...)

	// Local logging (safe, logLocally checks enableLocalLogging internally)
	s.logLocally("error", formattedMsg, errorKeyValues...)

	record := log.Record{}
	record.SetBody(log.StringValue(formattedMsg))
	record.SetSeverity(log.SeverityError)
	record.SetSeverityText("ERROR")

	// Set timestamp natively on the record (more efficient)
	now := time.Now()
	record.SetTimestamp(now)

	// Add message-specific attributes (generated dynamically)
	record.AddAttributes(
		log.String("uuid", getUUID()),
		log.String("timestamp", now.UTC().Format(time.RFC3339Nano)),
	)

	// Add error and user-provided attributes
	attrs := s.convertKeyValues(keyAndValues...)
	attrs = append(attrs, log.String("error", errorMsg))
	record.AddAttributes(attrs...)

	// Safely emit the record, handle potential nil logger or context
	if s.logger != nil && s.ctx != nil {
		s.logger.Emit(s.ctx, record)
	}
	return nil
}

// NewLogSdk creates and initializes the singleton logs SDK instance
// This function implements a singleton pattern - calling it multiple times
// will initialize the singleton only once (the first configuration is used).
func NewLogSdk(ctx context.Context, opts ...Option) error {
	var config Config
	for _, opt := range opts {
		if err := opt(&config); err != nil {
			return err
		}
	}
	return getInstance(ctx, config)
}

// Aliases for NewLogSdk to match metrics SDK naming conventions
var (
	// New is an alias for NewLogSdk - matches metrics.New()
	New = NewLogSdk

	// NewLogSDK is an alias for NewLogSdk - matches metrics naming pattern
	NewLogSDK = NewLogSdk
)
