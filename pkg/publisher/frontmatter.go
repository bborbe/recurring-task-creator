// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package publisher

import (
	"context"
	"time"

	lib "github.com/bborbe/agent"

	"github.com/bborbe/recurring-task-creator/pkg/schedule"
)

//counterfeiter:generate -o ../../mocks/publisher-frontmatter-formatter.go --fake-name PublisherFrontmatterFormatter . FrontmatterFormatter

// FrontmatterFormatter builds the YAML frontmatter stamped onto every
// published task. The formatter is the single seam between operator-
// supplied frontmatter (from `Schedule.spec.template.frontmatter`) and
// the wire-level `task.CreateCommand.Frontmatter` payload: it seeds
// published-author defaults, renders placeholder tokens in string
// values and in the string entries of list values via the publisher's
// closed placeholder set, merges operator keys (which may override the
// defaults), and force-sets the provenance
// key `created_by: recurring-task-creator` last so a Schedule CR cannot
// impersonate a different author.
type FrontmatterFormatter interface {
	// Format returns the frontmatter for one published task. String
	// values in `operator` are rendered through the same placeholder
	// substitution as title/body (`{{date}}`, `{{iso-week}}`, etc.), and
	// the string entries of list values (`[]interface{}`, the shape a
	// CR/YAML list arrives as) are rendered the same way. Other
	// non-string values — ints, maps, and non-string list entries — pass
	// through unchanged. `slug` and `date` parameterize the placeholder render; `date` is
	// the Berlin civil date the task fires for (the publisher converts
	// wall-clock once at the tick boundary).
	//
	// `recurrence` drives the computed `defer_date` stamp: the earliest
	// date the task should surface. Point-shaped kinds (Daily, Weekday,
	// OnDate, Hourly) defer to the fire date itself; span-shaped kinds defer to the
	// start of their period — Monday of the firing ISO week for Weekly, 1st
	// of the firing month/quarter/year for the period-anchored kinds.
	// PeriodOffset is NOT applied (the offset=-1 review schedules fire
	// throughout the period they review, so the firing period's start is
	// the correct surface date). `defer_date` is stamped AFTER operator
	// keys are merged, and only when the operator supplied none — an
	// absent key or an empty string. A non-empty operator-supplied
	// `defer_date` is preserved verbatim, so a Schedule template may pin a
	// datetime (e.g. `2026-03-19T16:00:00+01:00`) that a consuming tick
	// parses as-is. It is set BEFORE `auto_abort_prior`/`created_by` are
	// force-set. The computed value is an ISO "YYYY-MM-DD" string.
	//
	// `phase` is seeded to "planning" alongside `status` and `page_type`, so
	// operator keys may override it (the same treatment `status` gets). The
	// seed value is a member of both consumer allow-lists —
	// agent-task-executor's default trigger phases
	// (`pkg/handler/task_event_handler.go`) and agent-task-controller's
	// `redriveTriggerPhases` (`pkg/redrive/redrive_sweep.go`) — which is what
	// makes a freshly materialized row runnable. A row with no `phase` key, or
	// one outside those sets, is never picked up by either consumer.
	//
	// `autoAbortPrior` is stamped onto the result as the
	// `auto_abort_prior` key, AFTER operator keys are merged (so an
	// operator-supplied `auto_abort_prior` cannot override the spec-level
	// value) and BEFORE `created_by` is force-set (so `created_by` stays
	// the last provenance key). The value is a Go bool serialized as a
	// YAML boolean true/false.
	//
	// A contradictory `mode`/`role` pair — `mode: interactive` with a role
	// other than `human` or `manager`, including an absent role — is
	// refused with a non-nil error and a nil map, before defaults are
	// seeded, operator keys are merged, or anything is rendered.
	Format(
		operator lib.TaskFrontmatter,
		slug string,
		date schedule.Date,
		autoAbortPrior bool,
		recurrence schedule.RecurrenceKind,
	) (lib.TaskFrontmatter, error)
}

// NewFrontmatterFormatter returns the default FrontmatterFormatter that
// renders string-valued frontmatter and the string entries of
// list-valued frontmatter via the injected Renderer (same placeholder
// semantics as title/body). Stateless: safe to construct once and share
// across goroutines.
func NewFrontmatterFormatter(renderer Renderer) FrontmatterFormatter {
	return &frontmatterFormatter{renderer: renderer}
}

