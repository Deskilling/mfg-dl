package core

// Beaware clanker code

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

var (
	logFile   *os.File
	logOutput = &switchWriter{w: os.Stderr}
)

type switchWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *switchWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

func SetLogOutput(w io.Writer) {
	if w == nil {
		w = os.Stderr
	}
	logOutput.mu.Lock()
	logOutput.w = w
	logOutput.mu.Unlock()
}

func InitLogger(level int) {
	if logFile == nil {
		dir := "."
		if exe, err := os.Executable(); err == nil {
			dir = filepath.Dir(exe)
		}
		f, err := os.Create(filepath.Join(dir, "latest.log"))
		if err == nil {
			logFile = f
		}
	}

	opts := &slog.HandlerOptions{
		Level:     slog.Level(level),
		AddSource: level == int(slog.LevelDebug),
	}

	var handler slog.Handler = &prettyHandler{w: logOutput, opts: opts}
	if logFile != nil {
		handler = slog.NewMultiHandler(handler, slog.NewTextHandler(logFile, opts))
	}
	slog.SetDefault(slog.New(handler))
}

func color(r, g, b int) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
}

var (
	colTime  = color(0x6c, 0x70, 0x86) // overlay0
	colText  = color(0xcd, 0xd6, 0xf4) // text
	colKey   = color(0xb4, 0xbe, 0xfe) // lavender
	colValue = color(0xba, 0xc2, 0xde) // subtext1
	colLevel = map[slog.Level]string{
		slog.LevelDebug: color(0x89, 0xb4, 0xfa), // blue
		slog.LevelInfo:  color(0xa6, 0xe3, 0xa1), // green
		slog.LevelWarn:  color(0xf9, 0xe2, 0xaf), // yellow
		slog.LevelError: color(0xf3, 0x8b, 0xa8), // red
	}
)

const (
	bold  = "\x1b[1m"
	reset = "\x1b[0m"
)

type prettyHandler struct {
	w      io.Writer
	opts   *slog.HandlerOptions
	attrs  string
	prefix string
}

func (h *prettyHandler) Enabled(_ context.Context, l slog.Level) bool {
	return l >= h.opts.Level.Level()
}

func (h *prettyHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder

	fmt.Fprintf(&b, "%s%s%s ", colTime, r.Time.Format("15:04:05"), reset)

	level := r.Level
	if level > slog.LevelError {
		level = slog.LevelError
	} else if level < slog.LevelDebug {
		level = slog.LevelDebug
	} else {
		level = level / 4 * 4
	}
	fmt.Fprintf(&b, "%s%s%-5s%s ", bold, colLevel[level], r.Level.String(), reset)

	fmt.Fprintf(&b, "%s%s%s%s", colText, r.Message, reset, h.attrs)
	r.Attrs(func(a slog.Attr) bool {
		writeAttr(&b, h.prefix, a)
		return true
	})

	if h.opts.AddSource && r.PC != 0 {
		f := r.Source()
		fmt.Fprintf(&b, " %s%s:%d%s", colTime, filepath.Base(f.File), f.Line, reset)
	}

	_, err := fmt.Fprintln(h.w, b.String())
	return err
}

func (h *prettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	var b strings.Builder
	for _, a := range attrs {
		writeAttr(&b, h.prefix, a)
	}
	n := *h
	n.attrs += b.String()
	return &n
}

func (h *prettyHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	n := *h
	n.prefix += name + "."
	return &n
}

func writeAttr(b *strings.Builder, prefix string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	if a.Value.Kind() == slog.KindGroup {
		if a.Key != "" {
			prefix += a.Key + "."
		}
		for _, g := range a.Value.Group() {
			writeAttr(b, prefix, g)
		}
		return
	}

	v := a.Value.String()
	if v == "" || strings.ContainsAny(v, " =\"\t\n") {
		v = strconv.Quote(v)
	}
	fmt.Fprintf(b, " %s%s%s=%s%s%s", colKey, prefix+a.Key, reset, colValue, v, reset)
}
