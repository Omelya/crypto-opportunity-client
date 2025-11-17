# Production Deployment Guide

## Overview

This guide covers deploying the Premium Trading Client in a production environment with best practices for security, monitoring, and reliability.

## Prerequisites

- Go 1.24.7 or later
- Linux/Unix server (recommended: Ubuntu 22.04 LTS)
- Minimum 2GB RAM, 20GB storage
- Stable internet connection
- Access to exchange APIs (Binance, Bybit, OKX)

## Environment Setup

### 1. Environment Variables

Create a `.env` file or set system environment variables:

```bash
# Required
JWT_SECRET_KEY=<your-secure-random-string-min-32-chars>

# Optional
LOG_LEVEL=info  # debug, info, warn, error
SERVER_URL=wss://your-server.com/ws
```

**Security Best Practices:**
- Use a cryptographically secure random string for `JWT_SECRET_KEY` (minimum 32 characters)
- Never commit `.env` to version control
- Rotate JWT secrets periodically

Generate secure JWT secret:
```bash
openssl rand -base64 32
```

### 2. System Configuration

#### File Descriptors
Increase file descriptor limits for WebSocket connections:

```bash
# Edit /etc/security/limits.conf
* soft nofile 65535
* hard nofile 65535
```

#### Systemd Service

Create `/etc/systemd/system/premium-client.service`:

```ini
[Unit]
Description=Premium Trading Client
After=network.target

[Service]
Type=simple
User=trading
Group=trading
WorkingDirectory=/opt/premium-client
EnvironmentFile=/opt/premium-client/.env
ExecStart=/opt/premium-client/premium-client start
Restart=on-failure
RestartSec=10s
StandardOutput=journal
StandardError=journal

# Security
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/premium-client/data /opt/premium-client/logs

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl daemon-reload
sudo systemctl enable premium-client
sudo systemctl start premium-client
```

## Logging

### Log Configuration

Logs are automatically managed with rotation:

- **Location**: `logs/premium-client.log`
- **Max Size**: 100 MB per file
- **Retention**: 3 backup files
- **Max Age**: 28 days
- **Compression**: Enabled

### Log Levels

- `debug`: Detailed debugging information
- `info`: General informational messages (default)
- `warn`: Warning messages
- `error`: Error messages

Set log level via environment variable:
```bash
export LOG_LEVEL=debug
```

### Viewing Logs

**Console output:**
```bash
journalctl -u premium-client -f
```

**File logs:**
```bash
tail -f logs/premium-client.log
```

**Structured log parsing:**
```bash
cat logs/premium-client.log | jq '.level == "error"'
```

## Security

### API Key Storage

API keys are stored securely using:
1. **OS Keyring** (preferred): Encrypted by system keyring
2. **AES-256-GCM** (fallback): When keyring is unavailable

**Best Practices:**
- Use API keys with minimum required permissions
- Enable IP whitelisting on exchanges
- Use read-only keys for testing
- Rotate API keys regularly

### Network Security

1. **Firewall Configuration**:
```bash
# Allow only necessary outbound connections
sudo ufw allow out 443/tcp  # HTTPS
sudo ufw allow out 9443/tcp # WebSocket
```

2. **TLS/SSL**: All connections use TLS 1.2+

3. **DNS Security**: Use secure DNS resolvers

## Monitoring

### Health Checks

Monitor application health:

```bash
# Check if process is running
systemctl status premium-client

# Check recent logs
journalctl -u premium-client --since "5 minutes ago"

# Check database
ls -lh data/trades.db
```

### Key Metrics to Monitor

1. **System Metrics**:
   - CPU usage (should be < 50%)
   - Memory usage (should be < 1GB)
   - Disk space (logs + database)
   - Network latency to exchanges

2. **Application Metrics**:
   - WebSocket connection status
   - Number of active trades
   - API error rate
   - Trade execution time

3. **Trading Metrics**:
   - Daily P&L
   - Win rate
   - Average profit per trade
   - Stuck trades count

### Alerting

Set up alerts for:
- Service crashes/restarts
- API authentication failures
- Stuck trades detected
- Daily loss limit reached
- WebSocket disconnections > 5 minutes

## Performance Optimization

### 1. Database Optimization

```bash
# Regular vacuum (run weekly)
sqlite3 data/trades.db "VACUUM;"

# Analyze query performance
sqlite3 data/trades.db "ANALYZE;"
```

### 2. Log Rotation

Logs automatically rotate, but monitor disk usage:

```bash
# Check log directory size
du -sh logs/

# Manual cleanup if needed (keeps last 7 days)
find logs/ -name "*.log.gz" -mtime +7 -delete
```

