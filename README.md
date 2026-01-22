# ASCII Art Web

## Description
Web application that converts plain text into ASCII art using selectable fonts: `standard`, `shadow`, and `thinkertoy`. Serves a simple HTML form to submit text and a style, and returns rendered ASCII-art.

## Authors
- Project owner (workspace author)

## Requirements
- Go 1.18+ installed
- Linux (development tested here)
- Font data files located in `data/`:
  - `data/standard.txt`
  - `data/shadow.txt`
  - `data/thinkertoy.txt`

## Usage (how to run)
From the project root:

Development run:
```bash
go run ./cmd
```
Then open: http://localhost:8080

Build and run:
```bash
go build -o ascii-art-web ./cmd
./ascii-art-web
```

Form fields:
- Style: select `standard`, `shadow`, or `thinkertoy`.
- Text: multiline text to convert.

Validation:
- Only printable ASCII characters (space through tilde) are accepted.
- CR and LF are normalized. Unknown characters are rejected with an error message.

## Implementation details (algorithm)
- Entry point: `cmd/main.go`
  - Handlers: `handleIndex` (GET) renders the form, `handleASCII` (POST) validates input and renders output.
  - Template: `static/index.html`.

- Font loading:
  - `internal/transform/FileRead` opens the chosen font file.
  - `internal/transform/Dictionary` parses the file. Each character is represented as 8 text rows plus separator lines; characters are mapped using a known ordering string of printable runes.

- Rendering:
  - `internal/ascii/ToASCII` requests the font map and calls the transformer.
  - `internal/transform/TransformChar`:
    1. Normalize CRLF to LF and split input into lines.
    2. For each input line and for each of the 8 ASCII-art rows, iterate runes of the input line and append the corresponding row slice from the font map to build the rendered row.
    3. Skip runes not present in the font map.
    4. Preserve blank lines and insert appropriate newlines between rows and input lines.

- Error handling:
  - Font file errors cause server-side logs and a non-zero exit in `ascii.ToASCII` (via `os.Exit`).
  - Input validation errors are shown in the rendered form.

## Project layout
- `cmd/` — application entrypoint (`main.go`)
- `internal/ascii/` — ASCII conversion API (`ascii.go`)
- `internal/transform/` — font loading and transform logic (`dictionary.go`, `transform.go`)
- `static/index.html` — web form/template
- `data/` — ASCII font files

## Notes & Known issues
- Non-printable or out-of-range runes cause validation failure.
- If a font file is missing or malformed the server will log an error and exit.
- Font parsing assumes a specific layout (8 lines per character, separator lines).

## Contributing
Open an issue or submit a PR for bug fixes and improvements.

## License
Licensed under the MIT License. See the [`LICENSE`](LICENSE) file for details.