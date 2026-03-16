# Shelfer POS - Desktop Point of Sale

Offline-first desktop POS application for Supermarket Shelfer OS.

## Prerequisites

- Go 1.25+
- Node.js 18+
- [Wails v2](https://wails.io/docs/gettingstarted/installation)
- CGO enabled (required for SQLite)
- Backend running on `http://localhost:8080`

## Quick Start

```bash
# Development mode (hot reload)
wails dev

# Build production binary
wails build
```

## Screens

- **Login** - Connect to backend, authenticate
- **POS/Checkout** - Search products, barcode scan, cart, payment, complete sale
- **Sales History** - Recent local sales with item detail
- **Sync Status** - Pending/failed/synced counts, retry button
- **Settings** - Device info, catalog refresh, logout

## Architecture

- **Go backend** - SQLite, repositories, checkout service, sync worker
- **React frontend** - Wails-bound TypeScript UI
- **Offline-first** - All sales saved locally, synced in background
- **Event-based sync** - sale.created, inventory.adjusted, device.heartbeat

## How It Works

1. Cashier logs in → catalog downloaded → products cached locally
2. Checkout: search/scan → add to cart → select payment → complete sale
3. Sale saved to SQLite immediately (no server wait)
4. Background worker sends pending events to cloud every 30 seconds
5. Device heartbeat every 5 minutes

## Demo Login

Backend must be running with seeded data:
- `owner@single-demo.com` / `demo1234`
