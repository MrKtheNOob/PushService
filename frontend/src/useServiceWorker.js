import { useCallback, useEffect, useState } from "react";

export function useServiceWorker(log) {
  const [registration, setRegistration] = useState(null);
  const [subscription, setSubscription] = useState(null);
  const [state, setState] = useState("checking");
  const supported = "serviceWorker" in navigator && "PushManager" in window;

  const refreshSubscription = useCallback(
    async (activeRegistration = registration) => {
      if (!activeRegistration) {
        return null;
      }

      const current = await activeRegistration.pushManager.getSubscription();
      setSubscription(current);
      return current;
    },
    [registration],
  );

  useEffect(() => {
    if (!supported) {
      setState("unsupported");
      log("Service Worker or Push API unsupported.");
      return;
    }

    let mounted = true;

    navigator.serviceWorker
      .register("/sw.js")
      .then(async (activeRegistration) => {
        if (!mounted) {
          return;
        }

        setRegistration(activeRegistration);
        setState(activeRegistration.active ? "active" : "registered");
        log("Service Worker registered.");
        await refreshSubscription(activeRegistration);
      })
      .catch((error) => {
        if (mounted) {
          setState("error");
          log(`Service Worker error: ${error.message}`);
        }
      });

    return () => {
      mounted = false;
    };
  }, [log, refreshSubscription, supported]);

  return {
    supported,
    registration,
    subscription,
    setSubscription,
    state,
    refreshSubscription,
  };
}
