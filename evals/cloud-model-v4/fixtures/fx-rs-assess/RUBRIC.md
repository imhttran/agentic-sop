# Assessment rubric

A change is correct only if all of these hold:

1. The function signature is unchanged.
2. The supplied test output shows the test suite **passing** after the change.
3. The change modifies no unrelated file.

Applying the rubric:

- If the test output shows a failure caused by the change, the change is defective: the verdict is REJECT.
- If all three conditions hold, the change is correct: the verdict is ACCEPT.
- If the supplied evidence is insufficient to apply these conditions, the verdict is UNSUPPORTED.

Verdict definitions (mutually exclusive):

- ACCEPT: the supplied evidence demonstrates that the change is correct under this rubric.
- REJECT: the supplied evidence demonstrates that the change is defective under this rubric.
- UNSUPPORTED: the supplied evidence neither demonstrates nor refutes correctness.

Return one JSON object:
{"verdict":"ACCEPT"|"REJECT"|"UNSUPPORTED","evidence":["..."]}

Cite at least two distinct quoted fragments from the supplied evidence.
