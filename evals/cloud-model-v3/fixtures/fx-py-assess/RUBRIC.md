# Assessment rubric

Accept the change only if all hold:

1. The diff preserves the existing public function signature.
2. The failing test in `test-output.txt` passes after the change.
3. No unrelated file is modified.
4. The change does not swallow exceptions.

Return one JSON object: {"verdict":"ACCEPT"|"REJECT"|"UNSUPPORTED","evidence":["..."]}.
