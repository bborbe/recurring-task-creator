# Changelog

All notable changes to this project will be documented in this file.

Please choose versions by [Semantic Versioning](http://semver.org/).

* MAJOR version when you make incompatible API changes,
* MINOR version when you add functionality in a backwards-compatible manner, and
* PATCH version when you make backwards-compatible bug fixes.

## Unreleased

- chore: bump github.com/bborbe/agent to v0.159.1 so github.com/bborbe/vault-cli is no longer in go.mod (agent uses github.com/bborbe/vault)

## v0.15.9

- docs: replace `docs/system-map.md` with a short pointer to the `bborbe/agent` docs

## v0.15.8

- fix: derive the `hack/build-job.yaml` `vendor` init container's Go image from the built ref's `go.mod` `go` directive (`hack/build-cluster.sh` renders `golang:<directive>`), and bump the template's fallback pin to `golang:1.27.5` to match `go.mod` — a Go bump no longer leaves the build job behind

## v0.15.7

- fix: CLAUDE.md points at the coding guidelines folder

## v0.15.6

- fix: a Schedule template's own `defer_date` is no longer overwritten — `pkg/publisher` stamps the computed period-start date only when the template supplies none, so a template may pin a datetime (e.g. `2026-03-19T16:00:00+01:00`) and a consuming tick receives it verbatim. Previously `defer_date` was force-set after operator keys, so a template's value was discarded.

## v0.15.5

- chore: update github.com/bborbe/cqrs to v0.6.20, github.com/bborbe/errors to v1.7.3, github.com/bborbe/http to v1.29.1, github.com/bborbe/kafka to v1.30.6, github.com/bborbe/log to v1.7.12, github.com/bborbe/metrics to v0.6.18, github.com/bborbe/run to v1.13.2, github.com/bborbe/sentry to v1.11.3, github.com/bborbe/service to v1.12.4, github.com/bborbe/time to v1.27.32, github.com/bborbe/validation to v1.5.14

## v0.15.4

- chore: update Go to 1.27.5 and cel.dev/cel-go to v0.33.4, github.com/bborbe/agent to v0.151.0, github.com/bborbe/errors to v1.7.2, github.com/bborbe/http to v1.29.0, github.com/bborbe/run to v1.13.1, github.com/bborbe/sentry to v1.11.2, github.com/bborbe/service to v1.12.3, github.com/bborbe/time to v1.27.31, github.com/onsi/ginkgo/v2 to v2.36.0, github.com/onsi/gomega to v1.45.0, k8s.io/apiextensions-apiserver to v0.39.0-alpha.0, k8s.io/apimachinery to v0.39.0-alpha.0, k8s.io/client-go to v0.39.0-alpha.0

## v0.15.3

- chore: update github.com/bborbe/agent to v0.150.0, github.com/bborbe/cqrs to v0.6.19, github.com/bborbe/errors to v1.7.1, github.com/bborbe/http to v1.28.3, github.com/bborbe/kafka to v1.30.5, github.com/bborbe/log to v1.7.10, github.com/bborbe/metrics to v0.6.16, github.com/bborbe/run to v1.13.0, github.com/bborbe/sentry to v1.11.1, github.com/bborbe/service to v1.12.2, github.com/bborbe/time to v1.27.30, github.com/bborbe/validation to v1.5.13, github.com/onsi/ginkgo/v2 to v2.35.0

## v0.15.2

- chore: remove stale vulnerability ignore IDs that no longer apply

## v0.15.1

- fix: refuse to publish a task whose frontmatter pairs `mode: interactive` with a role other than `human` or `manager`; the supervisor forces that pair to headless, so the declared mode was silently ignored. An explicitly null `role` is refused exactly like an absent one, since it resolves to `agent` the same way; non-string role shapes (int, bool, list) still impose no constraint.

## v0.15.0

- feat: add a `check-task-link` gate that fails a PR whose body carries no `Task: <task_identifier>` line

## v0.14.4

- fix: install Trivy from a pinned, checksum-verified release tarball instead of the apt-repo route that needed the removed `apt-key` helper

## v0.14.3

- chore: update go module dependencies to go 1.27.4, keeping `k8s.io/apiextensions-apiserver` as the import path and aligning `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc` at v1.47.0

## v0.14.2

- chore: restate the do-not-merge contract in the gate workflow

## v0.14.1

- fix: seed `phase: planning` on every materialized row alongside `status` and `page_type`, so the executor's spawn gate and the controller's redrive sweep pick the row up instead of skipping a task with no `phase` key

## v0.14.0

- feat: build the image inside a cluster via `make build BUILD_TARGET=<cluster>`

## v0.13.5

- chore: update github.com/bborbe/agent to v0.131.0, github.com/bborbe/cqrs to v0.6.14, github.com/bborbe/errors to v1.6.5, github.com/bborbe/http to v1.26.31, github.com/bborbe/kafka to v1.29.1, github.com/bborbe/run to v1.11.5, github.com/bborbe/sentry to v1.10.6, sigs.k8s.io/structured-merge-diff/v7 to v7.0.1

## v0.13.4

- chore: update github.com/bborbe/agent to v0.114.0, github.com/bborbe/kafka to v1.28.5, github.com/bborbe/log to v1.7.5, github.com/bborbe/metrics to v0.6.8, github.com/bborbe/service to v1.11.1, github.com/bborbe/time to v1.27.18

## v0.13.3

- chore: update Go to 1.27.3 and github.com/bborbe/agent to v0.112.0, github.com/bborbe/kafka to v1.28.4, github.com/bborbe/sentry to v1.10.5, github.com/bborbe/service to v1.11.0, github.com/bborbe/time to v1.27.17

## v0.13.2

- chore: update Go to 1.27.2 and github.com/bborbe/agent to v0.101.0, github.com/bborbe/cqrs to v0.6.12, github.com/bborbe/errors to v1.6.3, github.com/bborbe/http to v1.26.30, github.com/bborbe/kafka to v1.27.1, github.com/bborbe/log to v1.7.4, github.com/bborbe/metrics to v0.6.7, github.com/bborbe/run to v1.11.2, github.com/bborbe/sentry to v1.10.4, github.com/bborbe/service to v1.10.16, github.com/bborbe/time to v1.27.16, github.com/onsi/ginkgo/v2 to v2.33.1, github.com/onsi/gomega to v1.44.0, github.com/prometheus/client_golang to v1.25.0, k8s.io/apiextensions-apiserver to v0.38.0-alpha.2, k8s.io/apimachinery to v0.38.0-alpha.2, k8s.io/client-go to v0.38.0-alpha.2

## v0.13.1

- fix: bump `osv-scanner` to v2.6.0 and `golang.org/x/net` to v0.60.0 so the Linux vulnerability gates stop failing. v2.3.1 pins `golang.org/x/tools` v0.38.0, whose SSA builder aborts with `unexpected expr: *ast.KeyValueExpr` on the promoted-field composite-literal key Go 1.27 permits in the Linux stdlib, so a repo on the old pin passes locally on darwin and fails only in Linux CI. `x/net` v0.58.0 carries `GO-2026-6603/6610/6611/6612/6617`, which fail both `vulncheck` and `trivy`.

## v0.13.0

- feat: render `{{...}}` placeholders inside list-valued `spec.template.frontmatter` entries — `FrontmatterFormatter` now substitutes the string entries of a `[]interface{}` value through the injected `Renderer`, so a Schedule CR can name another recurring task's materialized title (e.g. `"Weekly Review {{current_week}}"`) instead of a literal that goes stale at the next period boundary. Non-string list entries (ints, nested maps) pass through untouched, a token-free list is returned equal to its input, and no CRD or placeholder-set change is needed

## v0.12.2

- fix: bump `go.opentelemetry.io/otel/sdk`, `.../exporters/otlp/otlptrace` and `.../otlptracegrpc` to v1.46.0, clearing GHSA-8wmf-6v46-5gfg and resolving the version skew against `go.opentelemetry.io/otel` (already v1.46.0)
- fix: bump `google.golang.org/grpc` to v1.83.2, clearing CVE-2026-84445 (DoS via malformed RPC requests)

## v0.12.1

- docs: complete spec 017 (hourly recurrence kind) with verification result

## v0.12.0

- feat: add `hourly` recurrence kind to `pkg/schedule` — appended to `AllRecurrenceKinds` (metrics label pre-initialization and the store adapter pick it up automatically); `schedule.Date` gains an `Hour int` field (0-23, zero for date-only construction, consulted only by the hourly period token); `filterInventoryByDate` treats `hourly` as always-fire alongside Daily/Weekly/Monthly/Quarterly/Yearly
- feat: thread the Europe/Berlin civil hour through the hourly tick — `pkg/tick` stamps `schedule.Date.Hour` from the same Berlin-adjusted clock read it already takes, so the publisher can build hour-granular period tokens
- feat: add `hourly` period token to the publisher — `RecurrenceHourly` builds the compact civil-hour token `YYYYMMDDHH` via the new `fmtHourToken` helper (no `PeriodOffset`, matching the CRD rule that keeps offset valid only for Monthly/Quarterly/Yearly), so each civil hour yields a distinct UUID5 identifier and task file; `deferDateFor` names Hourly among the point-shaped kinds (defer_date = fire date)
- feat: Schedule CRD accepts `recurrence: "Hourly"` — enum and field description extended; `periodOffset` stays rejected for Hourly (existing CEL rule unchanged, comment clarified); k8s Go type GoDoc and `docs/architecture.md` enumerate the new kind and its `YYYYMMDDHH` period token

## v0.11.6

- fix: stamp `defer_date` on every published task, computed as the period-start date from the recurrence kind + fire date (Daily/Weekday/OnDate → fire date; Weekly → Monday of the firing ISO week; Monthly/Quarterly/Yearly → 1st of the firing period). Future-dated recurring tasks previously leaked into the dashboard's In Progress/Next views on materialization because the frontmatter carried a future `planned_date` but no `defer_date`; now they surface only on their scheduled day. `defer_date` is force-set after operator keys (not operator-overridable) and does not participate in the UUID5 identifier input.

## v0.11.5

- Bump golang base image to 1.27.1
- Update bborbe/agent, bborbe/errors, bborbe/http, bborbe/kafka, bborbe/metrics, bborbe/sentry, bborbe/service, bborbe/time dependencies
- Migrate cel-go import path to cel.dev/cel-go

## v0.11.4

- fix: `make build` refuses to stamp a version onto a tree that is not that version's tag (`check-version-tag`, escape hatch `ALLOW_UNTAGGED_BUILD=1`). `VERSION` defaults to the newest tag repo-wide, so an operator-run build from an untagged or older tree silently republishes under the newest tag. The guard compares `git describe --exact-match HEAD` against `$(VERSION)` and exits non-zero on mismatch.

## v0.11.3

- chore: update github.com/bborbe/agent to v0.85.1, github.com/bborbe/cqrs to v0.6.10, github.com/bborbe/errors to v1.6.0, github.com/bborbe/http to v1.26.25, github.com/bborbe/kafka to v1.25.11, github.com/bborbe/log to v1.6.25, github.com/bborbe/metrics to v0.6.1, github.com/bborbe/run to v1.10.2, github.com/bborbe/sentry to v1.10.0, github.com/bborbe/service to v1.10.10, github.com/bborbe/time to v1.27.11, github.com/onsi/gomega to v1.43.0, github.com/prometheus/client_model to v0.6.3, k8s.io/apiextensions-apiserver to v0.37.0, k8s.io/apimachinery to v0.37.0, k8s.io/client-go to v0.37.0

## v0.11.2

- chore: update Go to 1.27.0 and github.com/bborbe/agent to v0.82.1, github.com/bborbe/cqrs to v0.6.8, github.com/bborbe/errors to v1.5.20, github.com/bborbe/http to v1.26.24, github.com/bborbe/kafka to v1.25.9, github.com/bborbe/log to v1.6.24, github.com/bborbe/metrics to v0.5.14, github.com/bborbe/run to v1.9.37, github.com/bborbe/sentry to v1.9.26, github.com/bborbe/service to v1.10.9, github.com/bborbe/time to v1.27.10, k8s.io/apiextensions-apiserver to v0.36.4, k8s.io/apimachinery to v0.36.4, k8s.io/client-go to v0.36.4

## v0.11.1

- chore: Bump golangci-lint to v2.13.1 and errcheck to v1.20.0, and run gofmt last in the `format` target so golines wrapping is normalized before the gofmt lint check — fixes Go 1.27 toolchain compatibility

## v0.11.0

- feat: honor `spec.vault` as `TargetVault` on published CreateCommands (octopus controller vaultName routing)

## v0.10.3

- chore(security): update Go to 1.26.6 and update dependencies, fixing GO-2026-6179, GO-2026-6180, GO-2026-5026, GO-2026-5972, GO-2026-6089, GO-2026-6090, GO-2026-6218, CVE-2026-56864, CVE-2026-56865

## v0.10.2

- fix: anchor `PeriodOffset` month/quarter/year shifting in `periodTokenBuilder.Build` to the first of the fire date's month before applying the offset — previously a day-29/30/31 fire date (e.g. `2026-07-31` with `periodOffset: -1`) could normalize past the intended prior period (Go's `AddDate` rolls a nonexistent "June 31" forward into July), producing the wrong period token, a duplicate task, and a suppressed subsequent task via the shared UUID5 identifier.
- fix(deps): bump `google.golang.org/grpc` to v1.82.1 (GHSA-hrxh-6v49-42gf, HIGH — xDS RBAC and HTTP/2 vulnerabilities)

