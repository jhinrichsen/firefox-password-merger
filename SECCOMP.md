# Seccomp Syscall Filtering

This tool includes a Seccomp-BPF profile to restrict which system calls it can make, reducing attack surface if the binary is exploited.

## What is Seccomp?

**Seccomp** (Secure Computing Mode) is a Linux kernel feature that filters system calls. Even if an attacker exploits `fpm`, they cannot use blocked syscalls.

## Blacklist Approach

This profile uses a **blacklist** (default allow, block dangerous ones):

- ✅ Allows normal file operations, process management, memory allocation
- ❌ Blocks networking syscalls (tool doesn't need network access)
- ❌ Blocks dangerous operations (ptrace, kernel modules, reboot, etc.)

## Blocked Syscalls

### Network Operations (Primary Defense)
```
socket, bind, connect, listen, accept, accept4, socketpair
sendto, recvfrom, sendmsg, recvmsg, sendmmsg, recvmmsg, shutdown
```
**Why:** `fpm` never needs network access. Blocking prevents data exfiltration if exploited.

### Process Manipulation
```
ptrace, process_vm_readv, process_vm_writev
```
**Why:** Prevents attacker from debugging or manipulating other processes.

### Kernel Operations
```
init_module, finit_module, delete_module
kexec_load, kexec_file_load, reboot
```
**Why:** These require root anyway, but defense-in-depth.

### Exploitation Primitives
```
bpf, userfaultfd, perf_event_open
```
**Why:** Frequently used in kernel exploits. No legitimate need for `fpm`.

### Filesystem (Defense-in-Depth)
```
mount, umount, umount2, pivot_root, swapon, swapoff
```
**Why:** Already require `CAP_SYS_ADMIN`, but blocked for completeness.

## Usage

### Option 1: Firejail (Recommended)

[Firejail](https://firejail.wordpress.com/) is a SUID sandbox that can apply Seccomp profiles.

**Install:**
```bash
# Fedora
sudo dnf install firejail

# Ubuntu/Debian
sudo apt install firejail
```

**Run with Seccomp:**
```bash
firejail --seccomp.drop=@network,@module,@raw-io,@reboot,@swap,ptrace fpm passwords.csv export.csv
```

**Predefined sets:**
- `@network` - All networking syscalls
- `@module` - Kernel module operations
- `@raw-io` - Raw I/O operations
- `@reboot` - System reboot/shutdown
- `@swap` - Swap management

**Or use custom profile:**
```bash
firejail --profile=fpm.profile fpm passwords.csv export.csv
```

Create `fpm.profile`:
```
# Firejail profile for Firefox Password Merger
seccomp
seccomp.drop @network,@module,@raw-io,@reboot,@swap,ptrace,userfaultfd,bpf,perf_event_open

# Optional: Restrict filesystem access
private-dev
noroot
caps.drop all
```

### Option 2: systemd-run (Systemd Systems)

Use systemd's transient unit to apply Seccomp:

```bash
systemd-run --user --scope \
  --property=SystemCallFilter="~socket bind connect listen accept accept4 sendto recvfrom sendmsg recvmsg ptrace" \
  ./fpm passwords.csv export.csv
```

### Option 3: Docker/Podman

If running in container (uncommon for this tool):

```bash
podman run --rm -it \
  --security-opt seccomp=seccomp-blacklist.json \
  -v $PWD:/data \
  golang:1.24-alpine \
  /data/fpm /data/passwords.csv /data/export.csv
```

### Option 4: Native Go Implementation (Zero Dependencies)

For advanced users who want Seccomp embedded in the binary, a future version could use Go's `unix` package:

```go
// Requires: golang.org/x/sys/unix (adds dependency)
import "golang.org/x/sys/unix"

func enableSeccomp() {
    unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0)
    // Load BPF filter...
}
```

**Not implemented** to maintain zero-dependency guarantee.

## Verification

Test that networking is blocked:

```bash
# Run with Seccomp
firejail --seccomp.drop=@network ./fpm --help

# Should work fine (no network needed)
echo $?  # Exit code 0

# Try to verify blocking (requires test binary that attempts network)
firejail --seccomp.drop=@network nc -l 8080
# Should fail with "Operation not permitted"
```

## Why Not Whitelist?

**Whitelist approach** (default deny, allow specific syscalls):
- Brittle: Must list every syscall the Go runtime needs
- Breaks easily: New Go version uses new syscall → binary stops working
- Hard to maintain: List of 50+ syscalls for basic Go program

**Blacklist approach** (default allow, block dangerous ones):
- Robust: Go runtime can use whatever it needs
- Forward compatible: New Go versions work fine
- Focused: Only block what's genuinely dangerous
- **Recommended for userspace applications** by security experts

## Performance Impact

**Negligible.** Seccomp filtering happens in kernel space using BPF (Berkeley Packet Filter):
- Filter checks take nanoseconds
- No measurable impact on this I/O-bound tool
- Same technology used by Chrome, systemd, Docker

## Security Benefits

| Scenario | Without Seccomp | With Seccomp |
|----------|----------------|--------------|
| **Buffer overflow exploit** | Attacker can open socket, exfiltrate data | Network calls fail with EPERM |
| **RCE vulnerability** | Attacker can call any syscall | Limited to file operations |
| **Compromised binary** | Full process capabilities | Reduced blast radius |

## Compatibility

- **Linux kernel 3.5+** (2012) - Basic Seccomp-BPF
- **Linux kernel 3.17+** (2014) - SECCOMP_SET_MODE_FILTER
- **Linux kernel 4.8+** (2016) - SECCOMP_FILTER_FLAG_TSYNC

Modern distributions all supported. For ancient systems, Seccomp gracefully degrades (runs without filtering).

## References

- [Seccomp BPF Documentation](https://www.kernel.org/doc/html/latest/userspace-api/seccomp_filter.html)
- [Firejail Documentation](https://firejail.wordpress.com/features-3/man-firejail/)
- [Chrome Seccomp-BPF Sandbox](https://chromium.googlesource.com/chromium/src/+/HEAD/docs/linux/sandboxing.md)
- [systemd SystemCallFilter](https://www.freedesktop.org/software/systemd/man/systemd.exec.html#SystemCallFilter=)

## Feedback

If you find syscalls that should be blocked or unblocked, please open an issue with:
- The syscall name
- Why it should/shouldn't be blocked
- Your use case

Seccomp profile: `seccomp-blacklist.json`
