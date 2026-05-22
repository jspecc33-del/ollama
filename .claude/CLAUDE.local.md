# Project Memory (Local)

Instructions here apply to this project but should not be checked into version control.

## Local Notes

### Kimi-CLI Installation

**Install Script Location:** `./install.sh`

**Prerequisites:**
- bash shell (Unix/Linux/macOS or WSL on Windows)
- curl or wget

**Installation Steps:**
1. On a Unix/Linux/macOS system or WSL:
   ```bash
   bash install.sh
   ```
   Or use the direct command:
   ```bash
   curl -L code.kimi.com/install.sh | bash
   ```

2. This will install:
   - `uv` package manager (if not already present)
   - Python 3.13 runtime
   - `kimi-cli` command-line tool

**Verify Installation:**
```bash
kimi-cli --help
```

**Common Commands:**
- `kimi-cli --version` — Check installed version
- `kimi-cli --help` — View available commands
- `kimi-cli <command> --help` — Get help for specific command

### Environment Setup

- **Python Version:** 3.13 (installed via uv)
- **Package Manager:** uv
- **CLI Tool:** kimi-cli

### Windows Users

Windows doesn't natively support bash. Options:
1. **WSL (Recommended):** Windows Subsystem for Linux
   - Install WSL2 from Microsoft Store
   - Run install script within WSL terminal
2. **Git Bash:** Alternative bash environment for Windows
3. **Direct Server:** If you have SSH access to a Unix server, run there

