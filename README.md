# Cobscur

Just me experimenting with Go. A simple HTTP proxy that blocks trackers and strips identifying headers and provides some analytics in a TUI dashboard. 

> [!NOTE]
> The TUI is entirely vibe-coded so there may be some problems with it.

## Installation

### Build from Source
```bash
git clone https://github.com/ojasinha/cobscur.git
cd cobscur
go build -o cobscur ./cmd/cobscur
```

## Usage

```bash
# Start with default settings (port 8080, medium privacy, dashboard enabled)
./cobscur

# Custom port
./cobscur -port 9090

# High privacy mode
./cobscur -privacy high

# Disable dashboard (standard logging)
./cobscur -no-dashboard
```

### Command Line Flags
- `-port`: Port to listen on (default: "8080")
- `-privacy`: Privacy level - "low", "medium", or "high" (default: "medium")
- `-no-dashboard`: Disable TUI dashboard and use standard logging (default: false)