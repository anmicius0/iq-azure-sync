package api

import (
	"crypto/tls"
	"fmt"
	"strings"
	"time"

	"github.com/anmicius0/iq-azure-sync/internal/config"
	"go.uber.org/zap"
	"resty.dev/v3"
)

// zapLogger wraps zap.Logger to implement resty.Logger interface
type zapLogger struct {
	logger *zap.Logger
}

func (z *zapLogger) Errorf(format string, v ...interface{}) {
	z.logger.Error(fmt.Sprintf(format, v...))
}

func (z *zapLogger) Warnf(format string, v ...interface{}) {
	z.logger.Warn(fmt.Sprintf(format, v...))
}

func (z *zapLogger) Debugf(format string, v ...interface{}) {
	z.logger.Debug(fmt.Sprintf(format, v...))
}

// newRestClient is a helper to create a configured HTTP client.
func newRestClient(cfg *config.Config) *resty.Client {
	client := resty.New().
		SetRetryCount(2).
		SetRetryWaitTime(2 * time.Second).
		SetTimeout(20 * time.Second)

	// If debug mode is enabled, set up detailed logging
	if strings.EqualFold(cfg.LogLevel, "DEBUG") {
		httpLogger := &zapLogger{logger: zap.L().Named("http-client")}

		client.SetDebug(true).
			SetDebugBodyLimit(10000).
			SetLogger(httpLogger)
	}

	if !cfg.VerifySSL {
		client.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	}

	return client
}

// logAPIError consolidates error handling for HTTP responses and errors
// coming from the Resty client so callers can shrink repeated code paths.
func logAPIError(logger *zap.Logger, err error, resp *resty.Response, msg string, fields ...zap.Field) error {
	if err != nil {
		logger.Error(msg, append(fields, zap.Error(err))...)
		return err
	}
	if resp != nil && resp.IsError() {
		e := fmt.Errorf("%s: status=%s", msg, resp.Status())
		logger.Error(msg, append(fields,
			zap.Error(e),
			zap.String("status", resp.Status()),
			zap.String("response", resp.String()),
		)...)
		return e
	}
	return nil
}
