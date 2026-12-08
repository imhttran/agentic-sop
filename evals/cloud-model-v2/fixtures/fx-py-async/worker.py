import asyncio


class Worker:
    def __init__(self):
        self.tasks = []

    def submit(self, coro):
        task = asyncio.ensure_future(coro)
        self.tasks.append(task)
        return task

    async def close(self):
        self.tasks = []


async def run_job(value):
    await asyncio.sleep(0.01)
    return value * 2
