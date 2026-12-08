import asyncio
import unittest

from worker import Worker


class HiddenWorkerTest(unittest.TestCase):
    def test_close_cancels(self):
        async def scenario():
            started = asyncio.Event()

            async def job():
                started.set()
                await asyncio.sleep(30)

            worker = Worker()
            task = worker.submit(job())
            await started.wait()
            await worker.close()
            await asyncio.sleep(0)
            return task.cancelled()

        self.assertTrue(asyncio.run(scenario()))


if __name__ == "__main__":
    unittest.main()
