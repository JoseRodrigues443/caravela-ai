# Port Change: 8080 → 8765

## Summary

The default API server port has been changed from **8080** to **8765** to avoid conflicts with commonly used services.

## Why the Change?

Port **8080** is commonly used by:
- Docker containers
- Apache Tomcat
- Jenkins
- Many development servers
- HTTP proxy services

Port **8765** was chosen because:
- ✅ Rarely used by common services
- ✅ Easy to remember (consecutive digits: 8-7-6-5)
- ✅ In the registered user port range (1024-49151)
- ✅ No known conflicts with standard services

## What Changed?

### Code Changes
- ✅ `src/cmd/serve.go` - Default port changed to 8765
- ✅ `src/ui/src/config.ts` - Frontend config updated
- ✅ `src/ui/src/api/client.ts` - API client updated
- ✅ `scripts/test-api.sh` - Test script updated
- ✅ `Makefile` - Build targets updated

### Documentation Updates
- ✅ `docs/API.md` - All curl examples updated
- ✅ `docs/CURL_EXAMPLES.md` - All examples updated
- ✅ `docs/QUICKSTART.md` - Port references updated
- ✅ `docs/MAKEFILE_USAGE.md` - Examples updated
- ✅ `docs/SETUP_COMPLETE.md` - Port references updated
- ✅ `docs/REST_API_IMPLEMENTATION.md` - Architecture diagrams updated

## How to Use

### Using Default Port (8765)
```bash
# Start server
make serve
# or
./caravela serve

# Test API
curl http://localhost:8765/api/health
```

### Using Custom Port
```bash
# Start on different port
./caravela serve --port 3000

# Update frontend config
export VITE_API_BASE_URL=http://localhost:3000
cd src/ui && npm run tauri dev

# Or update in test script
API_BASE_URL=http://localhost:3000 ./scripts/test-api.sh
```

### Environment Variables
```bash
# For frontend
VITE_API_BASE_URL=http://localhost:8765

# For test script
API_BASE_URL=http://localhost:8765
```

## Migration Guide

If you have existing code or scripts using port 8080:

### Option 1: Update to new port
```bash
# Find all references
grep -r "8080" .

# Replace (example)
sed -i 's/localhost:8080/localhost:8765/g' your-file.js
```

### Option 2: Use custom port
```bash
# Keep using 8080
./caravela serve --port 8080

# Update frontend
export VITE_API_BASE_URL=http://localhost:8080
```

## Quick Test

```bash
# Build and start server
make serve

# In another terminal, test the API
curl http://localhost:8765/api/health
curl http://localhost:8765/api/stats

# Run automated tests
make test-api
```

## Troubleshooting

### Port still in use?
```bash
# Check what's using port 8765
lsof -i :8765

# Kill the process if needed
lsof -ti:8765 | xargs kill -9

# Or use a different port
./caravela serve --port 9000
```

### Frontend can't connect?
```bash
# Check the config
cat src/ui/src/config.ts

# Or set environment variable
export VITE_API_BASE_URL=http://localhost:8765
cd src/ui && npm run tauri dev
```

### Tests failing?
```bash
# Check server is running
curl http://localhost:8765/api/health

# Or specify custom port
API_BASE_URL=http://localhost:8765 ./scripts/test-api.sh
```

## See Also

- [API Documentation](docs/API.md) - Complete API reference with new port
- [Quick Start Guide](docs/QUICKSTART.md) - Setup instructions
- [Makefile Usage](MAKEFILE_USAGE.md) - Commands reference