### 3. Memory Management

Monitor memory usage:
```bash
watch -n 5 'ps aux | grep premium-client'
```

If memory grows continuously (memory leak), restart service:
```bash
systemctl restart premium-client
```

## Backup and Recovery

### Database Backup

**Automated backup script** (`/opt/premium-client/backup.sh`):

```bash
#!/bin/bash
BACKUP_DIR="/opt/premium-client/backups"
DATE=$(date +%Y%m%d_%H%M%S)
DB_FILE="data/trades.db"

mkdir -p $BACKUP_DIR
sqlite3 $DB_FILE ".backup $BACKUP_DIR/trades_$DATE.db"
gzip $BACKUP_DIR/trades_$DATE.db

# Keep only last 30 days
find $BACKUP_DIR -name "*.db.gz" -mtime +30 -delete

echo "Backup completed: trades_$DATE.db.gz"
```

Add to crontab (daily at 2 AM):
```bash
0 2 * * * /opt/premium-client/backup.sh >> /opt/premium-client/logs/backup.log 2>&1
```

### Configuration Backup

Backup important files:
- `.env` (encrypted storage recommended)
- `config.yaml`
- Exchange credentials (from OS keyring)

### Recovery Procedure

1. Stop service: `systemctl stop premium-client`
2. Restore database: `gunzip -c backup.db.gz > data/trades.db`
3. Verify configuration
4. Start service: `systemctl start premium-client`

## Troubleshooting

### Common Issues

#### 1. "Not authenticated" error
```bash
# Re-authenticate
./premium-client login --telegram-id YOUR_ID
```

#### 2. WebSocket disconnections
- Check network connectivity
- Verify server URL in config
- Check firewall rules
- Review logs for specific error

#### 3. API errors
- Verify API keys are valid
- Check exchange API status
- Verify IP whitelist
- Check rate limits

#### 4. Stuck trades
- Check `STUCK TRADE` in logs
- Manual resolution may be required
- Contact exchange support if needed

### Debug Mode

Enable debug logging:
```bash
export LOG_LEVEL=debug
./premium-client start
```

### Log Analysis

**Find errors in last hour:**
```bash
journalctl -u premium-client --since "1 hour ago" | grep ERROR
```

**Count trades by status:**
```bash
sqlite3 data/trades.db "SELECT status, COUNT(*) FROM trades GROUP BY status;"
```

**Check stuck trades:**
```bash
sqlite3 data/trades.db "SELECT * FROM trades WHERE is_stuck = 1;"
```

## Graceful Shutdown

The application supports graceful shutdown with 30-second timeout:

1. Send SIGTERM/SIGINT: `kill -TERM <pid>`
2. Bot stops accepting new trades
3. WebSocket disconnects cleanly
4. Database closes properly
5. All resources released

**Forced shutdown** (not recommended):
```bash
kill -9 <pid>
```

## Production Checklist

Before going to production:

- [ ] Generate secure JWT secret
- [ ] Configure environment variables
- [ ] Set up systemd service
- [ ] Configure log rotation
- [ ] Set up database backups
- [ ] Configure monitoring/alerting
- [ ] Test graceful shutdown
- [ ] Verify API keys (read-only for testing)
- [ ] Enable IP whitelisting on exchanges
- [ ] Set appropriate risk limits in config
- [ ] Test on testnet first
- [ ] Review security settings
- [ ] Document incident response procedures
- [ ] Set up on-call rotation (if team)

## Updates and Maintenance

### Updating the Application

1. **Backup current version:**
```bash
cp premium-client premium-client.backup
sqlite3 data/trades.db ".backup data/trades.backup.db"
```

2. **Stop service:**
```bash
systemctl stop premium-client
```

3. **Update binary:**
```bash
git pull
go build -o premium-client ./cmd/client
```

4. **Start service:**
```bash
systemctl start premium-client
```

5. **Verify:**
```bash
systemctl status premium-client
journalctl -u premium-client -n 50
```

### Maintenance Window

Recommended: Weekly maintenance window (low trading volume period)
- Review logs
- Check database size
- Verify backups
- Update dependencies
- Review trading performance

## Support

For issues or questions:
- Check logs first (`logs/premium-client.log`)
- Review troubleshooting section
- Check GitHub issues
- Contact support team

## Security Incidents

In case of security incident:
1. Immediately stop the service
2. Revoke compromised API keys
3. Review logs for suspicious activity
4. Rotate all secrets
5. Investigate root cause
6. Document incident
7. Implement additional controls
