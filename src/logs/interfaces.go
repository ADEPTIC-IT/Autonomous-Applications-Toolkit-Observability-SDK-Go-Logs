// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package logs

type LogsManager interface {
	// Simple log recording methods
	RecordLogDebug(msg string, keyAndValues ...any) error
	RecordLogInfo(msg string, keyAndValues ...any) error
	RecordLogWarn(msg string, keyAndValues ...any) error
	RecordLogError(msg string, err error, keyAndValues ...any) error

	// Lifecycle
	Close() error
}
