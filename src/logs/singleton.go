// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package logs

import (
	"context"
	"fmt"
	"sync"
)

// Singleton instance and lock
var (
	singletonLock     sync.Mutex
	singletonInstance *logsSDK
	singletonContext  context.Context
)

// getInstance returns the singleton instance of logsSDK
// If the instance doesn't exist, it will be created with the provided config
func getInstance(ctx context.Context, config Config) error {
	if singletonInstance == nil {
		singletonLock.Lock()
		defer singletonLock.Unlock()
		// Double-check after acquiring lock
		if singletonInstance == nil {
			// Create the SDK using the existing NewLogSdk function
			instance, err := createLogsSDK(ctx, config)
			if err != nil {
				return err
			}
			singletonInstance = instance
			singletonContext = ctx
		}
	}
	return nil
}

// getSingleton returns the singleton instance if it exists, otherwise returns an error
func getSingleton() (*logsSDK, error) {
	singletonLock.Lock()
	defer singletonLock.Unlock()
	if singletonInstance == nil {
		return nil, fmt.Errorf("logs SDK not initialized: call logs.New() first")
	}
	return singletonInstance, nil
}

// RecordLogInfo is a package-level convenience function that records an info log
// using the singleton instance. You must call logs.New() first to initialize the SDK.
func RecordLogInfo(msg string, keyAndValues ...any) error {
	sdk, err := getSingleton()
	if err != nil {
		return err
	}
	return sdk.RecordLogInfo(msg, keyAndValues...)
}

// RecordLogWarn is a package-level convenience function that records a warning log
// using the singleton instance. You must call logs.New() first to initialize the SDK.
func RecordLogWarn(msg string, keyAndValues ...any) error {
	sdk, err := getSingleton()
	if err != nil {
		return err
	}
	return sdk.RecordLogWarn(msg, keyAndValues...)
}

// RecordLogDebug is a package-level convenience function that records a debug log
// using the singleton instance. You must call logs.New() first to initialize the SDK.
func RecordLogDebug(msg string, keyAndValues ...any) error {
	sdk, err := getSingleton()
	if err != nil {
		return err
	}
	return sdk.RecordLogDebug(msg, keyAndValues...)
}

// RecordLogError is a package-level convenience function that records an error log
// using the singleton instance. You must call logs.New() first to initialize the SDK.
func RecordLogError(msg string, err error, keyAndValues ...any) error {
	sdk, errSingleton := getSingleton()
	if errSingleton != nil {
		return errSingleton
	}
	return sdk.RecordLogError(msg, err, keyAndValues...)
}

// Close is a package-level convenience function that gracefully shuts down the logs SDK
// using the singleton instance.
func Close() error {
	sdk, err := getSingleton()
	if err != nil {
		return err
	}
	return sdk.Close()
}

