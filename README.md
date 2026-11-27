# gowc

A fast, lightweight command-line word count utility written in Go, modeled after the Unix `wc` command.

## Features

- Count lines (`-l`), words (`-w`), UTF-8 characters (`-m`), and bytes (`-c`).
- Defaults to printing line, word, and byte counts when no flag is provided.
- Supports both file path arguments (printing the target path alongside the counts) and standard input (`stdin`) via pipes or redirection.
- Streams input rune-by-rune with `bufio.Reader`, keeping memory usage minimal on large files.

## Installation

Make sure you have Go installed, then build or install the binary from the repository root:

```bash
go build -o gowc .
```

Or install it directly into your `GOBIN`:

```bash
go install .
```

## Usage

```bash
gowc [flags] [file]
```

### Flags

| Flag | Description |
| :--- | :--- |
| `-l` | Print the number of lines (`\n`) |
| `-w` | Print the number of whitespace-separated words |
| `-m` | Print the number of UTF-8 characters (runes) |
| `-c` | Print the number of bytes |

When no flags are specified, `gowc` prints `<lines> <words> <bytes>` (followed by the file path when reading from a file).

### Examples

**Count lines, words, and bytes in a file:**

```bash
gowc file.txt
# Output: 7145 58164 342190 test.txt
```

**Count specific metrics:**

```bash
gowc -l file.txt
gowc -w file.txt
gowc -m file.txt
gowc -c file.txt
```

**Read from standard input (`stdin`):**

* **Linux / macOS / PowerShell:**
  ```bash
  cat test.txt | gowc -l
  ```

* **Windows Command Prompt (`cmd`):**
  ```cmd
  type test.txt | gowc -l
  ```
## Project Structure

- `gowc.go` — CLI flag parsing (`flag`), input source resolution (`os.Open` vs `os.Stdin`), rune-based counting logic, and output formatting.
