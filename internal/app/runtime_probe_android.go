//go:build android && cgo && debug && headlesspoc

package app

import (
	"context"

	"TDrive/backend/core"
	"TDrive/internal/headlesspoc"
)

func init() {
	openGUIRuntime = func(a *App, ctx context.Context, cfg core.Config) (*core.Runtime, error) {
		return headlesspoc.OpenGUI(ctx, cfg, a.ServiceShutdown)
	}
}