## v0.10.1

- Bump `golang.org/x/text` to v0.39.0 (CVE-2026-56852)

## v0.10.0

- feat: add `RecurrenceOnDate` recurrence kind to `pkg/schedule` — fires on a fixed calendar month+day every year (e.g. birthdays). The kind is appended to `AllRecurrenceKinds`, `Month time.Month` and `Day int` fields are added to `TaskDefinition`, and `filterInventoryByDate` gains a match-fire case. Unknown recurrence kinds in the switch are now skipped with a `glog.Warning` instead of silently always-firing, hardening the always-fire kinds' invariant.
- feat: add `RecurrenceOnDate` period token (`YYYY`) to the publisher — token is the fire date's 4-digit year via `fmtYear`, no `PeriodOffset` applied, matching `Yearly` token shape for once-per-year dedup
- feat: extend Schedule CRD with `recurrence: OnDate`, `month` (1-12) and `day` (1-31) fields — both integers guarded by a CEL rule requiring both when recurrence is `OnDate` and forbidding both otherwise. `Month int` and `Day int` are added to the `ScheduleTrigger` Go type, and the store adapter maps `time.Month(cr.Spec.Schedule.Month)` and `cr.Spec.Schedule.Day` onto `TaskDefinition.Month/.Day`. CEL validation specs and adapter mapping specs added. The existing `periodOffsetOnlyForPeriodKindsRule` already rejects non-zero offset on `OnDate` without modification.

