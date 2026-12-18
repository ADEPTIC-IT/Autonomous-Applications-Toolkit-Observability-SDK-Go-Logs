<!--
SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)

SPDX-License-Identifier: Apache-2.0
-->

# Observability SDK - Go (Logs)

An OpenTelemetry SDK wrapper for structured logging with OTLP export.

## Features

- **OTLP Integration**: Automatically sends logs to OpenTelemetry Collector
- **Standard Log Levels**: Info, Warn, Debug, Error logging channels
- **Structured Logging**: Key-value pairs for contextual attributes
- **Customizable Look & Feel**: Different display formats and color highlight feature
- **Robust Implementation**: Graceful fallback if OTLP export fails, local log is still available
- **Flexible Configuration**: Toggle attributes, disable local logging, combine options as needed

## LogsManager Interface - API Reference

- `RecordLogInfo(msg, keyAndValues...)` - Log info level messages
- `RecordLogWarn(msg, keyAndValues...)` - Log warning level messages
- `RecordLogDebug(msg, keyAndValues...)` - Log debug level messages
- `RecordLogError(msg, err, keyAndValues...)` - Log error level messages with error object
- `Close()` - Gracefully shutdown the SDK

## Installation

```bash
go get github.com/ADEPTIC-IT/Autonomous-Applications-Toolkit-Observability-SDK-Go-Logs@latest
```

## Quick Start

### Usage

```go
package main

import (
	"context"
	"errors"
	"github.com/ADEPTIC-IT/Autonomous-Applications-Toolkit-Observability-SDK-Go-Logs/src/logs"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize the singleton ONCE at application startup
	err := logs.New(ctx,
		logs.WithServiceInfo("MyService", "1.0.0"), // Service and Service version
		logs.WithEndpoint("http://localhost:4318"), // OTEL collector (http)
		logs.Format(logs.FormatPretty),             // Optional: set format
		logs.ShowAttributes(true),                  // Optional: show attributes
	)
	if err != nil {
		panic(err)
	}
	defer logs.Close() // Package-level Close()

	// Use package-level functions ANYWHERE in your code
	// No need to pass the SDK instance around!
    // Placeholder syntax: %key_name will be replaced with the value of "key_name"
	logs.RecordLogInfo("Service %service_name started successfully (version: %version)",
        "service_name", "MyService",
        "version", "1.0.0",
        "port", 8080,
	)

	logs.RecordLogWarn("High memory usage detected",
		"memory_usage", 85.5,
		"threshold", 80.0,
		"unit", "percent",
	)

	logs.RecordLogDebug("Processing user request",
		"user_id", "user123",
		"request_id", "req456",
		"endpoint", "/api/users",
	)

	logs.RecordLogError("Failed to connect to database",
		errors.New("connection timeout"),
		"database", "postgres",
		"host", "localhost",
		"port", 5432,
		"retry_count", 3,
	)

	// You can call logs from any function without passing instances
	processData()
	handleRequest()

	time.Sleep(2 * time.Second)
}
```

## Customization

### Log Formats

The SDK supports 4 different output formats for local console logging:

**1. FormatSimple** - Only the message (default)
```go
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithLogFormat(logs.FormatSimple),
)

logs.RecordLogInfo("Service started successfully")
// Output: Service started successfully
```

**2. FormatStandard** - `[LEVEL] message key=value`
```go
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithLogFormat(logs.FormatStandard),
)

logs.RecordLogInfo("Service started", "port", 8080)
// Output: [INFO] Service started port=8080
```

**3. FormatPretty** - Multi-line with timestamp and indented attributes
```go
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithLogFormat(logs.FormatPretty),
)

logs.RecordLogInfo("Service started", "port", 8080, "version", "1.0.0")
// Output:
// 2025-01-07T10:30:45Z INFO Service started
//   port: 8080
//   version: 1.0.0
```

**4. FormatMinimal** - `LEVEL | message | key=value` (no timestamp)
```go
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithLogFormat(logs.FormatMinimal),
)

logs.RecordLogInfo("Service started", "port", 8080)
// Output: INFO  | Service started | port=8080
```

