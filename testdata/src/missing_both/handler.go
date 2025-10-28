package missing_both

import (
	"context"
	"log/slog"
)

/*
どうやらtestdata配下のフォルダ全てにgo.modが必要なようだ
*/

var _ slog.Handler = (*TraceHandler)(nil)

// type TraceHandler struct {
type TraceHandler struct { // want "TraceHandler implements slog.Handler but does not implement WithAttrs method" "TraceHandler implements slog.Handler but does not implement WithGroup method"
	slog.Handler
}

func (h *TraceHandler) Handle(ctx context.Context, r slog.Record) error {
	traceID, ok := ctx.Value("traceID").(string)
	if ok && traceID != "" {
		r.AddAttrs(slog.String("traceID", traceID))
	}
	return h.Handler.Handle(ctx, r)
}

// [ポイント]
// 本来は以下のように、
// 自作のTraceHandlerにもWithAttrメソッドとWithGroupメソッドを明示的に用意する必要がある

// func (h *TraceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
// 	return &TraceHandler{Handler: h.Handler.WithAttrs(attrs)}
// }

// func (h *TraceHandler) WithGroup(name string) slog.Handler {
// 	return &TraceHandler{Handler: h.Handler.WithGroup(name)}
// }
