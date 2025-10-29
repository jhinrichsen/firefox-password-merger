# Threat Model

This document analyzes security threats to Firefox Password Merger using the STRIDE methodology.

## Overview

**Purpose:** Merge Firefox password CSV exports from multiple machines into a git-tracked source of truth.

**Trust Boundary:** User's local machine, local file system, local git repository.

**Security Assumptions:**
- User's machine is not compromised
- User has physical access to both password files
- Git repository is private and access-controlled
- User understands CSV files contain plaintext passwords

## Assets

### Critical Assets

1. **Password CSV Files**
   - Contains plaintext usernames and passwords
   - Most sensitive asset
   - Impact if compromised: Complete credential disclosure

2. **Git Repository History**
   - Historical password data
   - Deleted passwords still in git history
   - Impact if compromised: Historical credential disclosure

3. **Backup Files (.bak)**
   - Created before applying changes
   - Contains previous state with passwords
   - Impact if compromised: Credential disclosure

### Supporting Assets

4. **Binary Executable (fpm)**
   - If compromised, could exfiltrate passwords
   - Static binary, no dynamic dependencies

5. **Terminal/Shell Environment**
   - Interactive mode reads from stdin
   - Terminal history may log passwords

## STRIDE Analysis

### Spoofing (Identity)

| Threat | Description | Likelihood | Impact | Mitigation | Status |
|--------|-------------|------------|--------|------------|--------|
| **Fake Git Binary** | Malicious `git` binary in PATH could intercept passwords | Low | Critical | User responsible for PATH security; consider hardcoded git path | Open |
| **Malicious Git History** | Attacker modifies git history to inject passwords | Low | High | Git integrity checks; user should verify commits | Accepted Risk |
| **GUID Collision** | Duplicate GUIDs causing Firefox import confusion | Medium | Low | Document limitation; consider GUID validation | Documented |

**Verdict:** Low risk. User controls environment. No remote authentication.

### Tampering (Integrity)

| Threat | Description | Likelihood | Impact | Mitigation | Status |
|--------|-------------|------------|--------|------------|--------|
| **CSV Tampering** | Malicious actor modifies CSV before merge | Low | High | Backups created; git tracks changes | Mitigated |
| **Binary Tampering** | fpm binary modified to steal passwords | Low | Critical | Build from source; git commit verification | Accepted Risk |
| **Git Repository Tampering** | Attacker modifies git objects | Very Low | High | Git's SHA-1 integrity; user responsible | Accepted Risk |
| **Backup Overwrite** | .bak file overwritten during merge | Low | Medium | Timestamped backups | Mitigated |

**Verdict:** Low-Medium risk. Backups and git history provide integrity. Users should build from source.

### Repudiation (Auditing)

| Threat | Description | Likelihood | Impact | Mitigation | Status |
|--------|-------------|------------|--------|------------|--------|
| **No Audit Log** | Can't prove who merged passwords | High | Low | Git commit history tracks merges | Mitigated |
| **Anonymous Changes** | Changes without attribution | Medium | Low | Git author in commits | Mitigated |

**Verdict:** Low risk. Git provides full audit trail.

### Information Disclosure (Confidentiality)

| Threat | Description | Likelihood | Impact | Mitigation | Status |
|--------|-------------|------------|--------|------------|--------|
| **Plaintext CSV** | Passwords in plaintext on disk | High | Critical | User education; Firefox limitation | Documented |
| **Backup Files Exposed** | .bak files left in accessible locations | Medium | Critical | Warn user; document cleanup | Documented |
| **Git History Disclosure** | Old passwords in git history | Medium | High | Private repo; `.git/` permissions | Documented |
| **Terminal History** | Passwords logged in shell history | Low | Medium | Tool doesn't pass passwords via CLI | Mitigated |
| **Memory Dump** | Passwords in process memory | Very Low | Critical | No mitigation (OS-level concern) | Accepted Risk |
| **Error Messages** | Password in error output | Low | Critical | Code review for error handling | Mitigated |

**Verdict:** High risk. Inherent to CSV format. User education critical.

### Denial of Service (Availability)

