## 0. Before the first release

- [ ] Add the `HOMEBREW_TAP_GITHUB_TOKEN` secret to `jaforsgren/postOffice` (Settings → Secrets and variables → Actions) before pushing a version tag, or the Homebrew tap update fails. Reuse the LGTMFaster tap token (fine-grained, Contents read/write on `homebrew-tap` only). See RELEASING.md.



## 1. High-impact features I'd build first

These would make a noticeable difference in day-to-day use.

1\. Response comparison and diffing

High value

Medium effort

You already support comparing history entries against the current response. Extend that into a proper diff tool that compares two executions, environments, or saved responses.

- Side-by-side JSON diff with changed paths highlighted.
- Ignore fields like timestamps, UUIDs, and generated IDs.
- Compare headers, status codes, and response times.
- Compare the same request against dev and staging.

Example: `:diff dev staging`


6\. Automatic authentication refresh

High value

Medium effort

Extend your dependency engine so token expiration can invalidate a previously successful login request.

- Detect JWT expiration.
- Refresh tokens before expiry.
- Support OAuth2 client credentials and authorization code with PKCE.
- Keep credentials out of logs and history.

## 2. Improvements to existing features

Your existing capabilities have room for upgrades without adding entirely new systems.

| Existing feature      | Improvement                                                                          |
| --------------------- | ------------------------------------------------------------------------------------ |
| Request history       | Search by URL, method, status, environment, duration, and time range                 |
| Timing waterfall      | Add connection reuse details, slow-phase warnings, and timing comparisons            |
| Workflows             | Breakpoints, step-by-step debugging, variable inspection, and conditional execution  |
| Request dependencies  | Dependency result caching                                                            |
| Collection runner     | Parallel execution with concurrency limits and rate limiting                         |
| Tests                 | Failed assertion details with expected/actual diffs and rerun-failed                 |
| Undo/redo             | Show a preview of the change before restoring it                                     |
| gRPC                  | TLS server reflection, streaming RPCs, and richer protobuf inspection                |
| CLI                   | Baseline comparison, configurable failure thresholds, and machine-readable summaries |
| Saved responses       | Snapshots, named baselines, and regression comparisons                               |

A few of these deserve special attention.

### Workflow debugging

Your JavaScript workflow system is one of PostOffice's strongest features. You already have partial execution, reports, and step responses.

I'd add an actual debugging experience.

Workflow: create-order

Paused

1\. Authenticate

142ms

2\. Create user

89ms

3\. Create order

Breakpoint

4\. Verify order

VARIABLE INSPECTOR

userId      = "usr_4821"

orderId     = undefined

environment = "staging"

Conceptual TUI layout

A workflow debugger with breakpoints, variable inspection, and step execution would be a meaningful differentiator.

## 3. New capabilities that could set PostOffice apart

These are larger additions with stronger differentiation.

