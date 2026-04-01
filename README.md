# Docksmith 🛠️

**Docksmith** is a lightweight, educational container engine built from scratch in Go. It demonstrates the core principles of containerization, including Linux namespaces, filesystem isolation (chroot/pivot_root), and image layer management.

## 🚀 Features

- **Custom Container Runtime**: Uses Linux PID and Mount namespaces for isolation.
- **Image Builder**: Build images using a `Docksmithfile` (similar to a Dockerfile).
- **Layered Filesystem**: Implements a simple layered storage system with SHA-256 content addressing.
- **Image Management**: List and remove images stored in the local registry.
- **Environment Support**: Define and override environment variables at build and run time.

---

## 📋 Prerequisites

- **OS**: Linux (Uses Linux-specific syscalls like `unshare`, `mount`, and `pivot_root`).
- **Go**: Version 1.22 or higher.
- **Docker**: Required only for the initial setup to export a base rootfs (e.g., `python:3.11-slim`).
- **Tools**: `sha256sum`, `tar`, `jq`, `stat`.

---

## 🛠️ Getting Started

### 1. Setup the Environment
Run the setup script to create the necessary directories and import the base Python image:
```bash
chmod +x setup.sh
./setup.sh
```
This initializes `~/.docksmith` and populates it with a base layer.

### 2. Build Docksmith
Compile the binary:
```bash
go build -o docksmith main.go
```

---

## 📖 Usage

### Build an Image
Build a new image from a `Docksmithfile`:
```bash
sudo ./docksmith build -t <image_name:tag> <context_directory>
```
*Note: `sudo` is required for namespace and mount operations.*

### Run a Container
Start an isolated container from an image:
```bash
sudo ./docksmith run <image_name:tag> [command...] [-e KEY=VALUE]
```
If no command is provided, it defaults to the `CMD` defined in the image.

### List Images
View all stored images:
```bash
./docksmith images
```

### Remove an Image
Delete an image from the local registry:
```bash
./docksmith rmi <image_name:tag>
```

---

## 🧪 Example: Sample App

The repository includes a `sample-app` to demonstrate functionality.

1. **Navigate to the sample app**:
   ```bash
   cd sample-app
   ```

2. **Build the image**:
   ```bash
   sudo ../docksmith build -t my-python-app:latest .
   ```

3. **Run the container**:
   ```bash
   sudo ../docksmith run my-python-app:latest
   ```
   Or override the environment variable:
   ```bash
   sudo ../docksmith run my-python-app:latest -e MESSAGE="Hello from Docksmith!"
   ```

---

## 📂 Project Structure

- `main.go`: Entry point and CLI router.
- `cmd/`: CLI command implementations (`build`, `run`, `images`, `rmi`).
- `internal/runtime/`: Core container isolation logic using Linux syscalls.
- `internal/builder/`: Logic for parsing `Docksmithfile` and creating image layers.
- `internal/store/`: Local image and layer storage management.
- `sample-app/`: A demonstration application.

---

## ⚠️ Important Note
This project is for **educational purposes**. It lacks many production-grade features of Docker (like network isolation, resource limits via cgroups, and multi-stage builds) and requires root privileges to operate.
