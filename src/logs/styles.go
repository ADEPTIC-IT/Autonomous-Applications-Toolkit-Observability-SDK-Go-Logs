// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package logs

import (
	"fmt"
	"strings"
)

// Standard format: [LEVEL] message key=value
func (s *logsSDK) logStandard(level, msg string, kvMap map[string]interface{}) {
	levelUpper := strings.ToUpper(level)

	// Format key-value pairs using helper (only if showAttributes is true)
	kvStr := ""
	if s.showAttributes {
		kvPairs := s.formatKeyValuePairs(kvMap)
		if len(kvPairs) > 0 {
			kvStr = " " + strings.Join(kvPairs, " ")
		}
	}

	// Add colors with enhanced formatting
	levelColor := LevelColors[strings.ToLower(level)]

	// Check if message already has custom color applied
	hasCustomColor := false
	if _, exists := kvMap["color"]; exists {
		hasCustomColor = true
	}

	// Get correct output destination
	writer := s.getOutputWriter(level)

	// Build level prefix if showOutputChannel is true
	levelPrefix := ""
	if s.showOutputChannel {
		levelPrefix = fmt.Sprintf("%s[%s]%s ", levelColor, levelUpper, ColorReset)
	}

	if hasCustomColor {
		// Message already has custom color, don't apply elementColors["message"]
		fmt.Fprintf(writer, "%s%s%s\n",
			levelPrefix,
			msg,
			kvStr)
	} else {
		// Apply default message color
		fmt.Fprintf(writer, "%s%s%s\n",
			levelPrefix,
			ElementColors["message"]+msg+ColorReset,
			kvStr)
	}
}

// Simple format: message (solo il messaggio, senza livello, attributi o colori)
func (s *logsSDK) logSimple(level, msg string, kvMap map[string]interface{}) {
	// Stampa solo il messaggio, ignorando livello e attributi
	writer := s.getOutputWriter(level)
	fmt.Fprintf(writer, "%s\n", msg)
}

// Pretty format: Formato colorato e allineato con separatori
func (s *logsSDK) logPretty(level, msg string, kvMap map[string]interface{}) {
	levelUpper := strings.ToUpper(level)
	timestamp := s.formatTimestamp()

	// Colori per il formato pretty
	levelColor := LevelColors[strings.ToLower(level)]
	timestampColor := ElementColors["timestamp"]
	messageColor := ElementColors["message"]
	keyColor := ElementColors["key"]
	valueColor := ElementColors["value"]

	// Check if message already has custom color applied
	hasCustomColor := false
	if _, exists := kvMap["color"]; exists {
		hasCustomColor = true
	}

	// Get correct output destination
	writer := s.getOutputWriter(level)

	// Build level part if showOutputChannel is true
	levelPart := ""
	if s.showOutputChannel {
		levelPart = fmt.Sprintf(" %s%s%s", levelColor, levelUpper, ColorReset)
	}

	// Header con timestamp e livello
	if hasCustomColor {
		// Message already has custom color, don't apply messageColor
		fmt.Fprintf(writer, "%s%s%s%s %s\n",
			timestampColor, timestamp, ColorReset,
			levelPart,
			msg)
	} else {
		// Apply default message color
		fmt.Fprintf(writer, "%s%s%s%s %s%s%s\n",
			timestampColor, timestamp, ColorReset,
			levelPart,
			messageColor, msg, ColorReset)
	}

	// Key-value pairs indentati (only if showAttributes is true)
	if s.showAttributes && len(kvMap) > 0 {
		for k, v := range kvMap {
			// Skip color attribute as it's used only for message formatting
			if k == "color" {
				continue
			}
			fmt.Fprintf(writer, "  %s%s%s: %s%s%s\n",
				keyColor, k, ColorReset,
				valueColor, s.formatValue(v), ColorReset)
		}
	}
}

// Minimal format: Formato minimale senza timestamp
func (s *logsSDK) logMinimal(level, msg string, kvMap map[string]interface{}) {
	levelUpper := strings.ToUpper(level)

	// Check if message already has custom color applied
	hasCustomColor := false
	if _, exists := kvMap["color"]; exists {
		hasCustomColor = true
	}

	// Format message
	var messageFormatted string
	if hasCustomColor {
		// Message already has custom color, don't apply elementColors["message"]
		messageFormatted = msg
	} else {
		// Apply default message color
		messageFormatted = ElementColors["message"] + msg + ColorReset
	}

	// Build the formatted string with aligned pipes
	var result strings.Builder

	// Add level if showOutputChannel is true
	if s.showOutputChannel {
		levelColor := LevelColors[strings.ToLower(level)]
		levelFormatted := fmt.Sprintf("%-5s", levelUpper) // Left-align, 5 chars wide
		levelColored := levelColor + levelFormatted + ColorReset
		result.WriteString(levelColored)
		result.WriteString(" | ")
	}

	result.WriteString(messageFormatted)

	// Add key-value pairs (only if showAttributes is true)
	if s.showAttributes {
		kvPairs := s.formatKeyValuePairs(kvMap)
		if len(kvPairs) > 0 {
			result.WriteString(" | ")
			result.WriteString(strings.Join(kvPairs, " | "))
		}
	}

	// Get correct output destination
	writer := s.getOutputWriter(level)
	fmt.Fprintf(writer, "%s\n", result.String())
}