### Custom Message Colors

You can colorize individual messages using the `color` attribute:

```go
// Available colors
logs.ColorRed
logs.ColorGreen
logs.ColorYellow
logs.ColorBlue
logs.ColorMagenta
logs.ColorCyan
logs.ColorWhite

// Usage example
logs.RecordLogInfo("Important message", 
    "color", logs.ColorGreen,
    "status", "success",
)

logs.RecordLogError("Critical error", 
    err, 
    "color", logs.ColorRed,
    "component", "database",
)
```

### Toggle Attributes Display

Control whether key-value pairs are displayed:

```go
// Show attributes (default)
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithShowAttributes(true),
)

// Hide attributes (only show message)
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithShowAttributes(false),
)
```

### Toggle Output Channel Display

Control whether log level indicators ([INFO], [ERROR], etc.) are displayed:

```go
// Show output channel (default)
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithShowOutputChannel(true),
)
logs.RecordLogInfo("Service started")
// Output: [INFO] Service started

// Hide output channel
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithShowOutputChannel(false),
)
logs.RecordLogInfo("Service started")
// Output: Service started (no [INFO] prefix)
```

**Note:** This option affects FormatStandard, FormatPretty, and FormatMinimal. FormatSimple never shows the channel.

### Disable Debug Logs

Control whether debug logs are displayed locally (they are always sent to OTLP):

```go
// Show debug logs (default)
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithEnableDebug(true),
)
logs.RecordLogDebug("Debug info", "key", "value")
// Output: [DEBUG] Debug info key=value

// Hide debug logs locally (still sent to OTLP)
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithEnableDebug(false),
)
logs.RecordLogDebug("Debug info", "key", "value")
// Output: (nothing - debug suppressed locally)
// Note: Still sent to OpenTelemetry Collector
```

### Disable Local Logging

Turn off console output entirely:

```go
logs.New(ctx,
    logs.WithServiceInfo("MyService", "1.0.0"),
    logs.WithEndpoint("http://localhost:4318"),
    logs.WithLocalLogging(false), // No console output
)
```

## Configuration Options

### Resource-Level Attributes

The SDK allows you to configure resource-level attributes that are attached to all logs. These attributes are set once during SDK initialization and provide context about the service and environment.

#### Available Options

**WithSource(source string)** - Set the source/hostname identifier
- **Fallback**: Auto-detected using `os.Hostname()`
- **Description**: Identifies the pod name or hostname where the service is running

**WithSite(site string)** - Set the site/cluster identifier
- **Fallback**: Uses `ServiceName`
- **Description**: Identifies the physical/logical location or Kubernetes cluster name

**WithCloudProvider(cloudProvider string)** - Set the cloud provider
- **Fallback**: `"aws"`
- **Description**: Identifies the cloud provider (aws, azure, gcp, on-premise, etc.)

**WithApplication(application string)** - Set the application name
- **Fallback**: Uses `ServiceName`
- **Description**: Application or service identifier

**WithPriority(priority string)** - Set the log priority level
- **Fallback**: `"low"`
- **Description**: Priority level for filtering/routing (low, normal, high, critical)

**WithType(type string)** - Set the telemetry type
- **Fallback**: `"logs"`
- **Description**: Type of telemetry data being sent

**WithStandardRef(standardRef map[string]string)** - Set standard reference metadata
- **Fallback**: `{"spec": "OpenTelemetry"}`
- **Description**: Reference to applicable standards (sent as `standard_ref.<key>` attributes, e.g. `standard_ref.spec`)

**WithLabels(labels map[string]string)** - Set custom labels
- **Fallback**: Auto-filled with `node`, `pod`, `namespace` from K8s/env when not set
- **Description**: Custom labels sent as `labels.<key>` attributes (e.g. `labels.pod`, `labels.namespace`)

## License

This project is licensed under the Apache License, Version 2.0.
See [LICENSE](LICENSE).
