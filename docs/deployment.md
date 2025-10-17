# Deployment Guide

## Overview

This guide covers various deployment strategies for the KBTG Backend API, from local development to production environments.

## Deployment Options

### 1. Local Development
- Direct Go execution
- Docker containers
- Docker Compose

### 2. Production Deployment
- Docker containers
- Kubernetes
- Cloud platforms (AWS, GCP, Azure)
- Traditional servers

## Local Development Deployment

### Direct Go Execution

#### Prerequisites
- Go 1.21+
- SQLite

#### Steps
```bash
# Clone repository
git clone <repository-url>
cd backend

# Install dependencies
go mod tidy

# Run application
go run server.go

# Or build and run
go build -o kbtg-backend server.go
./kbtg-backend
```

#### Environment Variables
```bash
export PORT=3000
export DB_PATH=users.db
export LOG_LEVEL=debug
go run server.go
```

### Docker Development

#### Dockerfile
```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o main server.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates sqlite
WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/result.yaml .

EXPOSE 3000

CMD ["./main"]
```

#### Build and Run
```bash
# Build image
docker build -t kbtg-backend:dev .

# Run container
docker run -p 3000:3000 \
  -e PORT=3000 \
  -e DB_PATH=/data/users.db \
  -v $(pwd)/data:/data \
  kbtg-backend:dev
```

### Docker Compose Development

#### docker-compose.yml
```yaml
version: '3.8'

services:
  api:
    build: .
    ports:
      - "3000:3000"
    environment:
      - PORT=3000
      - DB_PATH=/data/users.db
      - LOG_LEVEL=debug
    volumes:
      - ./data:/data
      - .:/app
    depends_on:
      - db

  db:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: kbtg_backend
      POSTGRES_USER: kbtg
      POSTGRES_PASSWORD: password
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

  adminer:
    image: adminer
    ports:
      - "8080:8080"
    depends_on:
      - db

volumes:
  postgres_data:
```

#### Development Commands
```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f api

# Stop services
docker-compose down

# Rebuild and restart
docker-compose up --build -d
```

## Production Deployment

### Production Dockerfile

```dockerfile
# Multi-stage build for optimized production image
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git gcc musl-dev sqlite-dev

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build application
RUN CGO_ENABLED=1 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags '-extldflags "-static"' \
    -o main server.go

# Production stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates sqlite tzdata && \
    addgroup -g 1001 app && \
    adduser -D -s /bin/sh -u 1001 -G app app

WORKDIR /app

# Copy binary and configs
COPY --from=builder --chown=app:app /app/main .
COPY --from=builder --chown=app:app /app/result.yaml .

# Create data directory
RUN mkdir -p /app/data && chown app:app /app/data

# Switch to non-root user
USER app

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:${PORT:-3000}/health || exit 1

EXPOSE 3000

CMD ["./main"]
```

### Production docker-compose.yml

```yaml
version: '3.8'

services:
  api:
    build: 
      context: .
      dockerfile: Dockerfile
    ports:
      - "3000:3000"
    environment:
      - PORT=3000
      - DB_HOST=db
      - DB_PORT=5432
      - DB_NAME=kbtg_backend
      - DB_USER=kbtg
      - DB_PASSWORD_FILE=/run/secrets/db_password
      - LOG_LEVEL=info
    secrets:
      - db_password
    volumes:
      - ./data:/app/data
    depends_on:
      db:
        condition: service_healthy
    restart: unless-stopped
    deploy:
      resources:
        limits:
          memory: 512M
          cpus: '0.5'
        reservations:
          memory: 256M
          cpus: '0.25'

  db:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: kbtg_backend
      POSTGRES_USER: kbtg
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    secrets:
      - db_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U kbtg -d kbtg_backend"]
      interval: 10s
      timeout: 5s
      retries: 5
    restart: unless-stopped
    deploy:
      resources:
        limits:
          memory: 1G
          cpus: '1'

  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
      - ./ssl:/etc/nginx/ssl
    depends_on:
      - api
    restart: unless-stopped

secrets:
  db_password:
    file: ./secrets/db_password.txt

volumes:
  postgres_data:
    driver: local
```

