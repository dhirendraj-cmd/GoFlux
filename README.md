# GoFlux

**GoFlux** is a GUI-based file copying and backup utility written in **Go**.

It allows users to select multiple files from a source location and copy them to multiple destinations simultaneously. The copy engine uses **goroutines and channels** to perform concurrent file-copy operations.

The project is currently **under active development**.

> **Status:** V1.5 — GUI integrated, core copy engine working

---

## Why GoFlux?

Copying important files to multiple backup locations manually can be repetitive and time-consuming.

GoFlux is being built to make this process simpler:

```text
                ┌───────────────┐
                │ Source Files  │
                └───────┬───────┘
                        │
                        ▼
                ┌───────────────┐
                │    GoFlux     │
                │  Copy Engine  │
                └───────┬───────┘
                  ┌─────┼─────┐
                  ▼     ▼     ▼
              ┌─────┐ ┌─────┐ ┌─────┐
              │ D1  │ │ D2  │ │ D3  │
              └─────┘ └─────┘ └─────┘
                Backup destinations
```

Instead of copying files to each destination one by one, GoFlux can process multiple copy operations concurrently.

---

## Current Features

### File Copying

- Select multiple files from a source location
- Copy files to multiple destinations
- Concurrent file-copy operations using Go **goroutines**
- Communication between concurrent operations using **channels**
- Separate copy engine from the GUI layer

### GUI

The current GUI is built using **[Fyne](https://fyne.io/)**.

The GUI currently provides a way to:

- Browse/select files
- Select destinations
- Start the copying process
- Interact with the copy engine through the UI

The UI is intentionally still simple — the focus at this stage is on getting the underlying system and architecture working before polishing the interface.

---

## Architecture

The project currently separates the user interface from the core file-copying logic.

```text
                    ┌──────────────┐
                    │    main.go   │
                    └──────┬───────┘
                           │
                           ▼
                    ┌──────────────┐
                    │      UI      │
                    │    (Fyne)    │
                    └──────┬───────┘
                           │
                           ▼
                    ┌──────────────┐
                    │ Copy Engine  │
                    │     Go       │
                    └──────┬───────┘
                           │
                    ┌──────┼──────┐
                    ▼      ▼      ▼
                  Worker Worker Worker
                    │      │      │
                    ▼      ▼      ▼
                  Dest 1  Dest 2  Dest 3
```

The application starts through `main`, which launches the UI. The UI interacts with the underlying copy engine rather than containing the actual file-copying implementation.

This separation is intentional and will make it easier to evolve the project as more features are added.

---

## Concurrency

One of the main goals of this project is to understand and use Go's concurrency primitives in a practical system.

The copy engine uses:

- **Goroutines** for concurrent work
- **Channels** for communication between concurrent operations
- File-system operations provided by Go's standard library

The goal isn't simply to "add goroutines" to the application, but to explore how concurrent work can be structured safely around a real file-processing problem.

---

## Tech Stack

- **Go**
- **Fyne** — GUI toolkit
- **Goroutines** — concurrent file operations
- **Channels** — communication between concurrent operations
- **Go standard library** — file-system and I/O operations

Fyne provides a cross-platform GUI toolkit for Go applications.

---

## Project Structure

```text
multiFiles-copying-project/
│
├── cmd/
│   └── ...
│
├── internal/
│   └── ...
│
├── ui/
│   └── ...
│
├── go.mod
├── go.sum
└── README.md
```

The project keeps the UI and application logic separated so that the copy engine can evolve independently from the GUI.

---

## Running the Project

### Prerequisites

You need:

- Go
- A C compiler / development toolchain required by Fyne
- A system with graphical support

Fyne's current setup documentation lists Go, a C compiler, and system graphics support among its development requirements.

### Clone the repository

```bash
git clone https://github.com/dhirendraj-cmd/multiFiles-copying-project.git
cd multiFiles-copying-project
```

### Run

```bash
go run ./cmd
```

The application starts the Fyne GUI through the UI package.

---

## Development Status

GoFlux is currently in **development**.

### V1

The initial version focused on building the core file-copying functionality and experimenting with concurrent file operations.

### V1.5

The current version introduces the **Fyne GUI** on top of the existing copy engine.

The goal of V1.5 is not visual polish. It is to establish a usable interface while keeping the underlying copy engine separate from the UI.

### V2 — Planned

Future development may include:

- Better GUI/UX
- Copy progress tracking
- Per-file status
- Error reporting
- Copy cancellation
- Improved concurrency control
- Smarter destination handling
- Better backup management
- More robust handling of large files
- Performance improvements
- Packaging/distribution

The exact V2 feature set may change as the project evolves.

---

## What I'm Learning Through This Project

This project is also a practical exercise in systems programming with Go.

The main areas I'm exploring are:

- Go concurrency
- Goroutines and channels
- File I/O
- Filesystem operations
- Concurrent workload design
- Separation of UI and application logic
- Error handling
- Resource management
- Building desktop applications in Go

Rather than treating Go only as an API/backend language, this project is an attempt to use it for a more system-oriented problem.

---

## Roadmap

```text
[x] Basic file copying
[x] Multiple destinations
[x] Concurrent copy operations
[x] Goroutines
[x] Channels
[x] GUI integration
[ ] Better GUI/UX
[ ] Progress tracking
[ ] Cancellation
[ ] Improved error handling
[ ] Smarter copy engine
[ ] Performance improvements
[ ] Packaging / distribution
```

---

## License

This project is currently under development. License information will be added as the project matures.

---

## Project

**GoFlux**  
A concurrent file-copying and backup utility written in Go.

Built as a practical exploration of **Go, concurrency, filesystem operations, and desktop GUI development**.
