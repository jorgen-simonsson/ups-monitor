# UPS Monitor

A simple command-line tool to monitor UPS (Uninterruptible Power Supply) devices via NUT (Network UPS Tools).

## Features

- Connects to a local or remote NUT server
- Displays key UPS metrics:
  - Device model and manufacturer
  - Power status (online/on battery)
  - Battery charge and voltage
  - Input/output voltage
  - Load percentage
  - Runtime remaining

## Tech Stack

- **Go** - Programming language
- **[NUT (Network UPS Tools)](https://networkupstools.org/)** - Backend UPS monitoring daemon
- **[go.nut](https://github.com/robbiet480/go.nut)** - Go client library for NUT

## Prerequisites

- USB cable connected between the UPS and the Linux machine
- NUT server installed, configured, and running (see [DRIVER_INSTALL.md](DRIVER_INSTALL.md) for setup)
- Go 1.21 or later

## Installation

```bash
git clone https://github.com/jorgen-simonsson/ups-monitor.git
cd ups-monitor
go build .
```

## Usage

Connect to local NUT server (localhost:3493):

```bash
./ups-monitor
```

Connect to a remote NUT server:

```bash
./ups-monitor <hostname>
```

### Example Output

```
Connected to NUT server at localhost:3493

=== UPS: digitus ===
Description: Digitus DN-170076 UPS (via USB)

Status              : OL
Battery Charge      : 95
Battery Voltage     : 27.1
Input Voltage       : 229.4
Output Voltage      : 229.4
Load                : 0
```

### Status Codes

- `OL` - Online (on mains power)
- `OB` - On Battery
- `LB` - Low Battery
- `CHRG` - Charging
- `DISCHRG` - Discharging

## License

MIT
