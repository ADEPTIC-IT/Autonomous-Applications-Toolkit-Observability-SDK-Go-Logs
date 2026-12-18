// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package logs

import (
	"context"

	"go.opentelemetry.io/otel/log"
	sdk "go.opentelemetry.io/otel/sdk/log"
)

// LogFormat represents the display format for local logs
type LogFormat string

const (
	FormatStandard LogFormat = "standard" // [LEVEL] message key=value
	FormatSimple   LogFormat = "simple"   // message (solo il messaggio)
	FormatPretty   LogFormat = "pretty"   // Formato colorato e allineato
	FormatMinimal  LogFormat = "minimal"  // Formato minimale senza timestamp
)

// ANSI color codes - exported for external use
const (
	ColorReset   = "\033[0m"
	ColorRed     = "\033[31m"
	ColorGreen   = "\033[32m"
	ColorYellow  = "\033[33m"
	ColorBlue    = "\033[34m"
	ColorMagenta = "\033[35m"
	ColorCyan    = "\033[36m"
	ColorWhite   = "\033[37m"
	ColorBold    = "\033[1m"
	ColorDim     = "\033[2m"
)

// Color mapping for log levels with enhanced colors
var LevelColors = map[string]string{
	"info":  ColorGreen,  // INFO: Verde
	"warn":  ColorYellow, // WARN: Giallo
	"debug": ColorCyan,   // DEBUG: Ciano (più leggibile del blu)
	"error": ColorRed,    // ERROR: Rosso
}

// Color mapping for different elements
var ElementColors = map[string]string{
	"timestamp": ColorDim,
	"level":     ColorBold,
	"message":   ColorWhite,
	"key":       ColorCyan,
	"value":     ColorWhite,
}

// Option represents a configuration option for the logs SDK
type Option func(*Config) error

// Config represents the logs configuration
type Config struct {
	ServiceName        string
	ServiceVersion     string
	OTLPEndpoint       string
	EnableLocalLogging *bool // Pointer to distinguish "not set" from false (default: true)
	LogFormat          LogFormat
	ShowAttributes     *bool // Pointer to distinguish "not set" from false (default: true)
	ShowOutputChannel  *bool // Pointer to distinguish "not set" from false (default: true)
	EnableDebug        *bool // Pointer to distinguish "not set" from false (default: true)

	// Resource-level attributes
	Source        string
	Site          string
	CloudProvider string
	Application   string
	Priority      string
	Type          string
	StandardRef   map[string]string
	Labels        map[string]string
}

// logsSDK represents the internal implementation of the logs SDK
type logsSDK struct {
	ctx      context.Context
	logger   log.Logger
	provider *sdk.LoggerProvider

	// Local logging configuration
	enableLocalLogging bool
	logFormat          LogFormat
	showAttributes     bool
	showOutputChannel  bool
	enableDebug        bool
}
