# CursorBeacon

A tiny Windows system tray app that shows where your mouse cursor is when another app hides it — RustDesk view-only mode, full-screen apps, certain games, presentation tools, etc.

When the cursor disappears, CursorBeacon draws a small red dot with a black outline at the cursor position. As soon as the cursor becomes visible again, the dot vanishes. You don't have to do anything.

## Features

- **Auto-detect** (default ON) — watches for hidden cursors and shows the dot only when needed
- **Force mode** — manually always-on, independent of detection
- **Click-through** — the dot is a layered transparent window; it never blocks clicks underneath
- **Tiny** — single ~4 MB exe, no installer, no runtime, no console window
- **Tray UI** — blue tray icon when idle, yellow when the dot is active

## How it works

| Cursor-hiding mechanism | How CursorBeacon detects it |
|---|---|
| App calls `SetCursor(NULL)` | `GetCursorInfo` reports `hCursor == 0` |
| App calls `ShowCursor(FALSE)` past the counter | `GetCursorInfo` reports `flags & CURSOR_SHOWING == 0` |

A 10 Hz poll on `GetCursorInfo` flips an atomic flag. A separate 1000 Hz ticker calls `GetCursorPos` + `SetWindowPos` to keep the dot locked to the pointer.

The dot itself is a `WS_EX_LAYERED | WS_EX_TRANSPARENT | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE` Win32 window with an elliptical `SetWindowRgn`, painted black then red in `WM_PAINT`.

## Usage

1. Run `mouse-cursor.exe`. A blue mouse-pointer icon appears in the system tray.
2. The dot turns on automatically whenever something hides the cursor. No interaction needed.
3. Right-click the tray icon for the menu:
   - **Auto-detect hidden cursor** — toggle automatic detection (default ON)
   - **Force cursor visible** — always show the dot, regardless of cursor state
   - **Quit**

To launch on login: `Win+R` → `shell:startup` → drop a shortcut to `mouse-cursor.exe` in that folder.

## Configuration

Tweak the constants in source, then rebuild:

| Constant | File | Default | Effect |
|---|---|---|---|
| `dotDiameter` | `dot.go` | 12 | Dot size in pixels |
| `dotBorder` | `dot.go` | 2 | Black ring thickness in pixels |
| Poll rate | `main.go` (`pollLoop`) | 100 ms | How fast auto-detect reacts |
| Position rate | `dot.go` (`runDot` ticker) | 1 ms | How smoothly the dot tracks the cursor |

## Build from source

Requires Go 1.21+ on Windows.

```sh
go build -ldflags "-H windowsgui -s -w" -o mouse-cursor.exe .
```

That's it — `resource.syso` (the embedded tray/EXE icon) is checked into the repo, so a default `go build` works.

To regenerate the icon yourself with different colors or shape:

```sh
go install github.com/akavel/rsrc@latest
go build -tags genicon -o genicon.exe .
./genicon.exe                      # writes icon.ico (32x32 blue)
rsrc -ico icon.ico -o resource.syso
go build -ldflags "-H windowsgui -s -w" -o mouse-cursor.exe .
```

## Known limitation

Auto-detect catches the two common cursor-hiding mechanisms. If an app uses a third method — a custom cursor handle whose bitmap is fully transparent — `hCursor` is non-zero and `flags` says showing, so detection misses it. In that case, toggle **Force cursor visible** manually. (Bitmap inspection to catch this case is a small, well-scoped addition; open an issue if you need it.)

## License

MIT
