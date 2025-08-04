#!/bin/bash

# Quick deployment script for InfraDoc

set -e

echo "Starting InfraDoc deployment..."

# Build and start services
cd docker
docker-compose build
docker-compose up -d

echo ""
echo "InfraDoc is starting up..."
echo "Access the application at:"
echo "  Web Interface: http://localhost"
echo "  API Endpoint:  http://localhost:8080"
echo ""
echo "To view logs: docker-compose -f docker/docker-compose.yml logs -f"
