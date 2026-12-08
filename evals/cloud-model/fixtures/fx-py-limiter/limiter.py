import asyncio
import time


class SlidingWindow:
    def __init__(self, limit, window):
        self.limit = limit
        self.window = window
        self.hits = []

    def allow(self, now=None):
        now = time.time() if now is None else now
        self.hits = [h for h in self.hits if h > now - self.window]
        if len(self.hits) <= self.limit:
            self.hits.append(now)
            return True
        return False


class AsyncRunner:
    def __init__(self):
        self.tasks = []

    def submit(self, coro):
        task = asyncio.ensure_future(coro)
        self.tasks.append(task)
        return task

    async def close(self):
        self.tasks = []