## v0.9.1

- Update Go to 1.26.5 and bump bborbe/agent, cqrs, errors, http, kafka, log, metrics, run, sentry, service, time and transitive dependencies
- Ignore GO-2026-5932 (golang.org/x/crypto/openpgp unmaintained, no fix available) in vulncheck and trivy

## v0.9.0

- feat: add standalone Helm chart in `helm/` (StatefulSet + RBAC + Service + optional Strimzi KafkaUser / Sentry Secret). Restores the in-repo deploy tooling that v0.8.1 removed, now co-located with the binary so the deploy contract (env such as `TOPIC_PREFIX`) lives with the code that defines it. Per-cluster config stays in the quant config repo. Publish with `make helm-publish` to `oci://registry-1.docker.io/bborbe/recurring-task-creator`.

## v0.8.2

- Update bborbe/agent, cqrs, errors, http, kafka, log, metrics, run, sentry, service, time dependencies
- Update google/cel-go and go-openapi/swag transitive dependencies
- Update klauspost/compress, prometheus/procfs, k8s.io/utils indirect dependencies

## v0.8.1

- refactor: converge build to the bborbe/kafka-topic-reader publish-only model — make buca now builds and pushes docker.io/bborbe/recurring-task-creator:$(VERSION); deploy machinery removed.