[Omarchy 2.0 - TUIs (Terminal User Interface Apps) – AkitaOnRails.com](https://images.openai.com/static-rsc-4/T-CJ0Ggm5qqyZTLnu3ar58dU5GJr9Uoll5ZYuQz1xZBKvlwo5NO3PGs0CEQtihVGQAmHOecAjG192hx6P9SJoshpo0WpoJv_aFi7L3tOA-25N3t5ADoWqPV16JXNVz1gIyuAZ53bK3tdzIOTQ7bE1KxfDUglWq9OZMpAPeCtga8?purpose=inline)

7\. API contract validation

Import OpenAPI specifications and validate live responses against schemas. Highlight missing properties, wrong types, unexpected status codes, and undocumented fields.

Add a `:validate` command and CI failures for contract violations.

[P95, P99, and Why Averages Lie – Zoyla](https://images.openai.com/static-rsc-4/f9KPDINwm94CYXSio-yflPSZlMJTbVHXm7YuESUJDvxNLF1XSYvBKSKwQ3SQQB1bnIGA8lRwqmPQwyD6FCULJ5JMPDDBnNCyT7HBnvTte6YVaoPwhMabEdJuekIkdtc8FFR59W7jWLhjk9seOmxjHHxNHyOkbEVf2wFxlgE2LdI?purpose=inline)

8\. Built-in lightweight load testing

Execute requests repeatedly with configurable concurrency, duration, and rate.

Show requests/sec, p50/p95/p99 latency, error rates, and throughput. Export benchmark results for CI.

Keep this lightweight rather than trying to replace k6.

9\. WebSocket and SSE support

Add persistent connections, live message inspection, filtering, message templates, and variable extraction from incoming events.

SSE would be especially useful for testing AI streaming endpoints.

[Mocklantis - Desktop Mock Server](https://images.openai.com/static-rsc-4/8pObi9nToUIpVE7mbk4csDnKk-GRsx36MEjDbT0uYA_cphh0FymCNH6te0FPXTrL0ekZJ8IRzaYf9nyrj5DdqIrwKENXACJNwa3AzxvDVUHJmcfxjdITQXWQPHpbcocYhFR40dxyZn_sGlntVSitBSM9vzUxMb44S81XMp6s0Lo?purpose=inline)

10\. Mock server from saved responses

Serve saved responses as a local HTTP mock server.

Allow configurable status codes, delays, conditional responses, and request matching. Useful when backend services are unavailable.

[har-viewer - A terminal UI for inspecting HAR (HTTP Archive) files. - Terminal Trove](https://images.openai.com/static-rsc-4/BalSMUiay-4BByCn6OEMaqWG9U8V7oq-cMVqJqqBXaxIAwVgp8nDbNTdiM-iUIMdpwTcVzK3xeYo8xUwGfl1OO2FwQVYY2TEG-ahQE4AcOq0KMrVCF2Fz7eIW5yt9371DItxCT-PkxXZGIps7GBtwHzqhSNw7_IFGoOALtuLwuw?purpose=inline)

11\. HTTP request interception

Run PostOffice as a local proxy to capture requests from other applications.

Inspect traffic, convert captured requests into collection entries, and replay them.

This is a larger project, but potentially a major selling point.

## 4. Developer productivity features

These are smaller improvements that would make the tool feel polished.

| Feature                       | What it adds                                                          | Effort      |
| ----------------------------- | --------------------------------------------------------------------- | ----------- |
| Command palette               | Fuzzy search across requests, actions, variables, and commands        | Medium      |
| Recently used requests        | Navigate execution history without opening the full history view      | Low         |
| Request templates             | Generate requests from reusable patterns                              | Medium      |
| Copy as code                  | Export requests as Go, Python, or JavaScript (curl exists: `yr`)      | Low–medium  |
| Environment diff              | Compare variable names and values between environments                | Low         |
| Secret masking                | Hide sensitive values in views, reports, and exports                  | Medium      |
| Response bookmarks            | Mark specific JSON paths for quick inspection                         | Low         |
| Multi-request tabs            | Keep several requests or responses open simultaneously                | Medium–high |
| File watching                 | Reload external collection changes without losing current UI state    | Medium      |
| Plugin system                 | Let developers add custom commands, protocols, or response processors | High        |

I'd prioritize command palette and environment diff here. They have a good ratio of usefulness to implementation effort.

## 5. Features for API testing and CI

You already have a solid foundation with headless execution, JUnit, JSON reports, and exit codes.

The next step is making it more useful for regression testing.

### Snapshot testing

Save a known-good response and compare subsequent executions against it.

```
postOffice snapshot save "Users/Get User" \
  --name baseline

postOffice snapshot check "Users/Get User" \
  --name baseline
```

Support configurable ignored paths:

```
snapshot:
  ignore:
    - $.timestamp
    - $.requestId
    - $.metadata.generatedAt

  compare:
    status: true
    headers: false
    body: true
```

This would be useful for detecting unexpected API changes without writing custom tests.

### Additional CI improvements

- Fail builds when p95 latency exceeds a threshold.
- Support secrets from environment variables and stdin.

## 6. More ambitious ideas

API security checks

Detect accidentally exposed credentials, missing security headers, insecure TLS settings, and unexpected sensitive fields in responses.


## My recommended roadmap

1. Phase 1 — Everyday speed

   JSON explorer, automatic variable extraction, environment diff, command palette.
2. Phase 2 — Better debugging

   Response diffing, workflow debugger, authentication refresh.
3. Phase 3 — API regression testing

   Snapshot testing, OpenAPI validation, better CI reports, performance thresholds.
4. Phase 4 — Broader protocols

   WebSocket, SSE, gRPC streaming, GraphQL, and potentially Kafka.

The biggest opportunity I see is to make PostOffice a terminal-native API debugging and workflow tool, not just a Postman replacement.

Postman is good at organizing and sending requests. PostOffice could be especially good at understanding why requests fail, tracking data between requests, debugging complex API sequences, and catching regressions.

That's where I'd put the development effort.

One question that would change my priorities: Are you building PostOffice primarily for your own daily use, or do you want it to become a public open-source tool that other developers adopt? The best feature roadmap is quite different for those two goals.

## TODO: History security

History persists resolved headers and bodies (`~/.postoffice_history.json`, `0600`), which can contain credentials.

- [ ] Redaction on disk: sensitive headers (Authorization, Cookie, Set-Cookie, X-Api-Key, Proxy-Authorization), query params (token, api_key, access_token, password, secret), JSON body keys, and values of `type: "secret"` variables. Keep in-memory entries intact so in-session replay works; a redacted entry loaded after restart should refuse replay with a clear reason.
- [ ] Opt-out of redaction (decide: env var vs config file).
- [ ] Configurable retention: max entries (today hardcoded `MaxEntries = 200`) and max age.
- [ ] Encrypted storage (AES-GCM, key in macOS Keychain / 0600 key file fallback) — alternative or complement to redaction, keeps replay working across restarts.
- [ ] Decide whether saved responses (`~/.postoffice_saved_responses.json`) get the same treatment.
- [ ] Update docs/history.md and docs/configuration.md.
