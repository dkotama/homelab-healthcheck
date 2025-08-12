# Health Check Server for Homelab

A lightweight Go-based health check server that provides system healthcheck and status information for your homelab servers. Perfect for healthcheck Cockpit and other services with external healthcheck tools.

## Features

- 🔐 **Token-based authentication** to prevent unauthorized access
- 📊 **Comprehensive system metrics**: uptime, CPU load, memory, disk usage
- 🔧 **Service healthcheck**: Check status of important services (Cockpit, SSH, etc.)
- 🐳 **Dockerized** for easy deployment
- 📡 **JSON API** for easy integration with healthcheck tools
- 🏥 **Built-in health checks** for Docker
- 🚀 **Lightweight** and efficient

## Quick Start

### 1. Clone and Setup

```bash
# Create project directory
mkdir healthcheck-server
cd healthcheck-server

# Create the files (copy the provided code into these files)
# main.go, Dockerfile, docker-compose.yml, go.mod, go.sum, Makefile
```

### 2. Configure Your Token

Edit `docker-compose.yml` and change the token:

```yaml
environment:
  - HEALTH_TOKEN=your-super-secret-token-here
```

### 3. Build and Run

```bash
# Using Make (recommended)
make up

# Or using docker-compose directly
docker-compose up -d
```

### 4. Test the Endpoints

```bash
# Test health endpoint (requires token)
curl "http://localhost:8080/?token=your-super-secret-token-here" | jq .

# Test simple ping endpoint (no token required)
curl "http://localhost:8080/ping" | jq .
```

## API Endpoints

### Main Health Check: `/?token=YOUR_TOKEN`

Returns comprehensive system information:

```json
{
  "status": "healthy",
  "timestamp": "2025-08-12T10:30:00Z",
  "uptime": "15d 4h 23m",
  "load": {
    "load1": 0.15,
    "load5": 0.18,
    "load15": 0.12
  },
  "memory": {
    "total_mb": 8192,
    "available_mb": 6144,
    "used_mb": 2048,
    "used_percent": 25.0
  },
  "disk": [
    {
      "filesystem": "/dev/sda1",
      "size": "50G",
      "used": "15G",
      "available": "32G",
      "used_percent": "32%",
      "mount_point": "/"
    }
  ],
  "network": "192.168.1.100",
  "os": {
    "hostname": "homelab-server",
    "os": "Linux",
    "kernel": "6.8.0-40-generic",
    "architecture": "amd64"
  },
  "services": [
    {
      "name": "cockpit",
      "status": "active"
    },
    {
      "name": "ssh",
      "status": "active"
    }
  ]
}
```

### Simple Ping: `/ping`

Returns basic status without authentication:

```json
{
  "status": "ok",
  "timestamp": "2025-08-12T10:30:00Z",
  "uptime": "15d 4h 23m"
}
```

## Integration with Healthcheck Tools

### Uptime Kuma

1. Add new monitor
2. Monitor Type: HTTP(s)
3. URL: `http://your-server:8080/?token=your-token`
4. Method: GET
5. Expected Status Code: 200

### Pingdom/Other Services

Use the same URL format: `http://your-server:8080/?token=your-token`

### Grafana/Prometheus

The JSON response can be easily parsed by healthcheck tools that support JSON APIs.

## Configuration

### Environment Variables

- `HEALTH_TOKEN`: Authentication token (default: "default-secret-token")
- `PORT`: Server port (default: "8080")

### Docker Compose Options

The docker-compose.yml includes several mounting options:

- `network_mode: host`: Required to access host network information
- `pid: host`: Required to read host process information  
- Volume mounts for `/proc`, `/sys`: Required for system metrics

## Development

### Local Development

```bash
# Install dependencies
make deps

# Build locally
make build-local

# Run locally
HEALTH_TOKEN=your-token make run-local
```

### Make Commands

```bash
make build     # Build Docker image
make run       # Start services
make stop      # Stop services
make restart   # Restart services
make logs      # View logs
make test      # Test endpoints
make clean     # Clean up everything
make status    # Check container status
```

## Security Considerations

- Always use a strong, unique token
- Consider running behind a reverse proxy with SSL
- The service runs as non-root user in the container
- Only expose the port you need
- Consider firewall rules to restrict access

## Troubleshooting

### Container Issues

```bash
# Check container status
make status

# View logs
make logs

# Access container shell
make shell
```

### Permission Issues

The container needs host access for system healthcheck. Ensure:
- `network_mode: host` is set
- `pid: host` is set  
- Volume mounts are properly configured

### Cockpit Detection

The service checks Cockpit on `localhost:9090`. If Cockpit runs on a different port or host, modify the `checkCockpitStatus()` function in `main.go`.

## License

MIT License - feel free to modify and use in your homelab!

## Contributing

PRs welcome! Some ideas for improvements:
- Additional service checks
- More detailed disk information  
- Network interface healthcheck
- Container healthcheck integration
- Alerting capabilities