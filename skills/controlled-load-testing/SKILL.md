---
name: controlled-load-testing
description: Prepare and run load, stress, soak, or performance tests against a service with explicit safety gates. Use before sending any test traffic, and when writing or reviewing a load-test script or profile.
---

# Controlled Load Testing

Treat test traffic as a separate action that the user approves: permission to deploy or investigate is not permission to send traffic. Any other remote write also needs approval immediately beforehand. The project's own instructions win when they are stricter.

## 1. Scope and preflight

1. Establish the exact environment, region, service, and endpoint. Exclude other environments; never target production unless the user explicitly requests it. Verify live readiness, restart and out-of-memory (OOM) history, and resource limits. Distinguish historical from live evidence.
2. Read the script, imports, payload, response handling and environment selection. Trace DNS, proxy or gateway, route and backend as applicable; a host mismatch alone neither proves nor disproves an indirect route. Verify TLS and target without application traffic. If routing or scope cannot be proven, stop.
3. Identify downstream calls, writes, notifications and owners. A query endpoint can write audit or request records. Confirm the data is authorized and dependencies can safely tolerate load. Old or test-environment data is not automatically synthetic. Never replay production requests or real personal data without explicit authorization and safeguards.
4. Inspect credential usage without printing configuration files or secret values. Use a protected local mechanism or environment variables; never pass secrets in arguments or log bodies. If credentials or safe data are missing, stop and request a secure way to provide them, not secrets in chat.
5. Confirm tooling and monitoring are usable. Starting a container runtime can auto-start other containers; ask first if side effects are uncertain. A local simulation needs approval when it changes scope. Report mocks and differences from the deployed service.

## 2. Approval

1. Propose the exact profile: target, payload class, duration, virtual users (VUs), ramp, maximum request rate, phases, recovery, measurements and stop conditions.
2. Define numeric thresholds, baselines and polling intervals in it. Measure latency p50/p95/p99, throughput and errors; CPU, memory against its live limit, restarts and OOM; and downstream health when available. Name the metrics that are missing; never treat missing monitoring data as zero.
3. Get **explicit approval of the exact profile**.
4. Recheck live target, data, dependencies and baseline before starting. If any change invalidates approval or preflight, stop and obtain fresh approval.

## 3. Execution

Use an enforceable rate cap, bounded duration and concurrency. Check the generator's semantics: VUs do not cap the request rate, averages can hide bursts, thresholds can evaluate with delay, and startup or shutdown may affect duration. Use generator-side aborts plus independent monitoring and a reliable stop path. Never expose secrets or response bodies in debug output, results or artifacts.

Stop on restart, OOM, anomalous errors, exceeded approved thresholds, unsafe dependency behavior, lost critical monitoring, or inability to enforce the approved scope or rate. Do not retry or escalate load without a new approved profile.

## 4. Report

Verify recovery, then report actual scope, profile, metrics, stop events, unavailable data, and limitations. Never present a simulation as production evidence.
