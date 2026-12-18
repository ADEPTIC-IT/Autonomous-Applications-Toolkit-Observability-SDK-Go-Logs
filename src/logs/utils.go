// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package logs

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/log"
)

// Helper functions for auto-detection
func getSource() string {
	hostname, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return hostname
}

func getSite() string {
	// Try to get cluster name from environment variable
	if clusterName := os.Getenv("CLUSTER_NAME"); clusterName != "" {
		return clusterName
	}
	// Try to get site from environment variable
	if site := os.Getenv("SITE"); site != "" {
		return site
	}
	// Default to empty string if not detected
	return ""
}

func getCloudProvider() string {
	// Try to get cloud provider from environment variable
	if cloudProvider := os.Getenv("CLOUD_PROVIDER"); cloudProvider != "" {
		return cloudProvider
	}
	// Default to empty string if not detected
	return ""
}

// getNamespace tries to get namespace in order of priority:
// 1. Read from Kubernetes service account file
// 2. Read from environment variable (POD_NAMESPACE or NAMESPACE)
// 3. Return "unknown" if all fail
func getNamespace() string {
	// Try to read from Kubernetes service account file
	nsBytes, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/namespace")
	if err == nil {
		namespace := strings.TrimSpace(string(nsBytes))
		if namespace != "" {
			return namespace
		}
	}

	// Try environment variables
	if namespace := os.Getenv("POD_NAMESPACE"); namespace != "" {
		return namespace
	}
	if namespace := os.Getenv("NAMESPACE"); namespace != "" {
		return namespace
	}

	// Default to unknown
	return "unknown"
}

// getPodName tries to get pod name in order of priority:
// 1. Get from hostname
// 2. Read from environment variable (POD_NAME or HOSTNAME)
// 3. Return "unknown" if all fail
func getPodName() string {
	// Try to get pod name from hostname
	podName, err := os.Hostname()
	if err == nil && podName != "" {
		return podName
	}

	// Default to unknown
	return "unknown"
}

// getNodeName tries to get node name in order of priority:
// 1. Read from environment variable (NODE_NAME, KUBERNETES_NODE_NAME, or spec.nodeName via Downward API)
// 2. Return "unknown" if not found
func getNodeName() string {
	// Try common environment variables that Kubernetes might expose via Downward API
	// These can be set in deployment using: env.valueFrom.fieldRef.fieldPath: spec.nodeName
	if nodeName := os.Getenv("NODE_NAME"); nodeName != "" {
		return strings.TrimSpace(nodeName)
	}
	if nodeName := os.Getenv("KUBERNETES_NODE_NAME"); nodeName != "" {
		return strings.TrimSpace(nodeName)
	}
	if nodeName := os.Getenv("MY_NODE_NAME"); nodeName != "" {
		return strings.TrimSpace(nodeName)
	}

	// Default to unknown
	return "unknown"
}

func getUUID() string {
	return uuid.NewString()
}

// replacePlaceholders replaces %key placeholders in the message with corresponding values
func replacePlaceholders(msg string, keyAndValues ...any) string {
	// Convert key-value pairs to map
	kvMap := make(map[string]any)
	for i := 0; i < len(keyAndValues); i += 2 {
		if i+1 < len(keyAndValues) {
			if key, ok := keyAndValues[i].(string); ok {
				kvMap[key] = keyAndValues[i+1]
			}
		}
	}

	// Replace placeholders in message
	result := msg
	for key, value := range kvMap {
		placeholder := "%" + key
		if strings.Contains(result, placeholder) {
			result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", value))
		}
	}
	return result
}

// Helper functions for formatting
func (s *logsSDK) formatTimestamp() string {
	return time.Now().Format("2006/01/02 15:04:05")
}

// Helper function to determine output destination based on log level
func (s *logsSDK) getOutputWriter(level string) *os.File {
	switch strings.ToLower(level) {
	case "error", "fatal":
		return os.Stderr
	case "warn":
		return os.Stderr
	default: // info, debug, trace
		return os.Stdout
	}
}

func (s *logsSDK) formatKeyValue(key, value interface{}) string {
	keyStr := fmt.Sprintf("%v", key)
	valueStr := s.formatValue(value)
	return fmt.Sprintf("%s=%s", keyStr, valueStr)
}

func (s *logsSDK) formatValue(value interface{}) string {
	switch v := value.(type) {
	case string:
		// Escape quotes and wrap in quotes if contains spaces
		if strings.Contains(v, " ") || strings.Contains(v, "\"") {
			return fmt.Sprintf("\"%s\"", strings.ReplaceAll(v, "\"", "\\\""))
		}
		return v
	case error:
		return fmt.Sprintf("\"%s\"", v.Error())
	default:
		return fmt.Sprintf("%v", v)
	}
}

func (s *logsSDK) formatKeyValuePairs(kvMap map[string]interface{}) []string {
	var pairs []string
	for k, v := range kvMap {
		// Skip color attribute as it's used for message formatting
		if k == "color" {
			continue
		}
		pairs = append(pairs, s.formatKeyValue(k, v))
	}
	return pairs
}

// Helper function to apply custom color to message
func (s *logsSDK) applyMessageColor(msg string, kvMap map[string]interface{}) string {
	if colorVal, exists := kvMap["color"]; exists {
		if colorStr, ok := colorVal.(string); ok {
			// Apply the color to the entire message
			return colorStr + msg + ColorReset
		}
	}
	return msg
}

// Local logging helper function
func (s *logsSDK) logLocally(level, msg string, keyAndValues ...any) {
	if !s.enableLocalLogging {
		return
	}

	// Convert key-value pairs to map
	kvMap := make(map[string]interface{})
	for i := 0; i < len(keyAndValues); i += 2 {
		if i+1 < len(keyAndValues) {
			kvMap[fmt.Sprintf("%v", keyAndValues[i])] = keyAndValues[i+1]
		}
	}

	// Apply custom color to message if specified
	coloredMsg := s.applyMessageColor(msg, kvMap)

	// Format according to selected format
	switch s.logFormat {
	case FormatSimple:
		s.logSimple(level, coloredMsg, kvMap)
	case FormatPretty:
		s.logPretty(level, coloredMsg, kvMap)
	case FormatMinimal:
		s.logMinimal(level, coloredMsg, kvMap)
	default: // FormatStandard
		s.logStandard(level, coloredMsg, kvMap)
	}
}

// convertKeyValues converts key-value pairs to OpenTelemetry attributes
func (s *logsSDK) convertKeyValues(keyAndValues ...any) []log.KeyValue {
	var attrs []log.KeyValue

	for i := 0; i < len(keyAndValues); i += 2 {
		if i+1 >= len(keyAndValues) {
			break
		}

		key, ok := keyAndValues[i].(string)
		if !ok {
			continue
		}

		value := keyAndValues[i+1]
		switch val := value.(type) {
		case string:
			attrs = append(attrs, log.String(key, val))
		case int:
			attrs = append(attrs, log.Int(key, val))
		case int64:
			attrs = append(attrs, log.Int64(key, val))
		case float64:
			attrs = append(attrs, log.Float64(key, val))
		case bool:
			attrs = append(attrs, log.Bool(key, val))
		case error:
			attrs = append(attrs, log.String(key, val.Error()))
		}
	}
	return attrs
}