### Kubernetes Deployment

#### namespace.yaml
```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: kbtg-backend
```

#### deployment.yaml
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: kbtg-backend-api
  namespace: kbtg-backend
  labels:
    app: kbtg-backend-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: kbtg-backend-api
  template:
    metadata:
      labels:
        app: kbtg-backend-api
    spec:
      containers:
      - name: api
        image: kbtg-backend:latest
        ports:
        - containerPort: 3000
        env:
        - name: PORT
          value: "3000"
        - name: DB_HOST
          value: "postgres-service"
        - name: DB_PORT
          value: "5432"
        - name: DB_NAME
          value: "kbtg_backend"
        - name: DB_USER
          valueFrom:
            secretKeyRef:
              name: db-secrets
              key: username
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: db-secrets
              key: password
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
            port: 3000
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 3000
          initialDelaySeconds: 5
          periodSeconds: 5
```

#### service.yaml
```yaml
apiVersion: v1
kind: Service
metadata:
  name: kbtg-backend-service
  namespace: kbtg-backend
spec:
  selector:
    app: kbtg-backend-api
  ports:
  - protocol: TCP
    port: 80
    targetPort: 3000
  type: LoadBalancer
```

#### ingress.yaml
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: kbtg-backend-ingress
  namespace: kbtg-backend
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
    cert-manager.io/cluster-issuer: "letsencrypt-prod"
spec:
  tls:
  - hosts:
    - api.kbtg.tech
    secretName: kbtg-backend-tls
  rules:
  - host: api.kbtg.tech
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: kbtg-backend-service
            port:
              number: 80
```

#### Deploy to Kubernetes
```bash
# Apply configurations
kubectl apply -f namespace.yaml
kubectl apply -f deployment.yaml
kubectl apply -f service.yaml
kubectl apply -f ingress.yaml

# Check deployment
kubectl get pods -n kbtg-backend
kubectl get services -n kbtg-backend

# View logs
kubectl logs -f deployment/kbtg-backend-api -n kbtg-backend
```

## Cloud Platform Deployment

### AWS ECS Deployment

#### Task Definition
```json
{
  "family": "kbtg-backend",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "256",
  "memory": "512",
  "executionRoleArn": "arn:aws:iam::account:role/ecsTaskExecutionRole",
  "taskRoleArn": "arn:aws:iam::account:role/ecsTaskRole",
  "containerDefinitions": [
    {
      "name": "kbtg-backend-api",
      "image": "your-ecr-repo/kbtg-backend:latest",
      "portMappings": [
        {
          "containerPort": 3000,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {
          "name": "PORT",
          "value": "3000"
        }
      ],
      "secrets": [
        {
          "name": "DB_PASSWORD",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:db-password"
        }
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/kbtg-backend",
          "awslogs-region": "us-west-2",
          "awslogs-stream-prefix": "ecs"
        }
      },
      "healthCheck": {
        "command": ["CMD-SHELL", "wget --no-verbose --tries=1 --spider http://localhost:3000/health || exit 1"],
        "interval": 30,
        "timeout": 5,
        "retries": 3,
        "startPeriod": 60
      }
    }
  ]
}
```

### Google Cloud Run

#### Deploy to Cloud Run
```bash
# Build and push to Container Registry
gcloud builds submit --tag gcr.io/PROJECT_ID/kbtg-backend

# Deploy to Cloud Run
gcloud run deploy kbtg-backend \
  --image gcr.io/PROJECT_ID/kbtg-backend \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars PORT=8080,LOG_LEVEL=info \
  --memory 512Mi \
  --cpu 1 \
  --max-instances 10
```

