# GGRAB

![GGRAB Preview](preview.gif)

GGRAB provides a streamlined command-line interface for cherry-picking specific files or folders from supported Git forges, powered by Go and the Bubble Tea ecosystem. Focused on speed and ease of use, it offers a beautiful TUI that lets you grab exactly what you need without the wait times of a full git clone.

### Why use GGRAB?

* No more clone-and-delete: Grab exactly what you need, when you need it.
* Easy on the eyes: A clean, heavily themed terminal interface that makes browsing feel smooth.
* Works where you are: Installs quickly via Go Install or a portable batch installer.
* Find things fast: Quickly search and navigate through any repository's folders with fuzzy search.
* Code Previews: Preview source code natively inside your terminal with syntax highlighting.
* Branch Switcher: Dynamically swap between branches in real-time without leaving the browser.
* Release Browser: View interactive release patch notes and download compiled assets instantly.
* Bookmarks: Save your most visited repositories to the home screen for lightning-fast access.
* Handles the big stuff: Built with an asynchronous, multi-threaded download manager to fetch hundreds of files concurrently.

### Installation

#### Developers
If you have Go installed on your system, you can build and install the binary globally.

```bash
go install github.com/nerdblud/ggrab@latest
```

#### Windows Users
A portable installer is provided to instantly configure the application on any Windows machine.
1. Download the ggrab.exe and installer.bat files.
2. Run installer.bat.
3. The executable will be securely moved to your local application data folder and registered to your system PATH.

### Usage

Simply launch the application from your terminal:

```bash
ggrab
```

From the Home Screen, you can enter any GitHub repository URL.

### Keybindings

* Enter: Open Folder / Select Bookmark
* Space: Select File for Download
* /: Search and Filter Files
* b: Switch Repository Branch
* r: Browse Published Releases
* f: Save Repository to Bookmarks
* d: Start Download
* p: Preview Syntax-Highlighted Code
* i: Toggle Icons
* Esc: Go Back / Quit

### Architecture

GGRAB was built entirely in Go using The Elm Architecture pattern via Charmbracelet's Bubble Tea. It relies directly on the GitHub REST API to fetch trees without recursive bloat, maximizing operational speed.
