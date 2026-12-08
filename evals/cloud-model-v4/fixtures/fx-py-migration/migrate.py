def apply_migration(steps, store):
    for step in steps:
        step(store)
    return store


def plan_migration():
    return ["create_table", "backfill_rows", "add_index"]
