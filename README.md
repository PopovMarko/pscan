# PScan - Port Scanner

## Project Description

A CLI utility for port scanning written in Go. Allows checking port availability on a list of hosts. Educational project for learning Go programming language and working with network connections.

## Features

- 🚀 Fast port scanning
- 📝 Support for host lists from file
- 🎯 Flexible port range configuration
- 💻 CLI interface for convenient operation
- ⚡ Concurrent execution for high performance

## Technology Stack

- **Language:** Go (Golang)
- **Architecture:** CLI application
- **Standard Library:** net, flag, os, bufio

## Project Structure

```
pscan/
├── main.go           # Main application file
├── cmd/              # CLI commands and flags
├── scan/             # Port scanning logic
├── pscan.hosts       # File with list of hosts
├── pscan             # Compiled binary (Linux)
├── go.mod            # Go module file
├── go.sum            # Dependencies checksums
└── LICENSE           # Project license
```

## Installation

### For Linux

#### Option 1: Using Pre-built Binary

```bash
# Clone the repository
git clone https://github.com/PopovMarko/pscan.git
cd pscan

# Grant execute permissions
chmod +x pscan

# Run
./pscan -h
```

#### Option 2: Compile from Source

```bash
# Clone the repository
git clone https://github.com/PopovMarko/pscan.git
cd pscan

# Compile
go build -o pscan

# Run
./pscan -h
```

### For Windows

```bash
# Clone the repository
git clone https://github.com/PopovMarko/pscan.git
cd pscan

# Compile for Windows
go build -o pscan.exe

# Run
pscan.exe -h
```

### For macOS

```bash
# Clone the repository
git clone https://github.com/PopovMarko/pscan.git
cd pscan

# Compile
go build -o pscan

# Run
./pscan -h
```

## Usage

### Basic Usage

```bash
# Show help
./pscan -h

# Scan single host on specific port
./pscan -host 192.168.1.1 -p 80

# Scan port range
./pscan -host example.com -p 80-443

# Scan list of hosts from file
./pscan -hosts-file pscan.hosts -p 22,80,443
```

### Command Line Parameters

- `-host` - single host to scan (IP address or domain)
- `-hosts-file` - path to file with list of hosts
- `-p` - ports to scan (single port, range, or comma-separated list)
- `-timeout` - connection timeout in milliseconds (default: 1000)

### Hosts File Format

Create a `pscan.hosts` file with list of hosts (one per line):

```
192.168.1.1
example.com
10.0.0.5
google.com
```

### Usage Examples

```bash
# Check SSH port on server
./pscan -host 192.168.1.100 -p 22

# Scan web ports on multiple hosts
./pscan -hosts-file servers.txt -p 80,443,8080

# Scan port range with custom timeout
./pscan -host example.com -p 1-1000 -timeout 500

# Check typical service ports
./pscan -host 192.168.1.1 -p 21,22,23,25,80,443,3306,5432
```

## Output

The program outputs scan results in the following format:

```
Scanning host: example.com
Port 22: Open
Port 80: Open
Port 443: Open
Port 8080: Closed

Scanning host: 192.168.1.1
Port 22: Open
Port 80: Closed
```

## Technical Features

### Concurrency
- Using goroutines for parallel scanning
- Efficient handling of multiple connections
- Optimized system resource usage

### Error Handling
- Handling unreachable hosts
- Timeouts to prevent hanging
- Input parameter validation

### Network Capabilities
- TCP port scanning
- IPv4 and IPv6 support
- Configurable connection timeout

## Requirements

- Go 1.16 or higher (for compilation)
- Permissions to open network connections
- Linux/Windows/macOS

## Learning Objectives

This project was created to learn:
- Go programming language basics
- Working with network connections in Go
- CLI development using the flag package
- Concurrency and goroutines
- Working with the file system
- Error handling in Go

## Limitations

⚠️ **Important:** Use this tool only for scanning your own systems or with permission from the network owner. Unauthorized port scanning may be illegal.

## Future Improvements

- [ ] Add UDP scanning
- [ ] Implement saving results to file
- [ ] Add result visualization
- [ ] Support CIDR notation for IP ranges
- [ ] Service detection on open ports
- [ ] Progress bar for long scans
- [ ] JSON/XML output format

## Author

Popov Marko Vyacheslavovych

## License

This project is licensed under the terms of the LICENSE file

---

**Note:** Educational project. Use responsibly and with permission from system owners.
