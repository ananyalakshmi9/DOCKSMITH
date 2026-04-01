# Docksmith 🛠️

**Docksmith** is a lightweight, educational container engine built from scratch in Go. It demonstrates the core principles of containerization, including Linux namespaces, filesystem isolation (chroot/pivot_root), and image layer management.

## 🚀 Features

- **Custom Container Runtime**: Uses Linux PID and Mount namespaces for isolation.
- **Image Builder**: Build images using a `Docksmithfile` (similar to a Dockerfile).
- **Layered Filesystem**: Implements a simple layered storage system with SHA-256 content addressing.
- **Image Management**: List and remove images stored in the local registry.
- **Environment Support**: Define and override environment variables at build and run time.

---

## 📖 Docksmith — How to Run

**Requires**: Docker Desktop installed and running on your Mac/Windows.

### Step 1 — Clone / open the project
```bash
cd /path/to/docksmith   # navigate to the project folder
```

### Step 2 — Start a Linux container (with project mounted)
**Mac / Linux (Terminal):**
```bash
docker run -it --privileged --rm -v $(pwd):/docksmith ubuntu bash
```

**Windows (PowerShell):**
```powershell
docker run -it --privileged --rm -v ${PWD}:/docksmith ubuntu bash
```

**Windows (Command Prompt):**
```cmd
docker run -it --privileged --rm -v %cd%:/docksmith ubuntu bash
```

*You are now inside a Linux shell. All remaining commands run here.*

### Step 3 — Install Go and jq
```bash
apt update && apt install -y golang jq docker.io
```

### Step 4 — Start Docker daemon (needed for setup)
```bash
dockerd &
```
*Wait ~4 seconds, then press Enter.*

### Step 5 — Build the Docksmith binary
```bash
cd /docksmith
go build -o docksmith .
```

### Step 6 — Import the base Python image
```bash
chmod +x setup.sh
./setup.sh
```
*Wait for: `Setup complete. docksmith is ready.`*

### Step 7 — Build the sample app image (cold build)
```bash
./docksmith build -t myapp ./sample-app
```
*All steps should show `[CACHE MISS]`.*

### Step 8 — Run the container
```bash
./docksmith run myapp
```

### Step 9 — Warm build (cache hits)
```bash
./docksmith build -t myapp ./sample-app
```
*COPY and RUN steps should now show `[CACHE HIT]`.*

### Step 10 — Test env override
```bash
./docksmith run -e MESSAGE=hello myapp
```

### Step 11 — List images
```bash
./docksmith images
```

### Step 12 — Remove image
```bash
./docksmith rmi myapp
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
