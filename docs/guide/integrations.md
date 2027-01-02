# Build on Neru

For tools that run on top of Neru, such as a status bar, a launcher or voice
control. A tool can do anything a hotkey can. It can also read what Neru sees and
follow what it does.

Tools people have already built are in
[Community projects](../project/community-projects.md). A coding agent can make
the choices below with the `neru-build-integration` skill, see
[Use an AI agent](ai-agents.md).

## Use cases

| You are building | Use | Script to start from |
| :--------------- | :-- | :------------------- |
| <a id="a-status-bar-that-shows-the-mode"></a>A status bar that shows the mode | `neru watch` | [Keep a status bar in sync](scripting.md#keep-a-status-bar-in-sync) |
| <a id="a-launcher-that-shows-nerus-state"></a>A launcher that shows Neru's state | `neru status --json` | [Show Neru's state in a launcher](scripting.md#show-nerus-state-in-a-launcher) |
| <a id="a-health-check"></a>A health check | `neru doctor --json` | [Check Neru's health](scripting.md#check-nerus-health) |
| <a id="voice-control-or-a-companion-ui"></a>Voice control or a companion UI | `neru query hints`, then `neru action feed` | [Select an element by its label](scripting.md#select-an-element-by-its-label) |
| <a id="a-tool-that-knows-where-the-controls-are"></a>A tool that finds the controls itself | `neru hints --targets` | [Click what another tool found](scripting.md#click-what-another-tool-found) |
| A Go program | The `client` package | [Go client](#go-client) |

## Pick an interface

Every interface Neru has, and where each is documented:

| What you want                              | What to use                                         | Where it is documented |
| :----------------------------------------- | :-------------------------------------------------- | :--------------------- |
| Learn what the installed build accepts     | `neru describe --json`, `neru schema ipc\|config`   | [`neru describe`](../reference/cli.md#neru-describe), [`neru schema`](../reference/cli.md#neru-schema) |
| Brief an AI agent on this build            | `neru agent-guide`                                  | [`neru agent-guide`](../reference/cli.md#neru-agent-guide) |
| React to events from your config           | `[hooks]`                                           | [Configuration reference](../reference/configuration.md#hooks) |
| Run commands from a script                 | The `neru` CLI                                      | [CLI reference](../reference/cli.md) |
| Read state as JSON                         | `--json` on `status`, `query`, `action snap`, `doctor`, `roles` and `services status` | [CLI reference](../reference/cli.md#neru-status) |
| Follow state live                          | `neru watch`, narrowed with `--event`               | [`neru watch`](../reference/cli.md#neru-watch) |
| Find elements and their hint labels        | `neru query hints`                                  | [`neru query`](../reference/cli.md#neru-query) |
| Move the cursor onto an element            | `neru action snap`, aimed with `--role`, `--text` or `--direction` | [`neru action snap`](../reference/cli.md#neru-action-snap) |
| Supply your own targets to hints mode      | `neru hints --targets`                              | [Supplying your own targets](../reference/cli.md#supplying-your-own-targets) |
| Talk to the socket directly                | JSON over the IPC endpoint                          | [IPC protocol](../reference/ipc.md) |
| Drive Neru from a Go program               | The `client` package                                | [Go client](#go-client) |
| Validate configs or IPC payloads           | `schemas/config.schema.json`, `schemas/ipc.schema.json` | [Editor support](../reference/configuration.md#editor-support), [Schemas](../reference/ipc.md#schemas) |

## Go client

A Go program can import `github.com/y3owk1n/neru/v2/client` to talk to the
daemon. It finds the endpoint the same way the `neru` CLI does. It returns
typed replies for the status, the queries and the watch stream. Other commands
go through `Send`, which takes the same words `neru` takes after the command
name.

```bash
go get github.com/y3owk1n/neru/v2/client
```

It needs Go 1.27, the version Neru's `go.mod` declares, and a daemon from
the release that added the package or later. An older daemon refuses its
requests.

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/y3owk1n/neru/v2/client"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	neru := client.New()

	status, err := neru.Status(ctx)
	if errors.Is(err, client.ErrNoDaemon) {
		log.Fatal("neru is not running, start it with neru launch")
	}
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("mode:", status.Mode)

	// Commands without a method of their own go through Send.
	_, err = neru.Send(ctx, "hints", "--action", "left_click")

	var refusal *client.Error
	if errors.As(err, &refusal) {
		log.Fatalf("neru refused: %s", refusal.Code) // such as ERR_MODE_DISABLED
	}
	if err != nil {
		log.Fatal(err)
	}
}
```

- `ErrNoDaemon` means nothing listens on the endpoint.
- `*client.Error` is a request the daemon refused. Its `Code` is one of the
  [response codes](../reference/ipc.md#response-codes).

`Watch` calls your function with each line of the stream: the snapshot it
opens with, then one line per event. Name events to receive only those. It
returns nil when the daemon exits, and the context's error once the context
is done.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/y3owk1n/neru/v2/client"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Print the mode now, then each time it changes.
	err := client.New().Watch(ctx, func(line client.WatchLine) error {
		switch {
		case line.Event == "snapshot":
			fmt.Println(line.Status.Mode)
		case line.Event == "mode_enter":
			fmt.Println(line.Mode)
		case line.Event == "mode_exit" && line.Reason != "switched":
			fmt.Println("idle")
		}

		return nil
	}, "mode_enter", "mode_exit")
	if err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
```

The package follows the protocol's
[compatibility rule](../reference/ipc.md#compatibility). It changes in breaking
ways only at a major Neru release. Ignore fields and events you do not know. The
full API is on
[pkg.go.dev](https://pkg.go.dev/github.com/y3owk1n/neru/v2/client).
