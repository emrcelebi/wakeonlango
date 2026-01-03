# Wake-on-LAN

A simple Wake-on-LAN utility with a GUI (Fyne).

## Features
- Save devices with MAC address, IP address, Username, and Alias.
- Wake devices using Magic Packets.
- Remote Poweroff via SSH (`ssh username@IP "sudo poweroff"`).
- Cross-platform support (Windows and Linux).

## How to use

To run the GUI, you need to have CGO enabled and a C compiler (like GCC) installed on your system.

### Windows
1. Install [MSYS2](https://www.msys2.org/) or [MinGW-w64](https://www.mingw-w64.org/).
2. Add the `bin` folder to your PATH.
3. Run:
   ```powershell
   go run .
   ```

To build as a GUI application (no console window):
```powershell
go build -ldflags="-H windowsgui" -o WakeOnLan.exe .
```

### Ubuntu / Linux

You can use the provided `Makefile` to simplify the process.

1. Install dependencies:
   ```bash
   make deps
   ```
   Or manually:
   ```bash
   sudo apt-get update
   sudo apt-get install build-essential libgl1-mesa-dev xorg-dev
   ```

2. Build and Run:
   ```bash
   make build
   ./WakeOnLan
   ```
   Or run directly:
   ```bash
   make run
   ```

### Cross-Compilation (Building for Linux on Windows)

Building a GUI application for Linux from Windows is complex because of **CGO** requirements. If you see an error like `unknown type name 'sigset_t'`, it means your Windows C compiler cannot find Linux system headers.

**Recommended Solution:**
Use [fyne-cross](https://github.com/fyne-io/fyne-cross), which uses Docker to provide the correct environment:
1. Install Docker.
2. Install fyne-cross: `go install github.com/fyne-io/fyne-cross@latest`
3. Build for Linux:
   ```powershell
   fyne-cross linux
   ```

Alternatively, use **WSL (Windows Subsystem for Linux)** to build natively following the Ubuntu instructions above.

## Packaging for Distribution

We use the [Fyne CLI tool](https://developer.fyne.io/started/packaging) for packaging.

1. Install the tool:
   ```bash
   go install fyne.io/fyne/v2/cmd/fyne@latest
   ```

2. Package for your OS:
   - **Windows:** `fyne package -os windows -icon icon.png`
   - **linux:** `fyne package -os linux -icon icon.png`

## Project Structure
- `main.go`: Entry point.
- `wol.go`: Core logic (Wake-on-LAN and SSH Poweroff).
- `gui.go`: Fyne-based GUI implementation (requires CGO).
- `gui_nocgo.go`: Fallback for environments without CGO.
- `macs.json`: Storage for saved device information.
