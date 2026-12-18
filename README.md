# Observability SDK - Go

An OpenTelemetry SDK wrapper designed for IPCEI project.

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

### Option A: Automated Setup [Gitlab PAT]

#### 1. Generate Token
Go to `https://gitlab.ipcei-cis.replyaws.prv/-/profile/personal_access_tokens`
Create token with scopes: `read_api` and `read_repository`
Copy the generated token (format: `glpat-xxxxxxxxxxxxxxxxxxxx`)

#### 2. Run the automated script
Use the automated configuration script available in the example repository: 
**[go-sdk-logs-example](https://gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs)**

Download and run the [`auth.sh`](https://gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs/blob/main/auth.sh) 

The script will guide you through:
- Git credential configuration
- GOPRIVATE environment setup
- SSL certificate configuration (if needed)
- Authentication verification

#### 3. Test
in your main.go file
```bash
import "gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs/logs"
```

then tidy up and run your code
```bash
go get gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs@latest
go run main.go
```
---

### Option B: Manual Setup [Gitlab PAT]

#### 1. Generate Token
- Go to `https://gitlab.ipcei-cis.replyaws.prv/-/profile/personal_access_tokens`
- Create token with scopes: `read_api` and `read_repository`
- Copy the generated token (format: `glpat-xxxxxxxxxxxxxxxxxxxx`)

#### 2. Configure Git credentials
USERNAME: n.surname (reply gitlab username) 
PAT: gitlab personal access token
```bash
git config --global credential.helper store
echo "https://USERNAME:PAT@gitlab.ipcei-cis.replyaws.prv" >> ~/.git-credentials
chmod 600 ~/.git-credentials
```

#### 3. Setup Go environment
```bash
go env -w GOPRIVATE=gitlab.ipcei-cis.replyaws.prv
go env -w GONOSUMDB=gitlab.ipcei-cis.replyaws.prv
go env -w GONOPROXY=gitlab.ipcei-cis.replyaws.prv
go env -w GOINSECURE=gitlab.ipcei-cis.replyaws.prv
```

#### 4. Test
in your main.go file
```bash
import "gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs/logs"
```

then tidy up and run your code
```bash
go get gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs@latest
go run main.go
```

#### Troubleshooting
If you get SSL certificate errors (`SEC_E_UNTRUSTED_ROOT` or `x509: certificate signed by unknown authority`):
```bash
git config --global http."https://gitlab.ipcei-cis.replyaws.prv/".sslVerify false
```
If you previously configured SSH and want to switch to HTTPS, remove the SSH redirect:
```bash
git config --global --unset url."git@gitlab.ipcei-cis.replyaws.prv:".insteadOf
```

---

### Option C: Manual Setup [SSH]

#### 1. SSH/GitLab Configuration
Ensure your SSH key is added to GitLab, then configure SSH:
```bash
mkdir -p ~/.ssh
chmod 700 ~/.ssh
touch ~/.ssh/config
chmod 600 ~/.ssh/config
```

Generate rsa SSH Key (if you don't have one)

```bash
# Generate RSA key without passphrase (recommended for automation)
ssh-keygen -t rsa -b 4096 -C "gitlab-key" -f ~/.ssh/id_rsa_gitlab -N ""

# Display the public key to copy and paste to GitLab
cat ~/.ssh/id_rsa_gitlab.pub
```

Then upload the public key to GitLab:
- Go to `https://gitlab.ipcei-cis.replyaws.prv/-/profile/keys`
- Paste the entire public key 


Test the connection:
```bash
ssh -T git@gitlab.ipcei-cis.replyaws.prv
# Should show: "Welcome to GitLab, @your-username!"
```


Add to ~/.ssh/config:
```bash
Host gitlab.ipcei-cis.replyaws.prv
  User your-username
  IdentityFile ~/.ssh/id_rsa_gitlab
```


#### 2. Setup Go environment
```bash
go env -w GOPRIVATE=gitlab.ipcei-cis.replyaws.prv
go env -w GONOSUMDB=gitlab.ipcei-cis.replyaws.prv
go env -w GONOPROXY=gitlab.ipcei-cis.replyaws.prv
go env -w GOINSECURE=gitlab.ipcei-cis.replyaws.prv
```

#### 3. Test
in your main.go file
```bash
import "gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs/logs"
```

then tidy up and run your code
```bash
go get gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs@latest
go run main.go
```

#### Troubleshooting
If you gave any kind of error during import, and you're using SSH, remember to set SSH as preferred protocol:
```bash
git config --global url."git@gitlab.ipcei-cis.replyaws.prv:".insteadOf "https://gitlab.ipcei-cis.replyaws.prv/"
```


## Quick Start

### Usage

```go
package main

import (
	"context"
	"errors"
	"gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs/logs"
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
