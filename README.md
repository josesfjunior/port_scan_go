# portscan — TCP port scanner & JSON converter

A small CLI tool that converts host inputs (single host, comma list or JSON), checks TCP ports with controlled concurrency, and outputs a JSON report. Progress messages are written to stderr so stdout remains machine-readable.

Author: José Júnior

Table of contents
- What it does
- Requirements / tools used
- Project layout
- Build (compile) — produce _build/ binaries
- Run / Usage
- Flags / Options
- Examples
- Example JSON file
- How progress & output work
- Add binary to PATH (Windows / macOS / Linux)
- Troubleshooting
- Notes

What it does
- Accepts input as:
  - a single host (--host "target[:port][/type]"),
  - a comma-separated list (--hosts "h1:80/tcp,h2:22"),
  - a JSON file or inline JSON (--json @file.json or --json "$(cat file.json)").
- Scans TCP ports for each host (per-port DialContext with timeout).
- Limits concurrent TCP dials across all hosts with --concurrency (default 3).
- Prints concise progress to stderr and the final JSON result to stdout (or file with -o/--output).
- Preserves the order of hosts in the output.

Requirements / tools used
- Go toolchain (Go 1.16+ recommended).
- Cobra (github.com/spf13/cobra) for CLI handling.
- Standard library: net, context, encoding/json, etc.

Project layout
port_scan/
├── go.mod
├── main.go                  (CLI / Cobra)
├── models/
│   └── models.go            (data models: Host, Port, status types)
└── scanner/
    └── scanner.go           (scan logic + concise progress printed to stderr)

Build (compile) — create _build/ folder
Run these from the project root. They create platform-specific binaries under _build/.

Linux (amd64)
mkdir -p _build
GOOS=linux GOARCH=amd64 go build -o _build/portscan-linux-amd64

macOS (darwin) — Intel
mkdir -p _build
GOOS=darwin GOARCH=amd64 go build -o _build/portscan-darwin-amd64

macOS (darwin) — Apple Silicon (ARM64)
mkdir -p _build
GOOS=darwin GOARCH=arm64 go build -o _build/portscan-darwin-arm64

Windows (amd64) — PowerShell
mkdir _build
$env:GOOS="windows"; $env:GOARCH="amd64"
go build -o _build/portscan-windows-amd64.exe
remove-item env:GOOS; remove-item env:GOARCH

Single-platform quick build (current OS)
mkdir -p _build
go build -o _build/portscan

Run / Usage
Basic invocation examples:

Print JSON to stdout (pretty by default):
./portscan --host "example.com:80/tcp"

Use a comma-separated list:
./portscan --hosts "example.com:80/tcp,192.0.2.5:22/tcp"

Read JSON from file (PowerShell: quote @file to avoid splatting):
.\portscan.exe --json "@hosts.json"

Read JSON via stdin:
cat hosts.json | ./portscan

Write output to file:
./portscan --hosts "example.com:80/tcp" -o results.json

Flags / Options
--host string         single host in form target[:port][/type] (e.g. example.com:80/tcp)
--hosts string        comma-separated hosts (e.g. h1:80/tcp,h2:22)
--json string         inline JSON or @file.json (accepts Host, []Host or {list:[...]})
--pretty              print indented JSON (default true)
--concurrency int     how many TCP checks can run at the same time (default 3)
--timeout int         timeout per attempt in seconds (default 2)
-o, --output string   write output JSON to file (e.g. -o results.json)
-h, --help            help for portscan

Examples

1) Scan a single host, port 80
./portscan --host "example.com:80/tcp"

2) Scan multiple hosts with concurrency 10 and 3s timeout, output to file
PowerShell:
.\portscan.exe --json "@hosts.json" --concurrency 10 --timeout 3 -o results.json

Unix:
./portscan --json @hosts.json --concurrency 10 --timeout 3 -o results.json
# or via stdin
cat hosts.json | ./portscan --concurrency 10 --timeout 3 -o results.json

3) Scan 50 ports for a host (example)
Create hosts50.json (see sample below), then:
./portscan --json "@hosts50.json" --concurrency 10 --timeout 2 -o out.json

Example JSON file (basic)
Save this as hosts.json:

{
  "List": [
    {
      "target": "example.com",
      "ports": [
        { "type": "tcp", "number": 80 },
        { "type": "tcp", "number": 443 }
      ]
    },
    {
      "target": "192.0.2.10",
      "ports": [
        { "type": "tcp", "number": 22 }
      ]
    }
  ]
}

Notes:
- The CLI accepts a single Host object, an array of Host objects, or the wrapper { "List": [...] }.
- For PowerShell, avoid splatting by quoting the @file notation: --json "@hosts.json"
- You can also pass the JSON payload inline (careful with shell quoting) or via stdin.

How progress & output work
- Progress messages are printed to stderr in English (concise):
  - Starting summary: "Starting scan: X host(s), Y port(s) total, concurrency=Z"
  - Per-host start: "Scanning host <target> (N port(s))..."
  - Per-host done: "Done <target>: checked N port(s), M open. Progress: A/B hosts completed"
  - Final summary: "Scan complete: H host(s), P port(s) scanned, O open, elapsed=XXms"
- Final JSON report is printed to stdout by default, so it remains machine-readable and can be piped.
- If -o/--output is passed, JSON is written to that file and a short message "Wrote JSON to <file>" is printed to stderr.

Add binary to PATH

Windows (PowerShell) — add for current user permanently
1. Move binary to a folder, e.g. C:\tools\portscan and copy portscan.exe there.
2. Add to user PATH:
setx PATH "$($env:PATH);C:\tools\portscan"
Open a new PowerShell window to see the change.

Windows (temporary, current session)
$env:PATH += ";C:\tools\portscan"

macOS / Linux — add to PATH (bash/zsh)
1. Move binary to ~/.local/bin or /usr/local/bin:
mkdir -p ~/.local/bin
mv _build/portscan ~/.local/bin/portscan

2. Ensure ~/.local/bin is in PATH (add to shell rc):
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
# or for zsh:
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.bashrc

Troubleshooting
- Unknown shorthand flag '-o': you're running an old binary. Rebuild: go build -o portscan (ensure main.go includes the output flag).
- PowerShell splatting error when using --json @file: quote @file ("@hosts.json") or pipe file via Get-Content -Raw | .\portscan.exe.
- Firewall / timeouts: if many ports timeout, increase --timeout or reduce --concurrency. Remote hosts or network devices may rate-limit or block many concurrent attempts.
- IPv6: use [ipv6-literal]:port if scanning literal IPv6; parser is simple and may need adjustments for complex cases.

Notes & ideas for improvements
- Current scanner uses TCP Dial. UDP scanning or ICMP ping needs different treatment.
- Parser is basic — IPv6 bracket handling, hostname validation, or CIDR expansion could be added.
- Add a --verbose flag for per-port logs (currently logs are concise per-host).
- Add unit tests that mock TryConnect for CI.
- Add --force for file overwrite protection behavior.

License
(Not specified — add LICENSE file if desired.)

Appendix — Quick local test (PowerShell)
# create hosts50.json for IP 172.17.0.175 with ports 1000-1049
$ports = 1000..1049 | ForEach-Object { @{ type = "tcp"; number = $_ } }
$host = @{ target = "172.17.0.175"; ports = $ports }
$json = ConvertTo-Json @($host) -Depth 4
Set-Content -Path .\hosts50.json -Value $json

# run
.\portscan.exe --json "@hosts50.json" --concurrency 10 --timeout 2 -o results.json
