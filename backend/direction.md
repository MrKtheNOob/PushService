Designing the API and data contract before touching keys or dispatch code keeps the service clean, multi-PWA ready, and easy to evolve. Treat the push server as a standalone backend service that owns subscription lifecycle, payload formatting, and push delivery—not business logic.

---

### Phase 1: Design the API & Data Contract

Before writing code, define the boundaries your PWAs and internal apps will call.

* **Identify apps and targets:** If one push service serves multiple PWAs, include an `app_id` (or tenant/project key) on subscriptions and send requests so keys, icons, and target origins stay isolated. Also decide how you address recipients: a direct subscription object for smoke tests, a `user_id` for user-targeted alerts, or a `topic` / broadcast list.
* **Define core endpoints:**
* Public or client-facing config endpoint (optional): returns the public VAPID key so clients do not hardcode it if you rotate keys.
* `POST /v1/subscriptions`: stores or upserts a browser `PushSubscription` (`endpoint`, `p256dh`, `auth`) tied to an `app_id` and optional `user_id`. Use `endpoint` as the natural unique key per app.
* `DELETE /v1/subscriptions`: removes a subscription by `endpoint` (or token/ID) when a user unsubscribes or logs out.
* `POST /v1/notifications/send`: accepts a target selector (`subscription`, `user_id`, or `topic`) plus a normalized notification payload (`title`, `body`, `url`, `icon`, `tag`, `ttl`).


* **Define internal auth and idempotency:** Protect `/v1/notifications/send` with an API key or service-to-service token so external callers cannot spam pushes. Accept an optional `idempotency_key` on send requests so retries from your main app do not trigger duplicate notifications.
* **Design the storage schema:** Store `id`, `app_id`, `user_id` (nullable), `endpoint` (unique), `p256dh_key`, `auth_key`, `user_agent` or platform metadata, `created_at`, `updated_at`, and `last_seen_at`.

---

### Phase 2: Generate & Configure VAPID Keys

Only after the contract is set do you generate credentials and wire configuration.

* **Generate a P-256 key pair once:** Create one public/private key pair per environment (`dev`, `staging`, `prod`) and store them in environment variables or a secret manager—never commit private keys to git.
* **Set VAPID contact metadata:** Configure a `mailto:` or `https://` subscriber identifier that push services can use if something goes wrong with your pushes.
* **Inject config into your service:** Pass config values into your Go service layer rather than reading environment variables deep inside handlers or senders.

---

### Phase 3: Implement Subscription Persistence

Build the ingestion path first so you have real records to test against.

* **Validate incoming payloads:** Check that `endpoint` is a valid HTTPS URL and that both encryption keys (`p256dh` and `auth`) are present and non-empty.
* **Make `POST /v1/subscriptions` idempotent:** Upsert by `endpoint` so re-subscribing or refreshing keys updates existing rows cleanly instead of failing on duplicates or creating stale copies.
* **Handle clean removal:** Make `DELETE /v1/subscriptions` safe to call even if the endpoint was already deleted (`200`/`204` or `404` consistently).

---

### Phase 4: Build the Dispatch Pipeline

Separate accepting a send request from actually talking to external push endpoints.

* **Normalize the outbound payload:** Map your API's notification fields into a consistent JSON structure that your Service Worker expects, keeping payloads compact.
* **Isolate the push sender:** Keep VAPID signing, payload encryption, and HTTP calls to the push service inside a dedicated sender component so HTTP handlers stay thin.
* **Interpret push service status codes:** Treat `201`/`202` (or `2xx`) as accepted, `404` and `410` as expired/unsubscribed endpoints that must be deleted from your database, and `429` or `5xx` as transient failures eligible for retry with backoff.
* **Decouple execution:** Dispatch pushes asynchronously through a worker pool or queue rather than blocking the calling API request until every browser push endpoint responds.

---

### Phase 5: End-to-End Verification & Hardening

Once the full loop works locally, harden it before connecting real PWAs.

* **Test the full loop:** Register a PWA Service Worker, subscribe against `POST /v1/subscriptions`, trigger a message via `POST /v1/notifications/send`, verify the OS notification appears, and test clicking it to open or focus the target URL.
* **Test failure modes:** Simulate an expired/revoked subscription and verify your Go service prunes it automatically; simulate an unreachable or rate-limited endpoint and verify retries do not crash the worker.
* **Add observability:** Log `app_id`, delivery outcome (`sent`, `expired`, `failed`), HTTP status from the push service, and latency (without logging raw subscription secrets or sensitive notification bodies).