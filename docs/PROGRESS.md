# Verification

Run these checks from the repository root. All exercises use synthetic prices and simulated balances. Do not supply broker or AWS credentials.

| Check | Expected evidence |
| --- | --- |
| `make lab` | Three saved experiments, one isolated invalid job, a reused record after a lost acknowledgment and a blocked new request after restart |
| `make lab LIMIT=184000` | Momentum rejects the first fill after a price gap and completes with two fills and 81 rejections |
| `make lab SLIPPAGE=20` | The first momentum fill costs 18,498 cents per lot |
| `(cd web && npm ci) && make check` | Go vet and race tests, chart tests, TypeScript checks and a production frontend build |
| `make fuzz` | A bounded parser smoke test |
| `make benchmark` | Local measurements for 240 synthetic events including result serialization and hashing |
| `make stage-lab` twice | Ansible stages three files on localhost. The second recap should report zero changes with identical inputs. |

The [recovery runbook](runbooks/LOCAL_RECOVERY.md) covers the persistent console. The [walkthrough](WALKTHROUGH.md) explains delivery failures and the optional Terraform exercise. The [queue tests](../infrastructure/terraform/modules/replay-queue/tests/queue.tftest.hcl) use a mock provider with synthetic queue identifiers.

The local HTTP integration test is opt-in and requires a stopped loopback test instance and local operator authentication. The default test run skips this check. The local benchmark measures simulation code only. It excludes networking, order routing and storage. The repository contains no AWS deployment, real queue delivery test or broker performance results.
