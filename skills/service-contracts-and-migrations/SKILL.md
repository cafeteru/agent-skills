---
name: service-contracts-and-migrations
description: Change service APIs, events, database schemas or legacy integrations without breaking their consumers. Use before a change that crosses services, a data migration or a deprecation, and when debugging a contract mismatch.
---

# Service contracts and migrations

Use this for a change that crosses an API, event, database or legacy-system boundary. The current code and configuration of the owning repository are the authority; architecture documents are context, not proof. The project's own instructions win when they are stricter.

## 1. Establish the boundary

1. Find the repository that owns the contract, and read its instructions before searching or editing.
2. Identify the producer, every known consumer, the persisted data, and any gateway or legacy integration in between. Verify the list in code and configuration, and say what you could not check.
3. State the existing contract and the intended change before implementing it. If compatibility, ownership or data behavior is unclear, stop and ask. Do not invent a contract.

## 2. Preserve API and event contracts

- Check request and response fields, validation, status and error semantics, ordering, and what callers do today. Treat undocumented behavior as used until the callers are checked.
- For events, verify topic, key and ordering, schema, consumer group, retries, replay and side effects. Assume at-least-once delivery unless proven otherwise: consumers must handle duplicates.
- A connected consumer is not proof of processing. Check processed records and lag over a period; missing lag data is not zero.
- Idempotency must protect the side effect, not only accept a key or header.
- After a timeout or an ambiguous error, the outcome of an external call is unknown, not failed. Check how callers retry before changing errors. An accepted request is not a delivered one: confirm the final effect.
- Trace operations that look read-only through persistence and downstream calls before treating them as safe.
- When old and new versions must coexist, define how long, and how you will know that the old one is unused.

## 3. Evolve database schemas

Prefer separate steps that can each be deployed alone:

1. **Expand:** add the new column, table or index while the old version of the application still works.
2. **Migrate:** backfill in bounded batches, with progress and consistency checks. Use dual writes only when needed, and define how to detect and repair differences.
3. **Switch:** deploy code that reads the new shape, and stay compatible during the rollout and rollback window.
4. **Contract:** remove the old writes and schema in a later change, after verifying that no deployed version or consumer uses them.

Check the project's migration tool, table size, locks and deployment overlap before choosing the steps. State whether recovery means a rollback, a restore or a forward fix: a destructive migration may have no safe way back. Get explicit approval immediately before any live migration, deployment or test event.

## 4. Test

- Cover the changed contract and its failures: invalid input, old and new versions together, duplicates, retries, replay and boundary values.
- Run migrations through the project's own test or build path.
- When something fails, keep the evidence, reproduce it in the smallest case, fix the cause and add a regression test. Do not hide it with broad catches, empty defaults or results that look like success.

## 5. Challenge the result

Before finishing a public contract, data migration or legacy change, review the diff again as if someone else had written it. Look for consumers not listed, failures while two versions run, duplicate side effects, data loss and gaps in the rollback. A second reviewer's findings are evidence to check against the code, not a verdict. Never send code, logs or data to an external service or model without the user's approval.

Report the consumers checked and not checked, the deployment order, the recovery plan and the open risks. Do not present an unresolved risk as solved.