#### cloud-run.yaml
```yaml
apiVersion: serving.knative.dev/v1
kind: Service
metadata:
  name: kbtg-backend
  annotations:
    run.googleapis.com/ingress: all
spec:
  template:
    metadata:
      annotations:
        autoscaling.knative.dev/maxScale: "10"
        run.googleapis.com/memory: "512Mi"
        run.googleapis.com/cpu: "1"
    spec:
      containerConcurrency: 100
      containers:
      - image: gcr.io/PROJECT_ID/kbtg-backend
        ports:
        - containerPort: 8080
        env:
        - name: PORT
          value: "8080"
        - name: LOG_LEVEL
          value: "info"
        resources:
          limits:
            cpu: "1"
            memory: "512Mi"
```

## Environment Configuration

### Production Environment Variables

```bash
# Application
PORT=3000
LOG_LEVEL=info
ENVIRONMENT=production

# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=kbtg_backend
DB_USER=kbtg
DB_PASSWORD=secure_password
DB_SSL_MODE=require

# Security
JWT_SECRET=your-jwt-secret
API_KEY=your-api-key
CORS_ORIGINS=https://app.kbtg.tech,https://admin.kbtg.tech

# External Services
REDIS_URL=redis://localhost:6379
ELASTICSEARCH_URL=http://localhost:9200

# Monitoring
DATADOG_API_KEY=your-datadog-key
NEW_RELIC_LICENSE_KEY=your-newrelic-key
```

### Configuration Management

#### config.go
```go
package config

import (
    "os"
    "strconv"
)

type Config struct {
    Port        int    `json:"port"`
    DBHost      string `json:"db_host"`
    DBPort      int    `json:"db_port"`
    DBName      string `json:"db_name"`
    DBUser      string `json:"db_user"`
    DBPassword  string `json:"db_password"`
    LogLevel    string `json:"log_level"`
    Environment string `json:"environment"`
}

func Load() *Config {
    return &Config{
        Port:        getEnvAsInt("PORT", 3000),
        DBHost:      getEnv("DB_HOST", "localhost"),
        DBPort:      getEnvAsInt("DB_PORT", 5432),
        DBName:      getEnv("DB_NAME", "kbtg_backend"),
        DBUser:      getEnv("DB_USER", "kbtg"),
        DBPassword:  getEnv("DB_PASSWORD", ""),
        LogLevel:    getEnv("LOG_LEVEL", "info"),
        Environment: getEnv("ENVIRONMENT", "development"),
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
    if value := os.Getenv(key); value != "" {
        if intValue, err := strconv.Atoi(value); err == nil {
            return intValue
        }
    }
    return defaultValue
}
```

## Security Considerations

### HTTPS/TLS Configuration

#### nginx.conf
```nginx
server {
    listen 80;
    server_name api.kbtg.tech;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name api.kbtg.tech;

    ssl_certificate /etc/nginx/ssl/cert.pem;
    ssl_certificate_key /etc/nginx/ssl/key.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512;
    ssl_prefer_server_ciphers off;

    location / {
        proxy_pass http://api:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### Secrets Management

#### Using Docker Secrets
```yaml
# In docker-compose.yml
secrets:
  db_password:
    external: true
  jwt_secret:
    external: true

# Create secrets
echo "my_db_password" | docker secret create db_password -
echo "my_jwt_secret" | docker secret create jwt_secret -
```

#### Using Kubernetes Secrets
```bash
# Create secret
kubectl create secret generic db-secrets \
  --from-literal=username=kbtg \
  --from-literal=password=secure_password \
  -n kbtg-backend
```

## Monitoring and Logging

### Health Check Endpoints

```go
// Add to router
func setupHealthChecks(app *fiber.App) {
    app.Get("/health", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{
            "status": "healthy",
            "timestamp": time.Now(),
            "version": "1.0.0",
        })
    })
    
    app.Get("/ready", func(c *fiber.Ctx) error {
        // Check database connection
        if err := db.DB.Ping(); err != nil {
            return c.Status(503).JSON(fiber.Map{
                "status": "not ready",
                "error": "database connection failed",
            })
        }
        
        return c.JSON(fiber.Map{
            "status": "ready",
        })
    })
}
```

### Logging Configuration

```go
package logger

import (
    "os"
    "github.com/sirupsen/logrus"
)

