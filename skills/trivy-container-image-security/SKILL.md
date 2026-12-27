---
name: trivy-container-image-security
description: Scan Dockerfiles and built candidate images with Trivy, remediate CVEs and misconfigurations, and record verification evidence. Use when changing a base image, image version, OS packages or Dockerfile, or when asked to check an image for vulnerabilities.
---

# Trivy Container Image Security

Scan the exact locally built candidate image whenever an image version, base image, OS packages, or Dockerfile configuration changes. The project's own instructions win when they are stricter.

## 1. Prepare the candidate and scan

1. Identify consumers, target architectures, and the base image's support lifecycle. Prefer vendor-supported bases and immutable digests; never move to an end-of-life base.
2. Get explicit approval before each local image build; a scan request is not build approval. Build with `--pull` and a distinct candidate tag.
3. Check the Trivy version and database freshness, and say so if the database cannot update. Then scan the configuration and the candidate image:

   ```bash
   trivy --version
   trivy config --severity UNKNOWN,LOW,MEDIUM,HIGH,CRITICAL --exit-code 0 <image-directory>
   trivy image --scanners vuln --severity UNKNOWN,LOW,MEDIUM,HIGH,CRITICAL --exit-code 0 <local-image>:<candidate-tag>
   ```

With `--exit-code 0`, findings do not fail the command: read the report, not the exit status. For multi-architecture images, scan every target platform. Do not commit transient scan files unless requested.

## 2. Triage, remediate and verify

- **Separate findings:** Distinguish OS-package CVEs, application or library CVEs, and Dockerfile misconfigurations.
- **Remediate safely:** Prefer vendor base-image updates or package-manager security upgrades; avoid ad hoc binary downloads and unverified mirrors. Fix configuration findings, such as a root user or a missing health check, without breaking the entrypoint, writable paths, or probes.
- **Suspected false positives:** Confirm the CVE against an authoritative advisory, and the exact package and version against the image's own package inventory. Without both, treat the finding as real.
- **Unresolved findings:** Keep all severities visible. For findings without a fix, explain the exposure, obtain explicit user risk acceptance before publication, and revisit them when fixes become available. Do not silently suppress findings.
- **Verify again:** Rebuild and rerun both scans after fixes, inspect the image metadata (user, entrypoint, ports, health check, digest), and run a bounded local smoke test, as non-root and with a read-only filesystem where compatible.
- **Consumers and rollout:** Update consumer tags or digests and lint rendered manifests. Obtain explicit permission before any registry push, pipeline trigger, or deployment.

## 3. Evidence summary

Report the Trivy version and database freshness, candidate tag, digest and platforms, vulnerability and misconfiguration counts, unresolved items, smoke-test result, affected consumers, and whether the image is local-only, published, or deployed. Name any check that was not run.
