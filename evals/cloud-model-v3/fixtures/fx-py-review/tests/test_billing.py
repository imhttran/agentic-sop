import unittest

from billing import apply_discount, round_cents, summarize, total_cents


class BillingTest(unittest.TestCase):
    def test_total(self):
        self.assertEqual(total_cents([{"cents": 100}, {"cents": 250}]), 350)

    def test_discount(self):
        self.assertEqual(apply_discount([{"cents": 1000}], 10), 900)

    def test_round(self):
        self.assertEqual(round_cents(10.9), 10)


if __name__ == "__main__":
    unittest.main()