func Setup() *logrus.Logger {
    log := logrus.New()
    
    // Set output format
    if os.Getenv("ENVIRONMENT") == "production" {
        log.SetFormatter(&logrus.JSONFormatter{})
    } else {
        log.SetFormatter(&logrus.TextFormatter{
            FullTimestamp: true,
        })
    }
    
    // Set log level
    level, _ := logrus.ParseLevel(os.Getenv("LOG_LEVEL"))
    log.SetLevel(level)
    
    return log
}
```

### Prometheus Metrics

```go
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    httpRequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "endpoint", "status_code"},
    )
    
    httpRequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "http_request_duration_seconds",
            Help: "HTTP request duration in seconds",
        },
        []string{"method", "endpoint"},
    )
)

func RecordHTTPRequest(method, endpoint, statusCode string, duration float64) {
    httpRequestsTotal.WithLabelValues(method, endpoint, statusCode).Inc()
    httpRequestDuration.WithLabelValues(method, endpoint).Observe(duration)
}
```

## Performance Optimization

### Database Optimization

```go
// Connection pooling
func setupDatabase() *gorm.DB {
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        panic("failed to connect database")
    }
    
    sqlDB, _ := db.DB()
    sqlDB.SetMaxIdleConns(10)
    sqlDB.SetMaxOpenConns(100)
    sqlDB.SetConnMaxLifetime(time.Hour)
    
    return db
}
```

### Caching Strategy

```go
package cache

import (
    "encoding/json"
    "time"
    "github.com/go-redis/redis/v8"
)

type RedisCache struct {
    client *redis.Client
}

func (r *RedisCache) Set(key string, value interface{}, expiration time.Duration) error {
    data, _ := json.Marshal(value)
    return r.client.Set(ctx, key, data, expiration).Err()
}

func (r *RedisCache) Get(key string, dest interface{}) error {
    data, err := r.client.Get(ctx, key).Result()
    if err != nil {
        return err
    }
    return json.Unmarshal([]byte(data), dest)
}
```

## Backup and Recovery

### Database Backup

```bash
#!/bin/bash
# backup.sh

DB_NAME="kbtg_backend"
DB_USER="kbtg"
BACKUP_DIR="/backups"
DATE=$(date +%Y%m%d_%H%M%S)

# Create backup
pg_dump -h $DB_HOST -U $DB_USER -d $DB_NAME > $BACKUP_DIR/backup_$DATE.sql

# Compress backup
gzip $BACKUP_DIR/backup_$DATE.sql

# Clean old backups (keep last 7 days)
find $BACKUP_DIR -name "backup_*.sql.gz" -mtime +7 -delete
```

### Automated Backup with Cron

```bash
# Add to crontab
0 2 * * * /scripts/backup.sh
```

## Troubleshooting

### Common Issues

#### Port Already in Use
```bash
# Find process using port
lsof -i :3000
# Kill process
kill -9 <PID>
```

#### Database Connection Issues
```bash
# Check database status
docker-compose exec db pg_isready -U kbtg -d kbtg_backend

# View database logs
docker-compose logs db
```

#### Memory Issues
```bash
# Check memory usage
docker stats

# Increase memory limits in docker-compose.yml
deploy:
  resources:
    limits:
      memory: 1G
```

### Log Analysis

```bash
# View application logs
docker-compose logs -f api

# Search for errors
docker-compose logs api | grep ERROR

# Follow logs with filter
docker-compose logs -f api | grep -E "(ERROR|WARN)"
```

## Scaling Considerations

### Horizontal Scaling
- Load balancing with nginx or cloud load balancers
- Database read replicas
- Session state externalization (Redis)
- Stateless application design

### Vertical Scaling
- Increase CPU and memory resources
- Optimize database queries
- Implement caching strategies
- Connection pooling optimization

### Auto-scaling
- Kubernetes HPA (Horizontal Pod Autoscaler)
- Cloud platform auto-scaling groups
- Container orchestration scaling policies

This deployment guide provides comprehensive coverage of deployment strategies from development to production environments, ensuring robust, scalable, and secure deployments of the KBTG Backend API.