type frontmatterFormatter struct {
	renderer Renderer
}

// Format renders the frontmatter for one published task, refusing a
// contradictory `mode`/`role` pair before defaults, merging, or rendering.
// On refusal it returns a nil map and the error.
//
// Format's frozen signature carries no context. The mode/role rule is a
// pure in-memory check, so context.TODO() is used rather than
// context.Background(), which docs/dod.md bans in business logic.
func (f *frontmatterFormatter) Format(
	operator lib.TaskFrontmatter,
	slug string,
	date schedule.Date,
	autoAbortPrior bool,
	recurrence schedule.RecurrenceKind,
) (lib.TaskFrontmatter, error) {
	if err := (ModeRoleRule{Slug: slug, Frontmatter: operator}).Validate(context.TODO()); err != nil {
		return nil, err
	}
	out := lib.TaskFrontmatter{
		"status":    "in_progress",
		"page_type": "task",
		"phase":     "planning",
	}
	for k, v := range operator {
		if list, ok := v.([]interface{}); ok {
			out[k] = f.renderList(list, slug, date)
			continue
		}
		if s, ok := v.(string); ok {
			out[k] = f.renderer.Render(s, slug, date)
			continue
		}
		out[k] = v
	}
	if supplied, ok := out["defer_date"]; !ok || supplied == "" {
		out["defer_date"] = deferDateFor(recurrence, date)
	}
	out["auto_abort_prior"] = autoAbortPrior
	out["created_by"] = "recurring-task-creator"
	return out, nil
}

// renderList renders the string entries of a flat list frontmatter value
// through the same placeholder substitution as scalar string values,
// preserving every non-string entry (and its type) unchanged. The result
// is always a []interface{} — the shape a CR/YAML list arrives as and the
// shape callers assert against. Nested maps and lists-of-lists are
// deliberately NOT recursed into: operator frontmatter lists in use are
// flat lists of scalars. Pure function of its inputs plus the renderer.
func (f *frontmatterFormatter) renderList(
	list []interface{},
	slug string,
	date schedule.Date,
) []interface{} {
	out := make([]interface{}, len(list))
	for i, entry := range list {
		if s, ok := entry.(string); ok {
			out[i] = f.renderer.Render(s, slug, date)
			continue
		}
		out[i] = entry
	}
	return out
}

// deferDateFor returns the period-start date for a (recurrence, date) pair,
// as an ISO "YYYY-MM-DD" string. Point-shaped kinds (Daily, Weekday, OnDate,
// Hourly) defer to the fire date itself; span-shaped kinds defer to the
// start of their period — Monday of the firing ISO week for Weekly, 1st of
// the firing month/quarter/year for the period-anchored kinds. PeriodOffset
// is intentionally NOT applied: the offset=-1 review schedules fire
// throughout the period they review, so the firing period's start is the
// correct surface date. Pure function of its inputs — no clock access, so
// the publisher's byte-identical payload invariant holds.
func deferDateFor(recurrence schedule.RecurrenceKind, date schedule.Date) string {
	t := date.Time()
	switch recurrence {
	case schedule.RecurrenceDaily,
		schedule.RecurrenceWeekday,
		schedule.RecurrenceOnDate,
		schedule.RecurrenceHourly:
		return fmtDate(date.Year, int(date.Month), date.Day)
	case schedule.RecurrenceWeekly:
		return fmtDateT(mondayOfISOWeek(t))
	case schedule.RecurrenceMonthly:
		return fmtDate(t.Year(), int(t.Month()), 1)
	case schedule.RecurrenceQuarterly:
		q := quarterOf(t.Month())
		firstMonth := time.Month((q-1)*3 + 1)
		return fmtDate(t.Year(), int(firstMonth), 1)
	case schedule.RecurrenceYearly:
		return fmtDate(t.Year(), 1, 1)
	default:
		return fmtDate(date.Year, int(date.Month), date.Day)
	}
}

// mondayOfISOWeek returns the Monday of the ISO week containing t.
func mondayOfISOWeek(t time.Time) time.Time {
	// Go's Weekday: Sunday=0 .. Saturday=6. ISO weeks start Monday.
	// Days since Monday = (weekday - Monday + 7) % 7.
	daysSinceMonday := (int(t.Weekday()) - int(time.Monday) + 7) % 7
	return t.AddDate(0, 0, -daysSinceMonday)
}
