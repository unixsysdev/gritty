# MCP Docker Sandbox Server Deployment Guide

This guide provides instructions for deploying the MCP Docker Sandbox Server in various environments.

## Prerequisites

Before deploying the server, ensure you have the following:

- Docker and Docker Compose
- Go 1.19 or later (for building from source)
- A system with sufficient resources (CPU, memory, disk space)
- Network access for downloading Docker images

## Deployment Options

### 1. Docker Compose (Recommended)

The easiest way to deploy the server is using Docker Compose.

#### Step 1: Create docker-compose.yml

```yaml
version: '3.8'

services:
  mcp-server:
    image: mcp-sandbox-server:latest
    container_name: mcp-server
    ports:
      - "8080:8080"
      - "9090:9090"  # Metrics port
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
      - mcp-data:/var/lib/mcp-sandbox
      - ./sandboxes:/app/sandboxes
    environment:
      - MCP_SERVER_HOST=0.0.0.0
      - MCP_SERVER_PORT=8080
      - MCP_SERVER_DEBUG=false
      - DOCKER_HOST=unix:///var/run/docker.sock
      - SANDBOX_DATA_DIR=/var/lib/mcp-sandbox
      - SANDBOX_LOG_LEVEL=info
    restart: unless-stopped
    networks:
      - mcp-network

  prometheus:
    image: prom/prometheus:latest
    container_name: prometheus
    ports:
      - "9091:9090"
    volumes:
      - ./monitoring/prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus-data:/prometheus
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--web.console.libraries=/etc/prometheus/console_libraries'
      - '--web.console.templates=/etc/prometheus/consoles'
      - '--storage.tsdb.retention.time=200h'
      - '--web.enable-lifecycle'
    restart: unless-stopped
    networks:
      - mcp-network

  grafana:
    image: grafana/grafana:latest
    container_name: grafana
    ports:
      - "3000:3000"
    volumes:
      - grafana-data:/var/lib/grafana
      - ./monitoring/grafana/dashboards:/etc/grafana/provisioning/dashboards
      - ./monitoring/grafana/datasources:/etc/grafana/provisioning/datasources
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin
    restart: unless-stopped
    networks:
      - mcp-network

volumes:
  mcp-data:
  prometheus-data:
  grafana-data:

networks:
  mcp-network:
    driver: bridge
```

#### Step 2: Create Prometheus Configuration

Create `monitoring/prometheus.yml`:

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

rule_files:
  # - "first_rules.yml"
  # - "second_rules.yml"

scrape_configs:
  - job_name: 'mcp-server'
    static_configs:
      - targets: ['mcp-server:9090']
    scrape_interval: 5s
    metrics_path: /metrics
```

#### Step 3: Start the Services

```bash
# Start all services
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f mcp-server
```

### 2. Kubernetes Deployment

For production deployments, Kubernetes is recommended.

#### Step 1: Create Namespace

```yaml
# namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: mcp-sandbox
```

#### Step 2: Create ConfigMap

```yaml
# configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: mcp-server-config
  namespace: mcp-sandbox
data:
  config.yaml: |
    server:
      host: "0.0.0.0"
      port: 8080
      debug: false
    
    docker:
      host: "unix:///var/run/docker.sock"
      api_version: "1.41"
    
    sandbox:
      work_dir: "/tmp/mcp-sandbox"
      data_dir: "/var/lib/mcp-sandbox"
      log_level: "info"
    
    logging:
      level: "info"
      format: "json"
      output: "stdout"
    
    metrics:
      enabled: true
      port: 9090
      path: "/metrics"
```

#### Step 3: Create Deployment

```yaml
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: mcp-server
  namespace: mcp-sandbox
  labels:
    app: mcp-server
spec:
  replicas: 3
  selector:
    matchLabels:
      app: mcp-server
  template:
    metadata:
      labels:
        app: mcp-server
    spec:
      containers:
      - name: mcp-server
        image: mcp-sandbox-server:latest
        ports:
        - containerPort: 8080
          name: http
        - containerPort: 9090
          name: metrics
        volumeMounts:
        - name: docker-sock
          mountPath: /var/run/docker.sock
        - name: data
          mountPath: /var/lib/mcp-sandbox
        - name: config
          mountPath: /app/config
        - name: sandboxes
          mountPath: /app/sandboxes
        env:
        - name: MCP_SERVER_HOST
          value: "0.0.0.0"
        - name: MCP_SERVER_PORT
          value: "8080"
        - name: DOCKER_HOST
          value: "unix:///var/run/docker.sock"
        - name: SANDBOX_DATA_DIR
          value: "/var/lib/mcp-sandbox"
        - name: SANDBOX_CONFIG_FILE
          value: "/app/config/config.yaml"
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
      volumes:
      - name: docker-sock
        hostPath:
          path: /var/run/docker.sock
      - name: data
        persistentVolumeClaim:
          claimName: mcp-data-pvc
      - name: config
        configMap:
          name: mcp-server-config
      - name: sandboxes
        persistentVolumeClaim:
          claimName: mcp-sandboxes-pvc
