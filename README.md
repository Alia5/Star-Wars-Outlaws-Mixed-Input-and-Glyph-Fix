# SWOutlawsMixedInput

Mixed input for [SW Outlaws](https://store.steampowered.com/app/2842040/):
use a gamepad and mouse **at the same time**, without the game switching between them.

- Mouse input no longer switches the game to keyboard/mouse mode. Keyboard input still does.
- While in gamepad mode, mouse buttons, mouse look and the other keyboard/mouse bindings work alongside the gamepad.
- Mouse input no longer changes the last used device, so gamepad button prompts (e.g. PlayStation icons) stay.

## Installation

1. Download the latest release.
2. Extract it into the SW Outlaws install directory, next to `<game_dir>/Outlaws.exe`.

To uninstall, delete `dinput8.dll` and `SWOutlawsMixedInput.dll` from the game directory.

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
