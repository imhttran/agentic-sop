import asyncio
import unittest

from worker import Queue, run_one, run_two


class WorkerTest(unittest.TestCase):
    def test_run_two(self):
        async def one():
            return 1

        async def two():
            return 2

        self.assertEqual(asyncio.run(run_two(one, two)), (1, 2))

    def test_queue(self):
        queue = Queue()
        queue.put("a")
        self.assertEqual(queue.size(), 1)


if __name__ == "__main__":
    unittest.main()
