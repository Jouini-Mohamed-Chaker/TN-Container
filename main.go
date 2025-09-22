package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <run|child> [command...]\n", os.Args[0])
		os.Exit(1)
	}

	switch os.Args[1] {
	case "run":
		run()
	case "child":
		child()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command : %s\n", os.Args[1])
		os.Exit(1)
	}
}
func run() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Error no command specified\n")
		os.Exit(1)
	}

	fmt.Printf("Running %v as PID %d\n", os.Args[2:], os.Getpid())

	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:   syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS,
	}
	must(cmd.Run())

}

func child() {
	fmt.Printf("Running %v as PID %d\n", os.Args[2:], os.Getpid())

	setupCgroups()
	must(syscall.Sethostname([]byte("TunisianContainer")))
	must(syscall.Chroot("/home/medalydridi/archfs"))
	must(syscall.Chdir("/"))
	must(syscall.Mount("proc", "proc", "proc", 0, ""))

	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Error no command specified for child\n")
		os.Exit(1)
	}

	var cmd *exec.Cmd
	if len(os.Args) ==3 {
		cmd = exec.Command(os.Args[2])
	} else {
		cmd = exec.Command(os.Args[2], os.Args[3:]...)
	}

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()

	syscall.Unmount("/proc", 0)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Command failed: %v\n", err)
		os.Exit(1)
	}

}

func setupCgroups() {
	cgroupBase := "/sys/fs/cgroup/"
	pidsPath := filepath.Join(cgroupBase, "pids")
	containerPath := filepath.Join(pidsPath, "medalydridi")

	// Create cgroups directory
	must(os.MkdirAll(containerPath, 0755))

	// Configure cgroup limits
	must(os.WriteFile(filepath.Join(containerPath, "pids.max"), []byte("20"), 0644))
	must(os.WriteFile(filepath.Join(containerPath,"notify_on_release"), []byte("1"), 0644))
	must(os.WriteFile(filepath.Join(containerPath,"cgroups.procs"), []byte(strconv.Itoa(os.Getpid())), 0644))
}

func must(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
