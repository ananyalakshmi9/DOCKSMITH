package runtime

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// RunIsolated executes child process in new PID and Mount namespaces
func RunIsolated(rootfs string, cmdArgs []string, env []string, workDir string) error {
	args := []string{"internal-init", rootfs, workDir}
	args = append(args, cmdArgs...)

	cmd := exec.Command("/proc/self/exe", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = env

	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}

// RunInit runs inside the isolated environment as PID 1
func RunInit() error {
	if len(os.Args) < 5 {
		return fmt.Errorf("invalid arguments")
	}
	rootfs := os.Args[2]
	workDir := os.Args[3]
	cmdArgs := os.Args[4:]

	// Make mounts private so pivot_root won't leak isolation
	if err := syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, ""); err != nil {
		return fmt.Errorf("make private root failed: %v", err)
	}

	// Bind mount rootfs onto itself (required by pivot_root)
	if err := syscall.Mount(rootfs, rootfs, "bind", syscall.MS_BIND|syscall.MS_REC, ""); err != nil {
		return fmt.Errorf("bind mount rootfs failed: %v", err)
	}

	putold := filepath.Join(rootfs, ".putold")
	if err := os.MkdirAll(putold, 0700); err != nil {
		return err
	}

	if err := syscall.PivotRoot(rootfs, putold); err != nil {
		if err := syscall.Chroot(rootfs); err != nil {
			return fmt.Errorf("chroot fallback failed: %v", err)
		}
	} else {
		if err := syscall.Chdir("/"); err != nil {
			return err
		}
		putoldPath := "/.putold"
		if err := syscall.Unmount(putoldPath, syscall.MNT_DETACH); err != nil {
			return err
		}
		os.RemoveAll(putoldPath)
	}

	// Mount isolated procfs
	syscall.Mount("proc", "/proc", "proc", 0, "")
	defer syscall.Unmount("/proc", 0)

	os.MkdirAll(workDir, 0755)
	if err := syscall.Chdir(workDir); err != nil {
		return fmt.Errorf("chdir %s failed: %v", workDir, err)
	}

	execPath, err := exec.LookPath(cmdArgs[0])
	if err != nil {
		execPath = cmdArgs[0]
	}

	return syscall.Exec(execPath, cmdArgs, os.Environ())
}
