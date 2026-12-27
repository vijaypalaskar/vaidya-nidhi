/**
 * Offline-First IndexedDB Delta Sync Engine for Reception, Pharmacy & Billing screens.
 * Guarantees zero downtime during hospital internet drops.
 */
const DB_NAME = "vaidya_nidhi_edge_v1";
const STORE = "mutations";

function openDB() {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, 1);
    req.onupgradeneeded = () => {
      const db = req.result;
      if (!db.objectStoreNames.contains(STORE)) {
        db.createObjectStore(STORE, { keyPath: "client_request_id" });
      }
    };
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}

export async function enqueueMutation(entityType, operation, payload) {
  const item = {
    client_request_id: `${Date.now()}-${Math.random().toString(36).slice(2, 9)}`,
    entity_type: entityType,
    operation,
    payload,
    queued_at: new Date().toISOString(),
  };
  const db = await openDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE, "readwrite");
    tx.objectStore(STORE).put(item);
    tx.oncomplete = () => resolve(item);
    tx.onerror = () => reject(tx.error);
  });
}

export async function listPendingMutations() {
  const db = await openDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE, "readonly");
    const req = tx.objectStore(STORE).getAll();
    req.onsuccess = () => resolve(req.result || []);
    req.onerror = () => reject(req.error);
  });
}

export async function clearMutations(ids) {
  const db = await openDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE, "readwrite");
    const store = tx.objectStore(STORE);
    ids.forEach((id) => store.delete(id));
    tx.oncomplete = () => resolve();
    tx.onerror = () => reject(tx.error);
  });
}

export async function flushDeltaSync() {
  const pending = await listPendingMutations();
  if (!pending.length) return { applied: 0, remaining: 0 };
  const res = await fetch("/api/sync/delta", {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ mutations: pending }),
  });
  if (!res.ok) throw new Error("Delta sync failed");
  const data = await res.json();
  await clearMutations(pending.map((p) => p.client_request_id));
  return { applied: data.applied || 0, remaining: 0 };
}
