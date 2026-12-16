# Push Service MVP

A small Go Web Push API with a React/Vite dashboard for creating browser subscriptions and sending test notifications.

## Requirements

- Go
- Node.js and npm
- VAPID public and private keys

## Run the backend

From `backend/`, create a `.env` file:

```env
VAPID_PUBLIC_KEY=your-public-key
VAPID_PRIVATE_KEY=your-private-key
VAPID_SUBJECT=mailto:you@example.com
```

Then start the API:

```sh
go run .
```

The server listens on `http://localhost:8080` and uses `backend/pushservice.db` for SQLite storage.

## Run the frontend

From `frontend/`:

```sh
cp .env.example .env
npm install
npm run dev
```

Open the Vite URL shown in the terminal. Set `VITE_API_BASE_URL` and `VITE_VAPID_PUBLIC_KEY` in `.env`, or edit them in the dashboard.

## API routes

### `POST /api/v1/subscription`

Stores or updates a browser PushSubscription:

```json
{
  "endpoint": "https://push-service.example/...",
  "keys": {
    "p256dh": "...",
    "auth": "..."
  }
}
```

### `DELETE /api/v1/subscription`

Deletes a stored subscription by endpoint:

```json
{
  "endpoint": "https://push-service.example/..."
}
```

### `POST /api/v1/notification/send`

Sends a test notification to the supplied subscription:

```json
{
  "subscription": {
    "endpoint": "https://push-service.example/...",
    "keys": {
      "p256dh": "...",
      "auth": "..."
    }
  },
  "payload": {
    "title": "Test Notification",
    "body": "Hello from the push service!",
    "url": "/"
  }
}
```

The frontend origin is allowed by the backend CORS middleware for local Vite development (`localhost:5173` and `127.0.0.1:5173`).

## Bruno

Import [`push-service.postman_collection.json`](push-service.postman_collection.json) into Bruno. Set the `endpoint`, `p256dh`, and `auth` collection variables to values from a real browser subscription before sending requests.
