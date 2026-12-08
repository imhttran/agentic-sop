# DAE-002C — operator decision record

**Status:** **RECORDED 2026-12-08.** These decisions accept the completed DAE-002C
preparation package and authorize **preparation only**. They do **not** authorize
live inference, resource expenditure, production remediation, or a corpus freeze.

## 1. Source

Operator instruction 2026-12-08: "APPROVED — DAE-002C operator decisions and
48-case development corpus preparation."

## 2. Decisions

|   # | Decision                                          | Value                                                             |
| --: | ------------------------------------------------- | ----------------------------------------------------------------- |
|   1 | Accept PR #702                                    | at `82d00c55`                                                     |
|   2 | Accept the completed DAE-002C preparation package | accepted                                                          |
|   3 | Candidate scope                                   | **C** — three development candidates, six confirmation candidates |
|   4 | Development corpus                                | **48-case** corpus (2 smoke + 6 held-out per action)              |
|   5 | `ABCorpus.Validate` relaxation                    | **rejected** — no relaxation                                      |
|   6 | Confirmation qualification                        | **observed-rate** (not population)                                |
|   7 | Evaluation contract v2 (`5c2233dd…`)              | **approved for evaluation use only**                              |
|   8 | Independent adjudication                          | **required**                                                      |
|   9 | Live execution and resource expenditure           | **deferred / not authorized**                                     |
|  10 | T1–T7 thresholds                                  | **unchanged**                                                     |
|  11 | Production decision adapters                      | **retained provisionally**                                        |
|  12 | Production remediation                            | **not authorized**                                                |

## 3. What these decisions do

- Approve the 48-case development corpus and these preparation deliverables.
- Fix the development candidate set at `clef-4bit`,
  `pplx-decider-flash:latest`, `nimble-v3:latest`.
- Fix the confirmation candidate set at all six eligible candidates.
- Permit the observed-rate qualification design and a 36-case confirmation corpus
  (subject to a separate confirmation authorization).

## 4. What these decisions do NOT do

- They do **not** authorize live inference, model pulls, model loading, or
  compatibility probes.
- They do **not** authorize resource expenditure.
- They do **not** freeze the development or confirmation corpus.
- They do **not** appoint independent adjudicators.
- They do **not** change production adapters, routing, adaptiveroute, JEV
  lifecycle, Semantic Routing Stage 0, MAOP-005, cloud-model evaluation, database
  schema, orchestration defaults, or global `.env`.
- They do **not** authorize DAE-003 through DAE-008, native JEV, Track D, or
  cloud CLEF C0 retry / C1 / C2.

## 5. Canonical decision memory

| Field              | Value                                                              |
| ------------------ | ------------------------------------------------------------------ |
| Source             | `operator:dae-002c-decisions-2026-12-08`                           |
| Scope              | `architecture`                                                     |
| Decision memory id | `ed23ab39b54269fe119ad7b86dccb28e0c29a7557414d33c9fe71e89e4309f61` |

## 6. Resulting state

- Development corpus: prepared, technically validated, **freeze pending**.
- Adjudication: package complete; **appointment pending** (governance blocker).
- Development authorization packet: prepared, **execution not authorized**.
- Confirmation procedure: prepared, **authorization not finalized**.
- Production configuration: **unchanged**.
