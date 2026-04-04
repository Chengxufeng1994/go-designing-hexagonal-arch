//go:build tools

package tools

import (
	_ "github.com/daixiang0/gci"
	_ "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"
	_ "github.com/segmentio/golines"
	_ "mvdan.cc/gofumpt"
)