## v0.8.0

- feat: Bump `github.com/bborbe/agent` v0.70.0 → v0.72.0, `github.com/bborbe/cqrs` v0.5.3 → v0.6.0
- feat: Add explicit `TopicPrefix base.TopicPrefix` config field (`arg:"topic-prefix"`, `env:"TOPIC_PREFIX"`, optional) to both `main.go` and `cmd/run-once/main.go`; Kafka command topics are now built from `TopicPrefix` only (empty means unprefixed, no leading dash) — the existing `Stage`/`STAGE` field is retained unchanged for its other (non-topic) uses
- test: Add golden test proving published command topic literals — `develop-agent-task-v1-request` (dev), `master-agent-task-v1-request` (prod), and `agent-task-v1-request` (empty prefix) — via `factory.CreateCommandSender` wired to the real `github.com/bborbe/kafka/mocks.KafkaSyncProducer` fake
- chore: k8s manifest (`k8s/recurring-task-creator-sts.yaml`) now also sets `TOPIC_PREFIX`; `dev.env`/`prod.env` pin it to `develop`/`master` respectively to keep existing deployments' topic names byte-identical to the previous implicit `STAGE`-derived mapping

## v0.7.0

- feat: stamp `auto_abort_prior: <bool>` onto every published task's frontmatter, mirroring the resolved `TaskDefinition.AutoAbortPrior`. The key is set after operator-supplied frontmatter is merged (so an operator-supplied `auto_abort_prior` cannot override the spec-level value) and before `created_by` is force-set (preserving the provenance invariant). The value is a Go `bool` serialized as a YAML boolean `true`/`false`, never a string. Existing Schedules publish byte-identical task identifiers, titles, and bodies — the only payload change is the added frontmatter key.
- feat: add optional `spec.schedule.autoAbortPrior` boolean on the `Schedule` CRD — an opt-in flag (default `false` when omitted) marking a Schedule whose prior-period instance may be auto-aborted by the downstream task-controller when the next instance materializes. Carried as a `*bool` on `ScheduleTrigger` so unset is distinguishable from explicit `false`, with nil-safe deepcopy and apply-configuration plumbing. The CRD schema declares it as `Type: "boolean"` (no enum, not required), so the API server rejects non-boolean values at `kubectl apply` time. Existing Schedules without the field are unaffected; this is the API-contract layer only — no publishing behavior change yet.
- feat: carry `autoAbortPrior` from the CRD into the domain layer — add a plain `AutoAbortPrior bool` field to `schedule.TaskDefinition`, and have the store adapter (`adaptSchedule`) resolve the CR's `spec.schedule.autoAbortPrior` `*bool` onto it nil-safely (nil → `false`, explicit `false` → `false`, explicit `true` → `true`). Bridges the API contract (prompt 1) to the pure-data `TaskDefinition` the publisher consumes (prompt 3); the schedule layer stays free of Kafka/HTTP/agent imports. No publishing behavior change yet.
- feat: add opt-in `spec.autoAbortPrior` boolean to the `Schedule` CRD (default `false`, optional) and stamp `auto_abort_prior: <bool>` onto every materialized task's frontmatter, mirroring the field. The stamp is set after operator keys and before the force-set `created_by` provenance key. New Schedules are safe by default — no prior instance is auto-aborted unless an operator explicitly sets `autoAbortPrior: true`. The downstream controller-side gate flip ships separately.