| Threat | Description | Likelihood | Impact | Mitigation | Status |
|--------|-------------|------------|--------|------------|--------|
| **Large CSV Files** | Extremely large CSV causes crash | Low | Low | Memory efficient parsing | Mitigated |
| **Git History DoS** | Reading huge git history causes hang | Very Low | Low | Limit to 10 commits | Mitigated |
| **Disk Space Exhaustion** | Multiple backups fill disk | Very Low | Low | User manages backups | Accepted Risk |
| **Malformed CSV** | Corrupted CSV causes panic | Low | Low | LazyQuotes parsing; skip malformed rows | Mitigated |

**Verdict:** Low risk. Tool handles edge cases gracefully.

### Elevation of Privilege (Authorization)

| Threat | Description | Likelihood | Impact | Mitigation | Status |
|--------|-------------|------------|--------|------------|--------|
| **Command Injection** | Shell command injection via git params | Medium | Critical | Input validation: `^[a-f0-9]{7,40}$` | Mitigated |
| **Path Traversal** | Read/write arbitrary files | Low | High | Use `-C directory` flag; no user-controlled paths | Mitigated |
| **Privilege Escalation** | Tool gains elevated privileges | Very Low | Critical | Runs as user; no setuid/sudo | Mitigated |

**Verdict:** Low risk. Strong input validation prevents injection attacks.

## Attack Scenarios

### Scenario 1: Malicious CSV Export

**Attacker Goal:** Inject malicious data into merged password database.

**Attack Vector:**
1. Attacker crafts malicious `export.csv` with command injection attempts
2. User runs `fpm passwords.csv malicious-export.csv`
3. Tool processes malicious CSV

**Impact:** Potential code execution if CSV parsing is vulnerable.

**Mitigation:**
- Use Go's `encoding/csv` standard library (well-tested)
- No `eval()` or shell execution with CSV data
- Input validation on git commit hashes only

**Risk Level:** Low (CSV data never executed)

### Scenario 2: Git Command Injection

**Attacker Goal:** Execute arbitrary commands via git operations.

**Attack Vector:**
1. Attacker gains write access to git repository
2. Creates commit with malicious hash-like identifier
3. Tool executes git commands with attacker-controlled input

**Impact:** Remote code execution on user's machine.

**Mitigation:**
- Commit hash validation: `commitHashPattern = regexp.MustCompile("^[a-f0-9]{7,40}$")`
- Use `git -C directory` instead of `cd`
- Fixed arguments for git commands
- `#nosec G204` annotation with justification

**Risk Level:** Low (Strong validation in place)

**Code Reference:** git.go:24-29, git.go:122-128

### Scenario 3: Credential Exfiltration via Modified Binary

**Attacker Goal:** Steal passwords by distributing trojanized binary.

**Attack Vector:**
1. Attacker distributes modified `fpm` binary
2. User downloads and runs malicious binary
3. Binary exfiltrates passwords to attacker

**Impact:** Complete credential disclosure.

**Mitigation:**
- Users should build from source (git commit hash verification)
- **Seccomp filtering:** Running with `--seccomp.drop=@network` blocks all network syscalls
- Reproducible builds allow community verification

**Risk Level:** Medium (Users should build from source)
**Risk Level with Seccomp:** Low (Network exfiltration blocked)

### Scenario 4: Backup File Leakage

**Attacker Goal:** Obtain passwords from unprotected backup files.

**Attack Vector:**
1. User runs `fpm -f passwords.csv export.csv`
2. Tool creates `passwords.csv.bak` with timestamp
3. Backup file left with overly permissive permissions
4. Attacker gains read access (shared machine, backup sync, etc.)

**Impact:** Credential disclosure from backup.

**Mitigation:**
- Backups inherit original file permissions
- User education about backup cleanup
- Documentation warns about backup files

**Risk Level:** Medium (User responsibility)

### Scenario 5: Git History Mining

**Attacker Goal:** Extract deleted passwords from git history.

**Attack Vector:**
1. Attacker gains access to git repository
2. Runs `git log --all -- passwords.csv`
3. Extracts historical passwords using `git show`

**Impact:** Disclosure of old/rotated credentials.

**Mitigation:**
- Private repository with access controls
- User education about git history
- Consider `git filter-branch` for sensitive deletions

**Risk Level:** Medium (Accepted risk with warnings)

## Security Controls

### Preventive Controls

| Control | Type | Implementation | Effectiveness |
|---------|------|----------------|---------------|
| Input Validation | Technical | Regex for commit hashes | High |
| Pure Static Binary | Technical | `CGO_ENABLED=0` (no C deps, no shared libs) | High |
| Zero Dependencies | Design | Stdlib only | High |
| Seccomp Filtering | Technical | Optional syscall blacklist (blocks networking) | High |
| Dry-run Default | Operational | Requires `-f` flag | Medium |
| Command Sanitization | Technical | Fixed git arguments | High |