```

#### Step 4: Create Service

```yaml
# service.yaml
apiVersion: v1
kind: Service
metadata:
  name: mcp-server-service
  namespace: mcp-sandbox
  labels:
    app: mcp-server
spec:
  selector:
    app: mcp-server
  ports:
  - name: http
    port: 8080
    targetPort: 8080
  - name: metrics
    port: 9090
    targetPort: 9090
  type: LoadBalancer
```

#### Step 5: Create Persistent Volume Claims

```yaml
# pvc.yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: mcp-data-pvc
  namespace: mcp-sandbox
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi

---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: mcp-sandboxes-pvc
  namespace: mcp-sandbox
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 5Gi
```

#### Step 6: Deploy to Kubernetes

```bash
# Apply all configurations
kubectl apply -f namespace.yaml
kubectl apply -f configmap.yaml
kubectl apply -f pvc.yaml
kubectl apply -f deployment.yaml
kubectl apply -f service.yaml

# Check deployment status
kubectl get pods -n mcp-sandbox
kubectl get services -n mcp-sandbox

# View logs
kubectl logs -f deployment/mcp-server -n mcp-sandbox
```

### 3. Systemd Service (Linux)

For bare-metal or VM deployments, you can use systemd.

#### Step 1: Create User

```bash
sudo useradd -r -s /bin/false mcp-server
sudo mkdir -p /opt/mcp-server
sudo chown mcp-server:mcp-server /opt/mcp-server
```

#### Step 2: Install Binary

```bash
# Copy binary to installation directory
sudo cp bin/mcp-server /opt/mcp-server/
sudo chmod +x /opt/mcp-server/mcp-server

# Create directories
sudo mkdir -p /opt/mcp-server/sandboxes
sudo mkdir -p /var/lib/mcp-sandbox
sudo mkdir -p /var/log/mcp-server
sudo chown -R mcp-server:mcp-server /opt/mcp-server
sudo chown -R mcp-server:mcp-server /var/lib/mcp-sandbox
sudo chown -R mcp-server:mcp-server /var/log/mcp-server
```

#### Step 3: Create Configuration

```bash
sudo tee /opt/mcp-server/config.yaml > /dev/null <<EOF
server:
  host: "0.0.0.0"
  port: 8080
  debug: false

docker:
  host: "unix:///var/run/docker.sock"
  api_version: "1.41"

sandbox:
  work_dir: "/tmp/mcp-sandbox"
  data_dir: "/var/lib/mcp-sandbox"
  log_level: "info"

logging:
  level: "info"
  format: "json"
  output: "/var/log/mcp-server/server.log"
  rotation:
    max_size: "100MB"
    max_age: "7d"
    max_backups: 5

metrics:
  enabled: true
  port: 9090
  path: "/metrics"
EOF
```

#### Step 4: Create Systemd Service

```bash
sudo tee /etc/systemd/system/mcp-server.service > /dev/null <<EOF
[Unit]
Description=MCP Docker Sandbox Server
After=docker.service
Requires=docker.service

[Service]
Type=simple
User=mcp-server
Group=mcp-server
WorkingDirectory=/opt/mcp-server
ExecStart=/opt/mcp-server/mcp-server -config /opt/mcp-server/config.yaml
Restart=always
RestartSec=5
LimitNOFILE=65536

# Security settings
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/mcp-sandbox /var/log/mcp-server /opt/mcp-server/sandboxes

[Install]
WantedBy=multi-user.target
EOF
```

#### Step 5: Start Service

```bash
# Reload systemd
sudo systemctl daemon-reload

# Enable service
sudo systemctl enable mcp-server

# Start service
sudo systemctl start mcp-server

# Check status
sudo systemctl status mcp-server

# View logs
sudo journalctl -u mcp-server -f
```

## Configuration

### Environment Variables

The server can be configured using environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `MCP_SERVER_HOST` | Server host address | `0.0.0.0` |
| `MCP_SERVER_PORT` | Server port | `8080` |
| `MCP_SERVER_DEBUG` | Enable debug mode | `false` |
| `DOCKER_HOST` | Docker daemon host | `unix:///var/run/docker.sock` |
| `DOCKER_API_VERSION` | Docker API version | `1.41` |
| `SANDBOX_WORK_DIR` | Working directory | `/tmp/mcp-sandbox` |
| `SANDBOX_DATA_DIR` | Data directory | `/var/lib/mcp-sandbox` |
| `SANDBOX_LOG_LEVEL` | Log level | `info` |
| `SANDBOX_CONFIG_FILE` | Configuration file path | |

### Configuration File

For more complex configurations, use a YAML configuration file:

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  debug: false

docker:
  host: "unix:///var/run/docker.sock"
  api_version: "1.41"

sandbox:
  work_dir: "/tmp/mcp-sandbox"
  data_dir: "/var/lib/mcp-sandbox"
  log_level: "info"

