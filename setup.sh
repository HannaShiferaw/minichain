#!/bin/bash

# MiniChain Quick Setup Script
# Run this to set up and start the full application

set -e

echo " MiniChain Startup Script"
echo "============================"

# Check for required tools
check_command() {
    if ! command -v $1 &> /dev/null; then
        echo " $1 is not installed. Please install it first."
        exit 1
    fi
}

echo "Checking prerequisites..."
check_command "go"
check_command "node"
check_command "npm"

echo "All prerequisites found"
echo ""

# Backend setup and run
echo " Setting up backend..."
cd backend
echo "Running: go mod tidy"
go mod tidy
echo " Backend ready"
echo ""

# Frontend setup and run
echo " Setting up frontend..."
cd ../frontend
echo "Running: npm install"
npm install 2>&1 | grep -E "^(added|up to date)" || true
echo "Frontend ready"
echo ""

# Instructions
echo " Setup complete!"
echo ""
echo "To start the application, open two terminals:"
echo ""
echo "Terminal 1 (Backend):"
echo "  cd minichain/backend"
echo "  go run ."
echo ""
echo "Terminal 2 (Frontend):"
echo "  cd minichain/frontend"
echo "  npm run dev"
echo ""
echo "Then visit: http://localhost:3000"
echo ""
