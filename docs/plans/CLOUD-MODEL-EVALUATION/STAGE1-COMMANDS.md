# Stage 1 execution commands

Status: **prepared, not authorized.** Run nothing here until the operator signs
the Stage 1 block in [AUTHORIZATION-PACKET.md](AUTHORIZATION-PACKET.md). The
runner refuses without explicit authorization.

Stage 1 is the smoke test: 7 models × 3 workloads, maximum 21 executions.

## 1. Preconditions

- Signed Stage 1 authorization (model set, corpus hash, budget cap).
- Corpus hash matches the signed value:
  `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`.
- `pricing.json` signed and unchanged.
- Short `TMPDIR` on macOS (for example `/tmp/sop-eval`) so Unix-socket
  isolation in the toolchain checks is not truncated.
- No production `.env` override: run from the SOP checkout with the evaluation
  environment below.

## 2. Preflight (read-only, no inference)

```bash
go run ./cmd/cloudmodeleval -verify
go run ./cmd/cloudmodeleval -discover -endpoint http://127.0.0.1:11434
```

`-verify` checks the corpus hashes, splits, and deterministic repository
identities. `-discover` lists the seven served models and digests from
`/api/tags`; it sends no inference request.

## 3. Execute Stage 1

```bash
SOP_CLOUD_EVAL_AUTHORIZED=1 \
  go run ./cmd/cloudmodeleval \
  -stage smoke \
  -allow-live \
  -corpus evals/cloud-model \
  -pricing evals/cloud-model/pricing.json \
  -endpoint http://127.0.0.1:11434 \
  -models beam:cloud,deepseek-v4-pro:cloud,glm-5.3-flash:cloud,inkling-2-small:cloud,nemotron-3-super:cloud,deepseek-v4.1-flash:cloud,gpt-oss:120b-cloud \
  -out /tmp/cloud-model-eval-stage1
```

The runner applies the Stage 1 envelope:

| Limit      | Value | Class                                                   |
| ---------- | ----- | ------------------------------------------------------- |
| Executions | 21    | enforceable pre-dispatch                                |
| Requests   | 150   | enforceable pre-dispatch (`SOP_AGENT_MAX_REQUESTS`)     |
| Tokens     | 2.4M  | enforceable pre-dispatch (`SOP_AGENT_MAX_TOTAL_TOKENS`) |
| Cost       | $1.20 | estimated pre-dispatch                                  |
| Wall clock | 6 h   | deadline + retrospective                                |

If a reservation would exceed a limit, the stage stops with `ErrStageBudget`;
the completed records are preserved.

## 4. Artifacts

```text
/tmp/cloud-model-eval-stage1/
  attempts-smoke.jsonl     # one record per execution
  summary-smoke.json       # per-model metrics
  run-smoke.json           # budget and enforcement classes
  REPORT-smoke.md          # stage table and Pareto
```

## 5. Post-run checks

1. Every one of the seven models is present or explicitly reported unavailable
   with the endpoint error. No model is substituted.
2. `attempts-smoke.jsonl` has no record with `usage_reported=false` on a model
   that returned a response; if usage is missing, `cost_usd` is `null`.
3. No security or lifecycle violation is present.
4. The committed request count is ≤ 150 and the committed token count ≤ 2.4M.
5. Any model excluded under the predeclared Stage 1 criteria is reported with
   the criterion that failed.
6. `REPORT-smoke.md` is treated as a stage result, not a recommendation.

## 6. Stop conditions

Stop and report if any of the following occurs:

- a security or lifecycle violation;
- a budget enforcement failure not isolated to one model;
- a model cannot load (report the id and error; do not substitute);
- the corpus or pricing hash does not match the signature;
- the endpoint saturates or host pressure invalidates a block;
- the monetary or request cap is exhausted before the stage completes.

## 7. Do not

- Do not execute Stage 2 or Stage 3 under a Stage 1 signature.
- Do not edit the corpus, pricing, or held-out workloads after the run starts.
- Do not change a model default, `.env`, routing, JEV, adaptive routing,
  Semantic Routing Stage 0, MAOP-005, schema, orchestration default, or the
  CLEF/Pplx decision adapters.
- Do not treat a Stage 1 result as a final recommendation.
