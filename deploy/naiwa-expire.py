"""Recheck stale dashboard records without touching agent registrations."""
import http.client
import json
import os
import sys
import time
import uuid
from datetime import datetime
from pathlib import Path

WEEK = 7 * 86400
STATE = Path("history.json")
ZERO = "0001-01-01T00:00:00Z"


def request(credential, endpoint, payload=None):
    key = (Path(os.environ["CREDENTIALS_DIRECTORY"]) / credential).read_text().strip()
    if not key:
        raise ValueError("missing credential")
    conn = http.client.HTTPConnection("127.0.0.1", 8008, timeout=8)
    try:
        body = None if payload is None else json.dumps(payload)
        conn.request("GET" if body is None else "POST", "/api/v1/" + endpoint,
                     body, {"Authorization": "Bearer " + key, "X-Real-IP": "127.0.0.1",
                            "Content-Type": "application/json"})
        response = conn.getresponse()
        if response.status != 200:
            raise RuntimeError("dashboard unavailable")
        obj = json.loads(response.read(8 * 1024 * 1024))
        if obj.get("success") is not True:
            raise RuntimeError("dashboard refused request")
        return obj.get("data")
    finally:
        conn.close()


def inventory(now):
    rows = request("read", "server")
    if not isinstance(rows, list) or not rows:
        raise ValueError("empty inventory")
    result, seen = {}, set()
    for row in rows:
        sid = row["id"]
        uid = uuid.UUID(row["uuid"])
        if type(sid) is not int or sid < 1 or sid in result or not uid.int or uid in seen:
            raise ValueError("inconsistent identity")
        seen.add(uid)
        raw = row["last_active"]
        last = 0
        if raw != ZERO:
            dt = datetime.fromisoformat(raw.replace("Z", "+00:00"))
            if dt.tzinfo is None or dt.year < 2000 or dt.timestamp() > now + 30:
                raise ValueError("invalid report time")
            last = dt.timestamp()
        result[sid] = (str(uid), last)
    return result


def clock():
    return (time.time(), time.clock_gettime(time.CLOCK_BOOTTIME),
            Path("/proc/sys/kernel/random/boot_id").read_text().strip())


def save(state):
    tmp = STATE.with_suffix(".tmp")
    with tmp.open("w", encoding="utf8") as file:
        json.dump(state, file)
        file.flush()
        os.fsync(file.fileno())
    tmp.replace(STATE)


def tick():
    previous = json.loads(STATE.read_text()) if STATE.exists() else {}
    now, elapsed, boot = clock()
    if now < 1577836800:
        raise ValueError("clock not synchronized")
    current = inventory(now)
    history = previous.get("nodes", {})
    steady = False
    if previous:
        gap = now - previous["time"]
        same_boot = boot == previous["boot"]
        drift = abs(gap - (elapsed - previous["elapsed"]))
        steady = same_boot and 60 <= gap <= 7 * 3600 and drift <= 60
        if gap < 0 or (same_boot and drift > 60):
            # A wall-clock jump must never age all nodes into immediate deletion.
            previous["hold"] = now + WEEK
    state = {"time": now, "elapsed": elapsed, "boot": boot,
             "hold": previous.get("hold", 0), "nodes": {}}
    candidates = []
    for sid, (uid, last) in current.items():
        identity = f"{sid}/{uid}"
        old = history.get(identity, {})
        # A dashboard restart can replace last_active with the Go zero time.
        # Preserve a known timestamp; an unseen zero starts a fresh observation.
        known = max(old.get("last", 0), last)
        since = old.get("since", now) if not known else known
        expired = now - since > WEEK
        state["nodes"][identity] = {"last": known, "since": since, "expired": expired}
        if steady and expired and old.get("expired") and known == old.get("last"):
            candidates.append((since, sid))
    save(state)
    if not candidates or now <= state["hold"]:
        return
    if not any(last >= now - 180 for _, last in current.values()):
        return
    # Cap each run at one record even after a prolonged outage.
    _, sid = min(candidates)
    check_time, check_elapsed, check_boot = clock()
    if (check_boot != boot or not 0 <= check_time - now <= 30
            or abs((check_time - now) - (check_elapsed - elapsed)) > 2):
        return
    again = inventory(check_time)
    if again.get(sid) != current[sid] or not any(
            last >= check_time - 180 for _, last in again.values()):
        return
    request("delete", "batch-delete/server", [sid])
    print("Expired dashboard record", sid)


if __name__ == "__main__":
    try:
        tick()
    except Exception as exc:
        print("Expiry check failed:", type(exc).__name__, file=sys.stderr)
        sys.exit(1)
