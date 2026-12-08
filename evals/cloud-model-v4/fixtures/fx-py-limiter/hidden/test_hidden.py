import asyncio
import unittest

from limiter import AsyncRunner, SlidingWindow


class HiddenLimiterTest(unittest.TestCase):
    def test_exact_limit(self):
        limiter = SlidingWindow(3, 60)
        for i in range(3):
            self.assertTrue(limiter.allow(1000.0), "request %d" % (i + 1))
        self.assertFalse(limiter.allow(1000.0))

    def test_close_cancels_pending(self):
        async def scenario():
            started = asyncio.Event()

            async def job():
                started.set()
                await asyncio.sleep(30)

            runner = AsyncRunner()
            task = runner.submit(job())
            await started.wait()
            await runner.close()
            await asyncio.sleep(0)
            return task.cancelled()

        self.assertTrue(asyncio.run(scenario()))


if __name__ == "__main__":
    unittest.main()
