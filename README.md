# Speed Reader (Spritz-style)

A tiny local web app that opens your browser and speed-reads any text file one word at a time, with play/pause, WPM control, scrubbing, and skip buttons.

---

## Prerequisites

* **Go** (matches your `go.mod`): `go 1.23.0`
  *(If you’re on an older Go, you can change the `go` line in `go.mod` to your installed version, e.g. `1.21`.)*
* A terminal (macOS/Linux/WSL/PowerShell)

---

## Files in this repo

* `./main.go` — the server + HTML/JS widget
* `./go.sh` — convenience runner script
* `./go.mod` — module file (you can also generate it yourself; see below)

---

## Option A — Use the provided `go.mod`

If `./go.mod` already exists (as included here):

```bash
# (optional) make the helper script executable
chmod +x ./go.sh

# Run with your text file; pass extra args like --port 9090 if you want
./go.sh /path/to/your/textfile.txt
```

This expands to:

```bash
go run . --file "/path/to/your/textfile.txt"
```

Then your browser should open to `http://localhost:8085`.
Use the controls to play/pause, change WPM, skip ±10, or scrub progress.

---

## Option B — Create `go.mod` yourself (from scratch)

If you see `go: go.mod file not found...`, initialize a module:

```bash
# Inside the project directory (where main.go lives)
go mod init speed-reader
go mod tidy
```

Now you can run:

```bash
go run . --file "/path/to/your/textfile.txt"
```

Or with the helper script:

```bash
chmod +x ./go.sh
./go.sh /path/to/your/textfile.txt
```

---

## Build a binary (optional)

```bash
go build -o speed-reader
./speed-reader --file "/path/to/your/textfile.txt"
# custom port
./speed-reader --file "/path/to/your/textfile.txt" --port 9090
```

On Windows (PowerShell):

```powershell
go build -o speed-reader.exe
.\speed-reader.exe --file "C:\path\to\file.txt"
```

---

## Script usage (`go.sh`)

```bash
./go.sh /path/to/textfile.txt            # uses default port 8085
./go.sh /path/to/textfile.txt --port 9090
```

If you get “permission denied”:

```bash
chmod +x ./go.sh
```

---

## Troubleshooting

* **`go: go.mod file not found`**
  Run `go mod init speed-reader && go mod tidy` in the project directory.

* **Browser doesn’t open automatically**
  The app tries `open` (macOS), `xdg-open` (Linux), or `start` (Windows). If it doesn’t open, visit the URL manually:

  * `http://localhost:8085` (or whatever port you chose)

* **Port already in use**
  Pick another: `--port 9090`

* **Long/large files**
  It’s all in-memory. Extremely large files could be slow; try splitting the file.

---

## Example

```bash
# Your example path:
go run . --file ~/Downloads/1dollarscan/txt-the-new-science-of-technical-analysis-thomas-r-demark-247p_0471035483.txt
```

Or with the script:

```bash
./go.sh ~/Downloads/1dollarscan/txt-the-new-science-of-technical-analysis-thomas-r-demark-247p_0471035483.txt
```

---

## Notes

* The app serves a single page at `/` and blocks so it stays running.
* The text is safely embedded in JavaScript using JSON string encoding.
* The UI uses simple CSS; no external frameworks required.

Happy speed-reading! 🚀
