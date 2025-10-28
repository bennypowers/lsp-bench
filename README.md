# lsp-bench

A generic benchmarking harness for Language Server Protocol (LSP) servers.

## Features

- **Generic LSP benchmarking** - Works with any LSP server implementation
- **Project-based testing** - Test against real project files, not just hardcoded strings
- **Comprehensive metrics** - Measures initialization, hover, completion, diagnostics, and go-to-definition
- **Statistical analysis** - Reports avg, min, max, P50, P95, and P99 latencies
- **Memory profiling** - Tracks server memory usage (Linux-specific)
- **JSON output** - Structured results for easy analysis and comparison

## Installation

```bash
go build -o lsp-bench .
```

## Usage

### Basic Usage (Default Test)

Run benchmarks using the built-in default test document:

```bash
./lsp-bench --server "your-lsp-server" --iterations 1000
```

### Project-Based Testing (Recommended)

Create a configuration file that points to real project files:

```bash
./lsp-bench \
  --server "your-lsp-server" \
  --config benchmark-config.json \
  --iterations 1000 \
  --output results.json
```

## Configuration File Format

The configuration file specifies which project directory and files to test:

```json
{
  "projectDir": "/path/to/your/project",
  "testFiles": [
    {
      "path": "src/styles/tokens.css",
      "positions": {
        "hover": {"line": 10, "character": 5},
        "completion": {"line": 15, "character": 20},
        "definition": {"line": 15, "character": 20}
      }
    },
    {
      "path": "src/components/Button.tsx",
      "positions": {
        "hover": {"line": 5, "character": 10},
        "completion": {"line": 12, "character": 8}
      }
    }
  ]
}
```

### Configuration Fields

- **`projectDir`** (required): Path to your project directory
  - Can be absolute or relative
  - Supports `~/` for home directory expansion

- **`testFiles`** (required): Array of files to test
  - **`path`**: File path relative to `projectDir`
  - **`positions`**: LSP operation test positions
    - `hover`: Position to test hover information
    - `completion`: Position to test auto-completion
    - `definition`: Position to test go-to-definition
    - All positions optional; diagnostics always runs (no position needed)

### Position Format

Positions use 0-indexed line and character numbers:

```json
{
  "line": 10,      // 0-based line number
  "character": 5   // 0-based character offset in the line
}
```

## Command-Line Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--server` | LSP server command to benchmark (required) | - |
| `--config` | Path to configuration JSON file | - |
| `--iterations` | Number of iterations per operation | `100` |
| `--output` | Output JSON file for results | `benchmark-results.json` |

## Output Format

Results are saved as JSON with detailed statistics:

```json
{
  "timestamp": "2025-10-28T19:40:33Z",
  "server": "design-tokens-language-server",
  "iterations": 1000,
  "operations": [
    {
      "name": "initialize",
      "avg_latency_ns": 2782679,
      "min_latency_ns": 2782679,
      "max_latency_ns": 2782679,
      "p50_latency_ns": 2782679,
      "p95_latency_ns": 2782679,
      "p99_latency_ns": 2782679,
      "iterations": 1
    },
    {
      "name": "hover",
      "avg_latency_ns": 70135,
      "min_latency_ns": 55935,
      "max_latency_ns": 800930,
      "p50_latency_ns": 63707,
      "p95_latency_ns": 82445,
      "p99_latency_ns": 244242,
      "iterations": 1000
    }
  ],
  "memory_usage": {
    "idle_bytes": 17305600,
    "under_load_bytes": 17305600
  }
}
```

## Examples

### TypeScript Language Server

```bash
./lsp-bench \
  --server "typescript-language-server --stdio" \
  --config examples/typescript-config.json \
  --iterations 1000
```

### Rust Analyzer

```bash
./lsp-bench \
  --server "rust-analyzer" \
  --config examples/rust-config.json \
  --iterations 500
```

### Go Language Server (gopls)

```bash
./lsp-bench \
  --server "gopls" \
  --config examples/go-config.json \
  --iterations 1000
```

## Benchmarking Best Practices

1. **Use realistic test data** - Point `projectDir` at an actual codebase
2. **Choose representative positions** - Test common editing scenarios
3. **Run multiple iterations** - Use at least 100 iterations for statistical significance (1000+ recommended)
4. **Warm up the server** - The first few iterations may be slower due to caching/JIT
5. **Close other applications** - Minimize system noise during benchmarking
6. **Compare fairly** - Use identical config files when comparing different LSP servers

## Measured Operations

### Initialization
Measures the time to initialize the LSP server (handshake). Only runs once.

### Hover
Measures textDocument/hover request latency - fetches documentation/type info at a cursor position.

### Completion
Measures textDocument/completion request latency - fetches auto-completion suggestions.

### Diagnostics
Measures textDocument/diagnostic request latency - fetches errors/warnings for a document.

### Definition
Measures textDocument/definition request latency - finds the definition of a symbol.

## Memory Measurement

Memory usage is measured using Linux `/proc/[pid]/status` VmRSS (Resident Set Size):
- **Idle**: Memory usage right after initialization
- **Under Load**: Memory usage after performing 10 hover operations

On non-Linux systems, falls back to a 50MB estimate.

## Supported Language IDs

The tool auto-detects language IDs from file extensions:

| Extension | Language ID |
|-----------|-------------|
| `.js` | javascript |
| `.ts` | typescript |
| `.tsx` | typescriptreact |
| `.py` | python |
| `.go` | go |
| `.rs` | rust |
| `.css` | css |
| `.json` | json |
| `.yaml`, `.yml` | yaml |
| `.md` | markdown |
| _and many more..._ |  |

## Contributing

Contributions welcome! Areas for improvement:
- macOS/Windows memory measurement
- Additional LSP operations (rename, formatting, code actions)
- Statistical warmup period handling
- Multi-document concurrent testing
- Performance regression detection

## License

MIT

## See Also

- [Language Server Protocol Specification](https://microsoft.github.io/language-server-protocol/)
- [LSP Implementations](https://microsoft.github.io/language-server-protocol/implementors/servers/)