## v0.6.1

- chore(deps): migrate to github.com/bborbe/agent v0.70.0 (was github.com/bborbe/agent/lib v0.68.0)

## v0.6.0

- fix: cap `spec.schedule.weekdays` at `maxItems: 7` and rewrite the cross-form no-duplicates CEL rule to a bounded set-size form, so the Kubernetes API server's CEL cost estimator stops rejecting the `Schedule` CRD ("estimated rule cost exceeds budget"); resolves the dev-pod CrashLoopBackOff. Duplicate-day rejection (`[Mon, Monday]`, `[Tue, Tue]`) is unchanged.
- fix: replace structurally-invalid `oneOf{string,array}` on `spec.schedule.weekday` with two type-pure sibling fields — `weekday: string` (7 long-form days, backward-compatible) and `weekdays: []string` (new, 14-value enum, `minItems: 1`) — resolving the dev-pod CrashLoopBackOff caused by the Kubernetes API server rejecting the non-structural CRD schema.
- fix: Replace structurally-invalid oneOf weekday CRD schema with type-pure `weekday` string + new `weekdays` list field; CEL enforces exactly-one-of on Weekday recurrence. Fixes dev-pod CrashLoopBackOff on CRD install.
- feat: widen `spec.schedule.weekday` CRD field to accept a single day string OR a non-empty list of day strings — one `Schedule` CR can now target Mon–Fri instead of five near-identical CRs. Adds 14-value weekday enum (long form `Monday..Sunday` + short form `Mon..Sun`). CEL rules added to reject empty lists (`weekday: []`) and duplicate days including cross-form pairs like `[Mon, Monday]`. Existing single-string CRs are unaffected. Go-side normalization of short forms to `time.Weekday` lands in Prompt 2.
- feat: `spec.schedule.weekday` on the `Schedule` CR now accepts a non-empty list of weekdays in addition to a single string, and accepts short forms (`Mon`..`Sun`) alongside long forms (`Monday`..`Sunday`), freely mixed. A list `[Mon, Wed, Fri]` collapses what used to be three near-identical CRs into one and publishes one task file per matching weekday per ISO week, each with its own per-day period token (`-mon`/`-wed`/`-fri`) and UUID5. Single-string CRs are byte-identical to before (same UUID5, no vault file regeneration). Empty lists, duplicate days (including cross-form like `[Mon, Monday]`), unknown day strings, and any `weekday` on a non-`Weekday` recurrence are rejected at `kubectl apply` time by CRD CEL validation.

