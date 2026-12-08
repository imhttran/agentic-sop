def apply_migration(steps, store):
    for step in steps:
        step(store)
    return store
