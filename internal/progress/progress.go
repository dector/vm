// Package progress reports sequential CLI operations without changing stdout.
package progress

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode"
)

type key struct{}

type reporter struct {
	out              io.Writer
	animate, verbose bool
}

func WithReporter(ctx context.Context, out io.Writer, verbose bool) context.Context {
	r := reporter{out: out, verbose: verbose}
	// In verbose mode native commands write directly to the same terminal.
	if f, ok := out.(*os.File); ok && !verbose && os.Getenv("TERM") != "dumb" {
		stat, err := f.Stat()
		r.animate = err == nil && stat.Mode()&os.ModeCharDevice != 0
	}
	return context.WithValue(ctx, key{}, r)
}

func get(ctx context.Context) reporter {
	r, _ := ctx.Value(key{}).(reporter)
	return r
}

// NativeOutput returns nil when backend diagnostics should only appear on failure.
func NativeOutput(ctx context.Context) io.Writer {
	r := get(ctx)
	if r.verbose {
		return r.out
	}
	return nil
}

func clean(label string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '?'
		}
		return r
	}, label)
}

// Note introduces an operation that streams its own output.
func Note(ctx context.Context, label string) {
	if out := get(ctx).out; out != nil {
		fmt.Fprintln(out, "→", clean(label))
	}
}

// Run reports a single silent operation. Do not nest steps or stream output inside it.
func Run(ctx context.Context, label string, run func() error) error {
	r := get(ctx)
	if !r.animate {
		Note(ctx, label)
		return run()
	}
	label = clean(label)
	start := time.Now()
	stop := r.spin(label, start)
	err := run()
	stop()
	mark := "✓"
	if err != nil {
		mark = "✗"
	}
	fmt.Fprintf(r.out, "%s %s  %.1fs\n", mark, label, time.Since(start).Seconds())
	return err
}

// Value reports an operation that also returns a result.
func Value[T any](ctx context.Context, label string, run func() (T, error)) (T, error) {
	var value T
	err := Run(ctx, label, func() error {
		var err error
		value, err = run()
		return err
	})
	return value, err
}

// Slow shows a transient status only if a normally fast query takes over 500ms.
// Call the returned function before writing anything else to the terminal.
func Slow(ctx context.Context, label string) func() {
	r := get(ctx)
	if r.out == nil {
		return func() {}
	}
	start := time.Now()
	done := make(chan func(), 1)
	timer := time.AfterFunc(500*time.Millisecond, func() {
		if r.animate {
			done <- r.spin(clean(label), start)
			return
		}
		Note(ctx, label)
		done <- func() {}
	})
	return func() {
		if !timer.Stop() {
			stop := <-done
			stop()
		}
	}
}

func (r reporter) spin(label string, start time.Time) func() {
	// Keep long instance names from wrapping on every redraw. The final line is unabridged.
	if runes := []rune(label); len(runes) > 48 {
		label = string(runes[:47]) + "…"
	}
	frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
	draw := func(i int) {
		fmt.Fprintf(r.out, "\r\033[2K%c %s...  %.1fs", frames[i%len(frames)], label, time.Since(start).Seconds())
	}
	draw(0)
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for i := 1; ; i++ {
			select {
			case <-stop:
				return
			case <-ticker.C:
				draw(i)
			}
		}
	}()
	return func() {
		close(stop)
		<-done
		fmt.Fprint(r.out, "\r\033[2K")
	}
}