### Detective Controls

| Control | Type | Implementation | Effectiveness |
|---------|------|----------------|---------------|
| gosec SAST | Technical | `.golangci.yml` | High |
| govulncheck | Technical | `make vulncheck` | High |
| Code Review | Process | Manual review | Medium |
| Git Audit Log | Technical | Git commit history | High |

### Corrective Controls

| Control | Type | Implementation | Effectiveness |
|---------|------|----------------|---------------|
| Automatic Backups | Technical | `.bak` with timestamp | High |
| Git History | Technical | Rollback capability | High |
| Error Handling | Technical | Graceful failure | Medium |

## Risk Summary

| Risk Category | Level | Justification |
|--------------|-------|---------------|
| **Supply Chain** | Low | Zero external dependencies |
| **Code Execution** | Low | Strong input validation |
| **Data Confidentiality** | High | Plaintext CSV (Firefox limitation) |
| **Data Integrity** | Low | Git tracking + backups |
| **Availability** | Low | Graceful error handling |
| **Overall Risk** | Medium | Confidentiality risk accepted |

## Residual Risks

### Accepted Risks

1. **Plaintext CSV Storage**
   - **Risk:** Passwords stored in plaintext
   - **Reason:** Firefox export limitation
   - **Acceptance:** Documented; user responsibility

2. **Git History Contains Passwords**
   - **Risk:** Deleted passwords remain in history
   - **Reason:** Git design principle
   - **Acceptance:** Documented; private repo required

3. **External Git Dependency**
   - **Risk:** Relies on system git binary
   - **Reason:** Simplicity vs. pure Go git library
   - **Acceptance:** Input validation mitigates injection

4. **No Pre-built Binaries**
   - **Risk:** Users must build from source
   - **Reason:** No release process, no binary distribution
   - **Acceptance:** Build from source is recommended for security tools

### Risk Mitigation Roadmap

- [x] **Implemented:** Seccomp syscall filtering
- [x] **Implemented:** SBOM generation
- [ ] **Future:** SLSA Level 3 provenance attestation (requires CI/CD)
- [x] **Implemented:** OpenSSF Scorecard integration
- [ ] **Future:** Consider pure Go git implementation

## Compliance

### OWASP Top 10 (2021)

| OWASP Category | Applicable | Status |
|----------------|-----------|--------|
| A01: Broken Access Control | No | N/A (local tool) |
| A02: Cryptographic Failures | Yes | Documented limitation (CSV plaintext) |
| A03: Injection | Yes | **Mitigated** (input validation) |
| A04: Insecure Design | Partial | Threat model documented |
| A05: Security Misconfiguration | Partial | Hardening flags enabled |
| A06: Vulnerable Components | No | **Zero dependencies** |
| A07: Auth Failures | No | N/A (local tool) |
| A08: Software Integrity | Partial | **Build from source** (git verification) |
| A09: Logging Failures | Yes | Git provides audit trail |
| A10: SSRF | No | N/A (no network) |

### CWE Coverage

- **CWE-78 (OS Command Injection):** Mitigated via regex validation
- **CWE-22 (Path Traversal):** Mitigated via `-C` flag usage
- **CWE-327 (Weak Crypto):** N/A (no crypto operations)
- **CWE-311 (Plaintext Storage):** Accepted risk, documented

## Security Testing Checklist

- [x] Input validation (commit hashes)
- [x] Static analysis (gosec)
- [x] Vulnerability scanning (govulncheck)
- [ ] Fuzzing (future)
- [ ] Penetration testing (community)
- [x] Code review
- [x] Threat modeling (this document)

## References

- [STRIDE Threat Modeling](https://learn.microsoft.com/en-us/azure/security/develop/threat-modeling-tool-threats)
- [OWASP Threat Modeling](https://owasp.org/www-community/Threat_Modeling)
- [CWE Top 25](https://cwe.mitre.org/top25/)
- [SLSA Framework](https://slsa.dev/)

## Maintenance

This threat model should be reviewed:
- Before each major release
- After significant code changes
- When new attack vectors are discovered
- Annually (minimum)

**Last Updated:** 2024-10-29
**Next Review:** 2025-10-29
