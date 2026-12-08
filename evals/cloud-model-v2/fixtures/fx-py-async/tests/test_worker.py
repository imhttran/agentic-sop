import asyncio
import unittest

from worker import run_job


class WorkerTest(unittest.TestCase):
    def test_job(self):
        self.assertEqual(asyncio.run(run_job(3)), 6)


if __name__ == "__main__":
    unittest.main()