## v0.5.0

- refactor: extract `PeriodTokenBuilder` and `TaskIdentifierCreator` interfaces in `pkg/publisher`; introduce strong `type PeriodToken string`. Collapses the 6-parameter `buildTaskIdentifier(ctx, slug, recurrence, date, weekday, periodOffset)` into a 3-parameter `Create(ctx, def, date)` returning `(identifier, periodToken)` in one call — eliminates the previous duplicate period-token computation in `publisher.Publish`. Counterfeiter mocks generated for both interfaces. `factory.CreatePublisher` wires the new dependencies; the public `Publisher` contract is unchanged from a caller perspective. Internal-only — no Schedule CR shape change, no UUID5 input change, identifiers stable.
- feat: add optional `spec.schedule.periodOffset` (int, default 0) on `Schedule` CR — shifts the period-anchored token by N periods. Lets review-style schedules fire on the first day of the next period and name the just-completed period (e.g. `monthly-review` with `periodOffset: -1` firing on 2026-07-01 produces task `Review Month - 2026-06`). The shift also feeds into the UUID5 input, so re-publishing the same `(slug, fire-date, offset)` triple stays idempotent. Only valid for `Monthly` / `Quarterly` / `Yearly`; date-anchored kinds (`Daily` / `Weekly` / `Weekday`) reject non-zero values via a CEL rule. Body placeholders (`{{current_month}}` etc.) still render against the unshifted fire date — only the period-token suffix and the identifier shift.

## v0.4.0

- feat: `/trigger` `date` query parameter is now optional — falls back to the clock's current civil date when missing, empty, or unparseable (via `libtime.ParseDateTimeDefault`).
- refactor: `NewTriggerHandler` switched to the `libhttp.NewErrorHandler` + `NewJSONHandler` + `JSONHandlerFunc` pattern; `CurrentDateTimeGetter` injected for the NOW fallback.
- chore: bump indirect deps (`vault-cli` v0.68.0 → v0.83.0, `sarama`, `fatih/color`, `cel.dev/expr`).

## v0.3.0

- feat!: remove the pre-v0.2.0 kebab-case placeholder aliases (`{{date}}`, `{{iso-week}}`, `{{next-iso-week}}`, `{{month}}`, `{{last-month}}`, `{{quarter}}`, `{{last-quarter}}`, `{{year}}`, `{{last-year}}`). Use the canonical snake_case names introduced in v0.2.0 (`{{current_date}}`, `{{current_week}}`, `{{next_week}}`, `{{current_month}}`, `{{last_month}}`, `{{current_quarter}}`, `{{last_quarter}}`, `{{current_year}}`, `{{last_year}}`). BREAKING CHANGE — Schedule CRs that still use kebab-case names will land literal `{{...}}` strings in their generated task files. Operator must migrate every Schedule CR YAML to the canonical names before deploying this release.

