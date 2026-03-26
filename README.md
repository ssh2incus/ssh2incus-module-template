# ssh2incus module template

A minimal starting point for writing an external [ssh2incus](https://ssh2incus.com) module.

Clone this repository, rename the package, implement your logic, publish it — and anyone can add it to their ssh2incus build with a single line in `modules.txt`.

## Quick start

### 1. Clone and rename

```sh
git clone https://github.com/ssh2incus/ssh2incus-module-template my-module
cd my-module
```

Edit `go.mod` — change the module path to your own:
```
module github.com/you/my-module
```

Edit `module.go` — change the package name, `Name()` return value, flag names, and implement your logic in `Start` / `Stop`.

### 2. Set up local development

The module imports `ssh2incus/pkg/module` from the host binary. For IDE support and `go vet`, point the `replace` directive in `go.mod` to your local ssh2incus checkout:

```
replace ssh2incus v0.0.0-dev => /path/to/ssh2incus
```

### 3. Include in a build

In the ssh2incus repository, fetch your module and add it to the module list:

```sh
go get github.com/you/my-module@latest
```

Add a line to `modules.txt`:
```
github.com/you/my-module   my-module
```

Regenerate and build:
```sh
go run tools/generate-modules.go -modules modules.txt
go build ./...
```

Verify the flag is registered:
```sh
ssh2incus --help | grep my-module
```

## Module types

Implement the interface that matches what your module does. A single module can implement more than one.

| Interface | Use when |
|---|---|
| `module.Starter` | Long-lived service — bind a port, manage a connection pool. Has `Start` + `Stop`. |
| `module.Runner` | Background goroutine — polling loop, timer, worker queue. Block in `Run` until `ctx` is cancelled. |
| `module.CommandHandler` | SSH command — handle `/commandname` login strings without a persistent service. |

### Starter (this template)

```go
func (m *Module) Start(ctx context.Context) error { ... } // non-blocking
func (m *Module) Stop(ctx context.Context) error  { ... } // graceful shutdown
```

### Runner

```go
func (m *Module) Run(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return nil
        case <-time.After(30 * time.Second):
            // do periodic work
        }
    }
}
```

### CommandHandler

```go
func (m *Module) CommandName() string    { return "mycommand" }
func (m *Module) Aliases() []string      { return nil }
func (m *Module) Execute(s ssh.Session)  {
    lu := server.LoginUserFromContext(s.Context())
    // lu.User, lu.Instance, lu.Project, lu.Remote ...
    fmt.Fprintln(s, "hello from mycommand")
    s.Exit(0)
}
```

Users invoke it as:
```sh
ssh /mycommand@instance.project@host
```

## Configuration

Flags declared in `Options()` appear in `--help` and are readable via `config2`:

```go
config2.GetBool("my-module")
config2.GetString("my-module-listen")
config2.GetInt("my-module-workers")
config2.GetDuration("my-module-timeout")
```

They can also be set in the config file:
```yaml
my-module: true
my-module-listen: ":9090"
```

## Logging

Each module gets its own package-level logger via `log.go` (already included in this template):

```go
var log *log2.Entry

func init() {
    log = log2.WithContext(context.TODO())
}
```

Use it anywhere in the package:

```go
log.Info("my-module: started")
log.Infof("my-module: listening on %s", addr)
log.Warn("my-module: something looks off")
log.Errorf("my-module: request failed: %v", err)
log.Debug("my-module: verbose detail")
```

Output is routed through ssh2incus's global log pipeline and respects the configured log level.

## Further reading

- [ssh2incus module documentation](https://ssh2incus.com/docs/modules) — full interface reference, auth/authz provider patterns, secrets integration, lifecycle details
