import asyncio


async def run_one(fn):
    try:
        return await fn()
    except Exception:
        return None


async def run_two(fn, other):
    first = await fn()
    second = await other()
    return first, second


class Queue:
    def __init__(self):
        self.items = []

    def put(self, item):
        self.items.append(item)

    def size(self):
        return len(self.items)