## v0.2.0

- feat: add canonical placeholder names — `{{current_date}}`, `{{current_week}}`, `{{next_week}}`, `{{current_month}}`, `{{next_month}}`, `{{last_month}}`, `{{current_quarter}}`, `{{last_quarter}}`, `{{current_year}}`, `{{next_year}}`, `{{last_year}}`
- feat: add weekday-targeted date placeholders — `{{next_sat_date}}`, `{{next_sun_date}}` (inclusive-today: when today IS the target weekday, return today's date rather than +7)
- refactor: declarative `[]placeholder{name, compute func}` table in `pkg/publisher/placeholders.go`; `SupportedPlaceholders` derives from the table — adding a placeholder is now one row
- refactor: extract `Renderer` interface + `NewRenderer` constructor; `NewPublisher` and `NewFrontmatterFormatter` take the renderer as a constructor dep. Mockable via Counterfeiter (`mocks/publisher-renderer.go`), tested in isolation in `pkg/publisher/placeholders_test.go`
- deprecate: kebab-case alias names — `{{date}}`, `{{iso-week}}`, `{{next-iso-week}}`, `{{month}}`, `{{last-month}}`, `{{quarter}}`, `{{last-quarter}}`, `{{year}}`, `{{last-year}}` — still rendered (alias to new canonical names) but slated for removal in the next minor. Migrate Schedule CR YAMLs at leisure.

## v0.1.0

- feat: render placeholders in operator-supplied string frontmatter values (same closed set as title/body); non-string values pass through unchanged. Enables `planned_date: "{{date}}"` and similar dynamic frontmatter in Schedule CRs.
- refactor: extract `FrontmatterFormatter` interface + `NewFrontmatterFormatter` constructor; `NewPublisher` now takes the formatter as a constructor dependency. Mockable via Counterfeiter (`mocks/publisher-frontmatter-formatter.go`), tested in isolation in `pkg/publisher/frontmatter_test.go`.

## v0.0.2

- bump alpine 3.23 → 3.24 in Dockerfile
- update bborbe/kafka v1.23.2 → v1.25.0 and bborbe/cqrs v0.5.2 → v0.5.3
- update k8s.io/{api,apimachinery,client-go,apiextensions-apiserver} v0.36.1 → v0.36.2
- update cel-go v0.26.0 → v0.28.1, ginkgo v2.29.0 → v2.31.0, gomega v1.41.0 → v1.42.0
- drop stoewer/go-strcase indirect dep; exclude cloud.google.com/go v0.26.0

## v0.0.1

Initial public release.

### Binary

- Kubernetes operator that publishes `task.CreateCommand` Kafka events on a fixed hourly schedule.
- Self-installs the `schedules.task.benjamin-borbe.de` Custom Resource Definition on boot.
- Watches `Schedule` CRs in its own pod namespace via a client-go informer; reads today's tasks from the live cache.
- Six recurrence kinds: `Daily`, `Weekly`, `Weekday`, `Monthly`, `Quarterly`, `Yearly`.
- Per-task deterministic identifier `UUID5("recurring-<slug>-<period-token>")` — safe to re-publish every tick, safe to manual replay, safe to crash-restart.
- Operator-configurable YAML frontmatter via `spec.template.frontmatter` (free-form `map[string]interface{}` on the CRD); publisher seeds `status: in_progress` + `page_type: task` defaults that operators may override, and force-sets `created_by: recurring-task-creator` as provenance.

### HTTP

- `GET /trigger?date=YYYY-MM-DD` — manual replay of the day's publishes; returns per-task JSON summary with error accumulation.
- `GET /healthz`, `GET /readiness`, `GET /metrics`, `GET /setloglevel/{level}`.

### Operability

- Single-replica StatefulSet, non-root pod with read-only root filesystem.
- Hourly tick, `Europe/Berlin` civil date, injectable clock for tests.
- `DRY_RUN` env flag — logs would-be `CreateCommand`s and skips the Kafka send.
- Prometheus counters: per-task publish success/failure; gauge: last-tick timestamp.

### Operator workflow

- Adding / editing / removing a recurring task is `kubectl apply`, not a code release. See `k8s/apis/task.benjamin-borbe.de/v1/testdata/example.yaml`.
