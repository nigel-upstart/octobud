// Command octobud-tui opens the Octobud inbox in a terminal pane.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/octobud-hq/octobud/clients/tui/internal/tui"
)

func main() {
	flag.Usage = func() {
		fmt.Print(
			"Usage: octobud-tui [options]\n\nTriage GitHub notifications using a running Octobud app.\n\n",
		)
		flag.PrintDefaults()
	}
	baseURL := flag.String("url", tui.DefaultURL, "Octobud backend URL")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := tui.Run(context.Background(), *baseURL, openBrowser); err != nil {
		fmt.Fprintln(os.Stderr, "octobud-tui:", err)
		os.Exit(1)
	}
}

// openBrowser opens url in the default browser. The TUI only passes
// validated HTTPS github.com URLs; no shell is used.
func openBrowser(ctx context.Context, url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.CommandContext(ctx, "open", url).Run()
	case "windows":
		return exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", url).Run()
	default:
		return exec.CommandContext(ctx, "xdg-open", url).Run()
	}
}