logging:
  level: "info"
  format: "json"
  output: "stdout"
  rotation:
    max_size: "100MB"
    max_age: "7d"
    max_backups: 5

metrics:
  enabled: true
  port: 9090
  path: "/metrics"

security:
  enable_authentication: true
  jwt_secret: "your-secret-key"
  jwt_expiry: 3600

resource_limits:
  default_cpu_shares: 512
  default_memory: "512m"
  default_memory_swap: "1g"
  default_pids_limit: 100
```

## Monitoring

### Prometheus Metrics

The server exposes metrics at `/metrics` endpoint. Key metrics include:

- `mcp_server_requests_total` - Total requests
- `mcp_server_request_duration_seconds` - Request duration
- `mcp_docker_containers_total` - Container count
- `mcp_docker_container_cpu_usage` - CPU usage
- `mcp_docker_container_memory_usage` - Memory usage
- `mcp_sessions_total` - Session count
- `mcp_executions_total` - Execution count

### Health Checks

The server provides health check endpoints:

- `/health` - Liveness probe
- `/ready` - Readiness probe
- `/metrics` - Metrics endpoint

### Log Management

Configure log rotation based on your deployment method:

#### Docker Compose

```yaml
logging:
  driver: "json-file"
  options:
    max-size: "100m"
    max-file: "5"
```

#### Systemd

Create logrotate configuration:

```bash
sudo tee /etc/logrotate.d/mcp-server > /dev/null <<EOF
/var/log/mcp-server/*.log {
    daily
    missingok
    rotate 7
    compress
    delaycompress
    notifempty
    create 0640 mcp-server mcp-server
}
EOF
```

## Security Considerations

### Network Security

1. **Firewall Configuration**: Only expose necessary ports
2. **TLS/SSL**: Use HTTPS in production
3. **Network Policies**: Restrict network access in Kubernetes

### Container Security

1. **Resource Limits**: Set appropriate resource limits
2. **User Mapping**: Run containers as non-root users
3. **Read-only Filesystems**: Use read-only filesystems where possible

### API Security

1. **Authentication**: Enable JWT authentication
2. **Rate Limiting**: Implement rate limiting
3. **Input Validation**: Validate all inputs
4. **Audit Logging**: Enable audit logging

## Scaling

### Horizontal Scaling

For Kubernetes deployments, increase the replica count:

```yaml
replicas: 5
```

### Load Balancing

Use a load balancer to distribute traffic across multiple instances:

```yaml
# Kubernetes Service
spec:
  type: LoadBalancer
```

### Database Scaling

For stateful components, consider using external databases:

```yaml
# Example with external database
environment:
  - DATABASE_URL=postgres://user:pass@db:5432/mcp
```

## Backup and Recovery

### Data Backup

Backup the data directory:

```bash
# For Docker Compose
docker run --rm -v mcp-data:/data -v $(pwd):/backup alpine tar czf /backup/mcp-data-backup-$(date +%Y%m%d).tar.gz -C /data .

# For Kubernetes
kubectl exec -n mcp-sandbox deployment/mcp-server -- tar czf - /var/lib/mcp-sandbox | gzip > mcp-data-backup-$(date +%Y%m%d).tar.gz
```

### Configuration Backup

Backup configuration files:

```bash
# For Docker Compose
cp -r sandboxes sandboxes-backup-$(date +%Y%m%d)

# For Kubernetes
kubectl get configmap mcp-server-config -n mcp-sandbox -o yaml > config-backup-$(date +%Y%m%d).yaml
```

### Recovery

Restore from backup:

```bash
# For Docker Compose
docker run --rm -v mcp-data:/data -v $(pwd):/backup alpine tar xzf /backup/mcp-data-backup-20230101.tar.gz -C /data

# For Kubernetes
kubectl exec -n mcp-sandbox deployment/mcp-server -- tar xzf - -C /var/lib/mcp-sandbox < mcp-data-backup-20230101.tar.gz
```

## Troubleshooting

### Common Issues

1. **Container Creation Fails**
   - Check Docker daemon status
   - Verify Docker image availability
   - Check resource limits

2. **Permission Denied**
   - Verify Docker socket permissions
   - Check user permissions
   - Verify volume mount permissions

3. **High Resource Usage**
   - Monitor resource usage
   - Adjust resource limits
   - Check for runaway containers

### Debug Commands

```bash
# Check Docker status
docker info

# View running containers
docker ps

# Check server logs
docker logs mcp-server

# Check resource usage
docker stats

# Test API endpoint
curl http://localhost:8080/health
```

### Performance Tuning

1. **Adjust Resource Limits**: Tune based on workload
2. **Optimize Docker Images**: Use smaller base images
3. **Enable Caching**: Cache Docker images and layers
4. **Monitor Metrics**: Use Prometheus and Grafana

## Support

For deployment issues:

1. Check the logs for error messages
2. Verify all prerequisites are met
3. Consult the troubleshooting section
4. Check GitHub issues for known problems
5. Create a new issue with deployment details