import { useCallback, useState } from "react";
import { useServiceWorker } from "./useServiceWorker.js";

const env = import.meta.env;
const keyBytes = (key) => {
  const padded = key + "=".repeat((4 - (key.length % 4)) % 4);
  return Uint8Array.from(atob(padded.replace(/-/g, "+").replace(/_/g, "/")), (c) => c.charCodeAt(0));
};

export default function App() {
  const [api, setApi] = useState(
    env.VITE_API_BASE_URL ||
      (import.meta.env.PROD ? "https://backend-kappa-livid-69.vercel.app" : "http://localhost:8080"),
  );
  const [vapid, setVapid] = useState(env.VITE_VAPID_PUBLIC_KEY || "");
  const [logs, setLogs] = useState([]);
  const [busy, setBusy] = useState(false);
  const [title, setTitle] = useState("Test Notification");
  const [body, setBody] = useState("Hello from Go Web Push!");
  const [url, setUrl] = useState("/");
  const log = useCallback((message) => {
    setLogs((old) => [`${new Date().toLocaleTimeString()}  ${message}`, ...old].slice(0, 100));
  }, []);
  const {
    supported,
    registration: reg,
    subscription: sub,
    setSubscription: setSub,
    state: sw,
  } = useServiceWorker(log);

  async function call(path, options) {
    const response = await fetch(`${api.trim().replace(/\/$/, "")}${path}`, options);
    log(`HTTP ${response.status} ${options.method} ${path}`);
    if (!response.ok) throw new Error(`Backend returned HTTP ${response.status}`);
    return response;
  }
  async function act(fn) {
    setBusy(true);
    try {
      await fn();
    } catch (e) {
      log(`Error: ${e.message}`);
    } finally {
      setBusy(false);
    }
  }

  const requestNotificationPermission = () =>
    act(async () => {
      if (!("Notification" in window)) {
        throw new Error("This browser does not support notifications.");
      }

      const permission = await Notification.requestPermission();
      log(`Notification permission: ${permission}`);
    });

  const subscribe = () =>
    act(async () => {
      if (!reg || !vapid.trim()) throw new Error("Service Worker not ready or VAPID key missing.");
      let p = Notification.permission;
      if (p === "default") p = await Notification.requestPermission();
      log(`Notification permission: ${p}`);
      if (p !== "granted") throw new Error(`Permission ${p}`);
      const current = await reg.pushManager.getSubscription();
      const next =
        current ||
        (await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: keyBytes(vapid.trim()) }));
      setSub(next);
      log("Push subscription active.");
      await call("/api/v1/subscription", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(next),
      });
    });
  const unsubscribe = () =>
    act(async () => {
      const current = sub || (await reg?.pushManager.getSubscription());
      if (!current) throw new Error("No active subscription.");
      await current.unsubscribe();
      setSub(null);
      log("Browser subscription removed.");
      await call("/api/v1/subscription", {
        method: "DELETE",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ endpoint: current.endpoint }),
      });
    });
  const send = () =>
    act(async () => {
      const current = sub || (await reg?.pushManager.getSubscription());
      if (!current) throw new Error("Subscribe first.");
      await call("/api/v1/notification/send", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          subscription: current.toJSON(),
          payload: {
            title,
            body,
            url,
            icon: `${window.location.origin}/push-icon.svg`,
            badge: `${window.location.origin}/push-badge.svg`,
          },
        }),
      });
      log("Test push requested.");
    });
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(JSON.stringify(sub.toJSON(), null, 2));
      log("Subscription copied.");
    } catch (e) {
      log(`Copy error: ${e.message}`);
    }
  };

  return (
    <main>
      <header>
        <h1>Web Push Test Dashboard</h1>
        <p>Manage a browser subscription and send a test notification.</p>
      </header>
      <section>
        <h2>Status</h2>
        <div className="grid">
          <Status name="Browser support" value={supported ? "supported" : "unsupported"} />
          <Status name="Service Worker" value={sw} />
          <Status
            name="Notification permission"
            value={"Notification" in window ? Notification.permission : "unsupported"}
          />
          <Status name="Push subscription" value={sub ? "active" : "inactive"} />
        </div>
      </section>
      <section>
        <h2>Configuration</h2>
        <label>
          Backend Base URL
          <input value={api} onChange={(e) => setApi(e.target.value)} />
        </label>
        <label>
          VAPID Public Key
          <input value={vapid} onChange={(e) => setVapid(e.target.value)} />
        </label>
      </section>
      <section>
        <h2>Subscription</h2>
        <button
          className="secondary"
          disabled={busy || !("Notification" in window) || Notification.permission !== "default"}
          onClick={requestNotificationPermission}
        >
          Request Notification Permission
        </button>
        {" "}
        <button disabled={busy || !reg} onClick={subscribe}>
          Subscribe
        </button>{" "}
        <button className="secondary" disabled={busy || !sub} onClick={unsubscribe}>
          Unsubscribe
        </button>
        {sub && (
          <>
            <div className="row">
              <h3>Subscription JSON</h3>
              <button className="secondary" onClick={copy}>
                Copy
              </button>
            </div>
            <pre>{JSON.stringify(sub.toJSON(), null, 2)}</pre>
          </>
        )}
      </section>
      <section>
        <h2>Test Trigger</h2>
        <label>
          Title
          <input value={title} onChange={(e) => setTitle(e.target.value)} />
        </label>
        <label>
          Body
          <textarea rows="3" value={body} onChange={(e) => setBody(e.target.value)} />
        </label>
        <label>
          Target URL
          <input value={url} onChange={(e) => setUrl(e.target.value)} />
        </label>
        <button disabled={busy} onClick={send}>
          Send Test Push
        </button>
      </section>
      <section>
        <div className="row">
          <h2>Debug Log</h2>
          <button className="secondary" onClick={() => setLogs([])}>
            Clear
          </button>
        </div>
        <div className="logs">
          {logs.map((line, i) => (
            <div key={i}>{line}</div>
          ))}
        </div>
      </section>
    </main>
  );
}
function Status({ name, value }) {
  return (
    <div className="status">
      <span>{name}</span>
      <strong>{value}</strong>
    </div>
  );
}
