import importlib.util
import tempfile
import unittest
from datetime import datetime, timezone
from pathlib import Path
from unittest.mock import patch

spec = importlib.util.spec_from_file_location(
    "expire", Path(__file__).with_name("naiwa-expire.py"))
expire = importlib.util.module_from_spec(spec)
spec.loader.exec_module(expire)


def row(sid, stamp, uid=None):
    dt = datetime.fromtimestamp(stamp, timezone.utc).isoformat() if stamp else expire.ZERO
    return {"id": sid, "uuid": f"00000000-0000-0000-0000-{uid or sid:012d}", "last_active": dt}


class ExpiryTests(unittest.TestCase):
    def setUp(self):
        self.now, self.elapsed, self.boot = 1800000000, 10000, "one"
        self.old = self.now - expire.WEEK - 1
        self.deleted = []
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        for name, value in (("STATE", Path(temp.name) / "history.json"),
                            ("clock", lambda: (self.now, self.elapsed, self.boot)),
                            ("request", self.api)):
            change = patch.object(expire, name, value)
            change.start()
            self.addCleanup(change.stop)

    def api(self, credential, path, payload=None):
        if credential == "read":
            self.assertEqual(path, "server")
            if self.replies:
                return self.replies.pop(0)
            raise TimeoutError
        self.assertEqual((credential, path), ("delete", "batch-delete/server"))
        self.assertEqual(len(payload), 1)
        self.deleted.extend(payload)

    def scan(self, *replies):
        self.replies = list(replies)
        expire.tick()
        self.now += 6 * 3600
        self.elapsed += 6 * 3600

    def inventory(self, *extra):
        return [row(1, self.now), *extra]

    def test_strictly_over_week_and_two_scans(self):
        old = row(2, self.now - expire.WEEK)
        self.scan(self.inventory(old))
        self.scan(self.inventory(old))
        self.assertFalse(self.deleted)
        self.scan(self.inventory(old), self.inventory(old))
        self.assertEqual(self.deleted, [2])

    def test_zero_clock_and_boot(self):
        self.scan(self.inventory(row(2, 0)))
        self.scan(self.inventory(row(2, 0)))
        self.now += expire.WEEK + 1
        self.scan(self.inventory(row(2, 0)))
        self.scan(self.inventory(row(2, 0)))
        self.assertFalse(self.deleted)

    def test_restart_and_returning_agent(self):
        self.scan(self.inventory(row(2, self.old)))
        self.boot = "two"
        self.scan(self.inventory(row(2, 0)))
        self.scan(self.inventory(row(2, 0)), self.inventory(row(2, self.now)))
        self.assertFalse(self.deleted)

    def test_second_check_identity_changed(self):
        old = row(2, self.old)
        self.scan(self.inventory(old))
        self.scan(self.inventory(old), self.inventory(row(2, self.old, 99)))
        self.assertFalse(self.deleted)

    def test_failed_or_partial_response(self):
        old = row(2, self.old)
        self.scan(self.inventory(old))
        with self.assertRaises(TimeoutError):
            self.scan(self.inventory(old))
        with self.assertRaises(ValueError):
            self.scan([])
        with self.assertRaises(ValueError):
            self.scan(self.inventory(row(2, self.now + 120)))
        self.assertFalse(self.deleted)

    def test_avoid_mass_delete(self):
        old = [row(2, self.old), row(3, self.old), row(4, self.old)]
        self.scan(old)
        self.scan(old)
        self.assertFalse(self.deleted)
        self.scan(self.inventory(*old), self.inventory(*old))
        self.assertEqual(self.deleted, [2])
        self.scan(self.inventory(*old[1:]), self.inventory(*old[1:]))
        self.assertEqual(self.deleted, [2, 3])


if __name__ == "__main__":
    unittest.main()
