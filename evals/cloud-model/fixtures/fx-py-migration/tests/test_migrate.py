import unittest

from migrate import apply_migration, plan_migration


class MigrationTest(unittest.TestCase):
    def test_steps_run_in_order(self):
        seen = []

        def first(store):
            seen.append("first")

        def second(store):
            seen.append("second")

        apply_migration([first, second], {})
        self.assertEqual(seen, ["first", "second"])

    def test_plan(self):
        self.assertEqual(len(plan_migration()), 3)


if __name__ == "__main__":
    unittest.main()
