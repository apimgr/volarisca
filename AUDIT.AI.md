# Project Audit

Started: 2026-12-22

## Pass 1: Security
- [x] Owner-cookie rename migration preserves the active legacy token cookie during the bounded migration window.

## Pass 2: Code Quality
- [x] A shared retry helper now implements the common status, network, idempotency, backoff, and `Retry-After` rules.
- [x] CLI stdout writes report failures and return `EX_IOERR`.

## Pass 3: Logic
- [x] REST and CLI list limits enforce the specified maximum of 250.
- [x] CVE page requests make one request per scheduler attempt; the configured scheduler owns the task's retry budget and backoff.
- [x] Non-idempotent CLI requests are not retried after the request was written unless an idempotency key is present.
- [x] CLI HTTP retries use only the shared retry status set.

## Pass 4: Documentation
- [x] API and CLI docs and localized limit descriptions state the maximum of 250.

## Pass 5: Spec Compliance
- [x] GraphQL public responses use the specified 30-second cache header.
- [x] The embedded OpenAPI superset includes hidden operator/service API operations as `x-listed: false`; explicitly internal metrics routes remain excluded, and served documents remove hidden operations.

## Pass 6: Code Flow Trace
- [x] Output write failures are checked and propagated through helpers and command entry points.
