# tcpprobe-cli

`tcpprobe-cli` measures TCP connect latency for a list of `host:port`
targets. It is a small diagnostic utility: the reported duration covers name
resolution and the TCP handshake, but no application protocol follows.

## Quick start

```sh
go run . targets.txt --workers 16 --attempts 3 --timeout 2s
```

Targets are read line by line. A line may contain an address by itself, or a
name followed by an address. Blank lines and lines beginning with `#` are
ignored.

```text
# name address
api-1 10.0.0.11:443
api-2 10.0.0.12:443
db 10.0.0.20:5432
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--workers` | `8` | Number of concurrent probe workers. |
| `--timeout` | `2s` | Connect timeout for one attempt. |
| `--attempts` | `3` | Sequential attempts per target before failure. |
| `--format` | `text` | Output format: `text` or `json`. |
| `--verbose` | `false` | Print final errors after the text table. |

The process exits with `0` when every target connects, `1` when at least one
target fails, and `2` for usage, file, or parsing errors.

## Output

The text format is a compact table. Latency is the first successful connect.

```text
TARGET   ADDRESS        STATUS  LATENCY  ATTEMPTS
api-1    10.0.0.11:443  ok      18.42ms  1
db       10.0.0.20:5432  fail    -        3
```

The JSON format preserves the same result order:

```json
{
  "results": [
    {
      "Target": {"Name": "api-1", "Address": "10.0.0.11:443"},
      "Success": true,
      "Attempts": 1,
      "Latency": 18420000,
      "Error": ""
    }
  ]
}
```

## Measurement notes

- Each target is probed by one worker; result order matches the input file.
- DNS lookup time is included in the measured interval.
- No data is sent after the connection is established.
- Results describe a single run and are not a substitute for long-term monitoring.

## Development

```sh
go test ./...
go vet ./...
```

Source: https://github.com/oha-roha/tcpprobe-cli
