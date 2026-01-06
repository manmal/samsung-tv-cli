# Samsung TV CLI - Specification

## Overview
A comprehensive Go CLI for controlling Samsung Smart TVs via WebSocket API.

## Goals
1. **Fake TV Suite**: Comprehensive mock that simulates Samsung TV behavior across all generations
2. **100+ Tests**: Extensive test coverage using the fake
3. **Multi-TV Support**: Control multiple TVs from one CLI
4. **SQLite Storage**: Deadlock-proof architecture (WAL mode, shared DB at ~/.samsung-tv-cli/data.db)

## Architecture

### Packages
```
cmd/samsung-tv/      # CLI entry point
pkg/tv/              # TV client implementation
pkg/fake/            # Fake TV server for testing
pkg/storage/         # SQLite storage (tokens, TV configs)
internal/protocol/   # WebSocket protocol types
```

### Samsung TV Generations & Protocols
| Generation | Years | Protocol | Port | Notes |
|------------|-------|----------|------|-------|
| Legacy     | 2011-2013 | TCP | 55000 | Simple text protocol |
| 2014       | 2014 | TCP | 8001 | JSON over TCP |
| Tizen J/K  | 2015-2016 | WebSocket | 8001 | ws:// no SSL |
| Tizen M+   | 2017+ | WebSocket | 8002 | wss:// with SSL, token auth |

### Discovered TV Info (UE55JU6470)
```json
{
  "id": "uuid:950cae3c-cc85-4fcb-aa7f-c144215a7b8d",
  "name": "[TV] UE55JU6470",
  "version": "2.0.25",
  "device": {
    "type": "Samsung SmartTV",
    "model": "15_HAWKM_UHD_2D",
    "modelName": "UE55JU6400",
    "networkType": "wireless",
    "ip": "192.168.1.220",
    "resolution": "1920x1080",
    "countryCode": "AT",
    "wifiMac": "F8:04:2E:E3:05:E8"
  }
}
```

### WebSocket Protocol

#### Connection URL
```
ws://{ip}:8001/api/v2/channels/samsung.remote.control?name={base64_name}
wss://{ip}:8002/api/v2/channels/samsung.remote.control?name={base64_name}&token={token}
```

#### Message Types

**Send Key Command:**
```json
{
  "method": "ms.remote.control",
  "params": {
    "Cmd": "Click",
    "DataOfCmd": "KEY_VOLUP",
    "Option": "false",
    "TypeOfRemote": "SendRemoteKey"
  }
}
```

**Channel Connect Response:**
```json
{
  "event": "ms.channel.connect",
  "data": {
    "id": "...",
    "token": "...",  // 2017+ models only
    "clients": [...]
  }
}
```

### Supported Keys
```
Power: KEY_POWER, KEY_POWEROFF
Navigation: KEY_UP, KEY_DOWN, KEY_LEFT, KEY_RIGHT, KEY_ENTER, KEY_RETURN, KEY_EXIT
Volume: KEY_VOLUP, KEY_VOLDOWN, KEY_MUTE
Channel: KEY_CHUP, KEY_CHDOWN, KEY_CH_LIST
Numbers: KEY_0 - KEY_9
Colors: KEY_RED, KEY_GREEN, KEY_YELLOW, KEY_BLUE
Media: KEY_PLAY, KEY_PAUSE, KEY_STOP, KEY_REWIND, KEY_FF, KEY_REC
Menu: KEY_MENU, KEY_HOME, KEY_GUIDE, KEY_INFO, KEY_TOOLS
Smart: KEY_SMART_HUB, KEY_SOURCE, KEY_HDMI
Apps: ms.channel.emit (method: "ms.webapps.request", params: {"app_id": "..."})
```

### App IDs (Common)
```
Netflix: 11101200001
YouTube: 111299001912
Prime Video: 3201512006785
Disney+: 3201901017640
Plex: 3201512006963
```

## Fake TV Implementation

### Requirements
1. Simulate WebSocket server on configurable port
2. Support all TV generations (Legacy, 2014, 2015-2016, 2017+)
3. Track state: power, volume, mute, channel, current app
4. Respond to all key commands appropriately
5. Generate realistic device info for each generation
6. Support token generation/validation (2017+ models)
7. Configurable latency/error injection for resilience testing

### Fake TV State Machine
```go
type FakeTV struct {
    Generation   TVGeneration
    Power        bool
    Volume       int      // 0-100
    Muted        bool
    Channel      int
    CurrentApp   string
    Token        string   // for 2017+
    ConnectedClients []Client
}
```

## CLI Commands

```bash
# Discovery
samsung-tv scan                    # Discover TVs on network
samsung-tv list                    # List saved TVs

# TV Management
samsung-tv add <ip> [--name alias] # Add a TV
samsung-tv remove <alias|ip>       # Remove a TV
samsung-tv info [alias]            # Show TV info

# Control (uses default TV or --tv flag)
samsung-tv power [on|off|toggle]   # Power control
samsung-tv vol <up|down|set N>     # Volume
samsung-tv mute [on|off|toggle]    # Mute
samsung-tv ch <N|up|down>          # Channel
samsung-tv key <KEY_NAME>          # Send raw key
samsung-tv app <name|id>           # Launch app
samsung-tv apps                    # List installed apps

# Advanced
samsung-tv wake <alias>            # Wake on LAN
samsung-tv pair <alias>            # Pair with TV (2017+)
samsung-tv macro <name>            # Run saved macro
samsung-tv macro save <name> <keys...>
```

## SQLite Schema

```sql
-- TVs table
CREATE TABLE tvs (
    id TEXT PRIMARY KEY,
    alias TEXT UNIQUE,
    ip TEXT NOT NULL,
    mac TEXT,
    model TEXT,
    generation TEXT,
    token TEXT,
    last_seen INTEGER,
    created_at INTEGER
);

-- Macros table
CREATE TABLE macros (
    id TEXT PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    keys TEXT NOT NULL,  -- JSON array
    created_at INTEGER
);
```

## Test Plan (100+ tests)

### Fake TV Tests (40+)
- [ ] Startup/shutdown lifecycle
- [ ] WebSocket connection handling
- [ ] Device info response (all generations)
- [ ] Key command handling (all keys)
- [ ] State transitions (power, volume, channel)
- [ ] Token generation/validation (2017+)
- [ ] Multiple client handling
- [ ] Connection timeout handling
- [ ] Invalid message handling
- [ ] Latency injection
- [ ] Error injection

### Client Tests (30+)
- [ ] Discovery via SSDP
- [ ] Connection to all generations
- [ ] Send all key types
- [ ] App launching
- [ ] Token persistence
- [ ] Reconnection logic
- [ ] Timeout handling
- [ ] Concurrent commands
- [ ] Wake on LAN

### Storage Tests (15+)
- [ ] DB initialization
- [ ] TV CRUD operations
- [ ] Macro CRUD operations
- [ ] Concurrent access (WAL)
- [ ] Migration handling

### CLI Tests (15+)
- [ ] All commands parse correctly
- [ ] Error messages
- [ ] Output formatting
- [ ] Config file handling

### Integration Tests (10+)
- [ ] Full flow: scan -> add -> control -> remove
- [ ] Multi-TV scenarios
- [ ] Macro recording and playback
