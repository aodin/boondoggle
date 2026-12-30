INSTALL
====

Once [Go](https://go.dev) is installed, `cd` into the `/cmd/boondoggle` directory and run:

    go install

The `boondoggle` command should be installed to either your `GOBIN` or the `bin` directory of your `GOPATH`. Make sure this directory is in your `PATH` in order to use the command globally.

### Optional code formatters

Before highlighting fenced code blocks, Boondoggle formats Go with `go/format`.
For other languages it looks for these tools on your `PATH`:

* Python (`python`, `py`) uses Black (`black`).
* SQL (`sql`) uses `sqlformat` from sqlparse to reindent queries.
* JavaScript (`javascript`, `js`) and CSS (`css`) use Prettier (`prettier`).

If a tool is missing, reports an error or takes more than five seconds, the
original block is highlighted instead. The Markdown files are never rewritten.
