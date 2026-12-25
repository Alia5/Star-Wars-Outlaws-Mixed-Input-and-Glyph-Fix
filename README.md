# SWOutlawsMixedInput

Mixed input for [SW Outlaws](https://store.steampowered.com/app/2842040/):
use a gamepad and mouse **at the same time**, without the game switching between them.

- Mouse input no longer switches the game to keyboard/mouse mode. Keyboard input still does.
- Gamepad button prompts stay on mouse input, instead of flickering to keyboard prompts.
- The controller button icons can be set to a fixed type, e.g. Xbox or PlayStation.

## Installation

1. Download the latest release.
2. Extract it into the SW Outlaws install directory, next to `<game_dir>/Outlaws.exe`.

To uninstall, delete `dinput8.dll` and `SWOutlawsMixedInput.dll` from the game directory.

## Configuration

`SWOutlawsMixedInput.toml`, next to `SWOutlawsMixedInput.dll`:

```toml
# true, false
# Unset/deleted: true
mixed_input = true

# Mouse sensitivity in menus and photo mode
# Unset/deleted: 0.1
mouse_stick_sensitivity = 0.1

# xbox, ps4, ps5, switch, stadia
# Unset/deleted: the game auto detects the controller
glyphs = "ps5"
```

## Logs

The log is written to `SWOutlawsMixedInput.log` in the game directory.

For debugging, set these environment variables (e.g. in the launch options):

- `SWOMI_LOG_LEVEL`: `trace`, `debug`, `info` (default), `warn` or `error`
- `SWOMI_LOG_CONSOLE=1`: opens a console window showing the log

## How it works

- `dinput8.dll` is a small proxy loader (`loader/`).
  It forwards DirectInput to the real system `dinput8.dll`
  and, inside `<game_dir>/Outlaws.exe` only, loads `SWOutlawsMixedInput.dll`.
  Set env `SWOMI_SUPPRESS_LOADING` to skip loading it.
- `SWOutlawsMixedInput.dll` is the mod, written in Go (`-buildmode=c-shared`).
  It finds game code by byte signatures and patches/detours it (`hook/`, `pattern/`, `mod/`).

## Building

Requirements (Windows): Go, [just](https://github.com/casey/just), CMake + MSVC (or LLVM-MinGW/LLVM-UCRT),
a cgo C compiler (e.g. LLVM-MinGW/LLVM-UCRT), and
[goversioninfo](https://github.com/josephspurrier/goversioninfo).

```sh
just build            # Debug build into dist/
just build Release    # Release build
just deploy           # Build and copy into the game directory (SWOMI_GAME_DIR)
just test             # Tests; signature tests run against Outlaws.exe when found
just lint
```

Signature tests look for `Outlaws.exe` in the default Steam library, or in `SWOMI_GAME_DIR`.

## License

[GPL-3.0](LICENSE.txt)

## LLMs

This project uses partial copies of my own (human written) code from other projects...
However, tha game specific parts of it are also LLM-slop. So, yeah, whatever ¯\\\_(ツ)_/¯  

You don't have to like it, and I don't like it either.  
However, when you just want to play the damn game, I don't see myself caring too much about making the effort myself...
