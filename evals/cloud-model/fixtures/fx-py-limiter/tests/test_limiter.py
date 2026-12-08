import unittest

from limiter import SlidingWindow


class LimiterTest(unittest.TestCase):
    def test_two_allowed(self):
        limiter = SlidingWindow(2, 60)
        self.assertTrue(limiter.allow(1.0))
        self.assertTrue(limiter.allow(1.0))


if __name__ == "__main__":
    unittest.main()
