// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package logs

import "maps"

// WithLocalLogging enables or disables local logging (default: true)
func WithLocalLogging(enable bool) Option {
	return func(c *Config) error {
		c.EnableLocalLogging = &enable
		return nil
	}
}

// WithLogFormat sets the display format for local logs (default: FormatSimple)
func WithLogFormat(format LogFormat) Option {
	return func(c *Config) error {
		c.LogFormat = format
		return nil
	}
}

// WithShowAttributes enables or disables showing attributes in local logs (default: true)
func WithShowAttributes(show bool) Option {
	return func(c *Config) error {
		c.ShowAttributes = &show
		return nil
	}
}

// WithShowOutputChannel enables or disables showing the log level channel [INFO]/[ERROR] etc in local logs (default: true)
func WithShowOutputChannel(show bool) Option {
	return func(c *Config) error {
		c.ShowOutputChannel = &show
		return nil
	}
}

// WithEnableDebug enables or disables debug log output to console (default: true)
// When false, debug logs are still sent to OTLP but not displayed locally
func WithEnableDebug(enable bool) Option {
	return func(c *Config) error {
		c.EnableDebug = &enable
		return nil
	}
}

// _______________________________________________________________________________________
// WithServiceInfo sets the service name and version
func WithServiceInfo(name, version string) Option {
	return func(c *Config) error {
		c.ServiceName = name
		c.ServiceVersion = version
		return nil
	}
}

// WithServiceName sets the service name
func WithServiceName(name string) Option {
	return func(c *Config) error {
		c.ServiceName = name
		return nil
	}
}

// WithServiceVersion sets the service version
func WithServiceVersion(version string) Option {
	return func(c *Config) error {
		c.ServiceVersion = version
		return nil
	}
}

// WithEndpoint sets the OTLP endpoint for logs
func WithEndpoint(endpoint string) Option {
	return func(c *Config) error {
		c.OTLPEndpoint = endpoint
		return nil
	}
}

// WithSource sets the source attribute for all logs
func WithSource(source string) Option {
	return func(c *Config) error {
		c.Source = source
		return nil
	}
}

// WithSite sets the site attribute for all logs
func WithSite(site string) Option {
	return func(c *Config) error {
		c.Site = site
		return nil
	}
}

// WithCloudProvider sets the cloud provider attribute for all logs
func WithCloudProvider(cloudProvider string) Option {
	return func(c *Config) error {
		c.CloudProvider = cloudProvider
		return nil
	}
}

// WithApplication sets the application attribute for all logs
func WithApplication(application string) Option {
	return func(c *Config) error {
		c.Application = application
		return nil
	}
}

// WithPriority sets the priority attribute for all logs
func WithPriority(priority string) Option {
	return func(c *Config) error {
		c.Priority = priority
		return nil
	}
}

// WithType sets the type attribute for all logs
func WithType(typeStr string) Option {
	return func(c *Config) error {
		c.Type = typeStr
		return nil
	}
}

// WithStandardRef sets the standard reference attribute for all logs
func WithStandardRef(standardRef map[string]string) Option {
	return func(c *Config) error {
		if c.StandardRef == nil {
			c.StandardRef = make(map[string]string)
		}
		maps.Copy(c.StandardRef, standardRef)
		return nil
	}
}

// WithLabels sets custom labels for all logs
func WithLabels(labels map[string]string) Option {
	return func(c *Config) error {
		if c.Labels == nil {
			c.Labels = make(map[string]string)
		}
		maps.Copy(c.Labels, labels)
		return nil
	}
}

// _______________________________________________________________________________________
// Aliases without "With" prefix for commonly used display options

// LocalLogging is an alias for WithLocalLogging
var LocalLogging = WithLocalLogging

// Format is an alias for WithLogFormat
var Format = WithLogFormat

// ShowAttributes is an alias for WithShowAttributes
var ShowAttributes = WithShowAttributes

// ShowOutputChannel is an alias for WithShowOutputChannel
var ShowOutputChannel = WithShowOutputChannel

// EnableDebug is an alias for WithEnableDebug
var EnableDebug = WithEnableDebug
