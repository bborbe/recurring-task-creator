// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package publisher_test

import (
	"time"

	lib "github.com/bborbe/agent"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gopkg.in/yaml.v3"

	"github.com/bborbe/recurring-task-creator/pkg/publisher"
	"github.com/bborbe/recurring-task-creator/pkg/schedule"
)

var _ = Describe("FrontmatterFormatter", func() {
	var (
		f    publisher.FrontmatterFormatter
		date schedule.Date
	)
	BeforeEach(func() {
		f = publisher.NewFrontmatterFormatter(publisher.NewRenderer())
		date = schedule.NewDate(2026, time.June, 20)
	})

	Describe("defaults + provenance", func() {
		It("seeds status=in_progress and page_type=task when operator supplies nothing", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{},
				"test-slug",
				date,
				false,
				schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("status", "in_progress"))
			Expect(fm).To(HaveKeyWithValue("page_type", "task"))
			Expect(fm).To(HaveKeyWithValue("phase", "planning"))
			Expect(fm).To(HaveKeyWithValue("created_by", "recurring-task-creator"))
			Expect(fm).To(HaveKeyWithValue("auto_abort_prior", false))
			Expect(fm).To(HaveKeyWithValue("defer_date", "2026-06-20"))
			Expect(fm).To(HaveLen(6))
		})

		It("force-sets created_by even when operator tries to override it", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{"created_by": "impersonator"},
				"test-slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("created_by", "recurring-task-creator"))
		})

		It("lets operator override status + page_type defaults", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{"status": "draft", "page_type": "log"},
				"test-slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("status", "draft"))
			Expect(fm).To(HaveKeyWithValue("page_type", "log"))
			Expect(fm).To(HaveKeyWithValue("created_by", "recurring-task-creator"))
		})
	})

	Describe("phase stamp", func() {
		It("stamps phase=planning, a value inside both consumer allow-lists", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{},
				"slug",
				date,
				false,
				schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			// "planning" is a member of agent-task-executor's default trigger
			// phases ({planning, execution, ai_review} —
			// pkg/handler/task_event_handler.go:33-37) and of
			// agent-task-controller's redriveTriggerPhases
			// (pkg/redrive/redrive_sweep.go:29). A row with no phase, or one
			// outside those sets, is never picked up by either consumer.
			Expect(fm).To(HaveKeyWithValue("phase", "planning"))
		})

		It("lets the operator override the phase default", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{"phase": "todo"},
				"slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("phase", "todo"))
		})
	})

	Describe("auto_abort_prior stamp", func() {
		It("stamps auto_abort_prior=false when the flag is false", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{},
				"slug",
				date,
				false,
				schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("auto_abort_prior", false))
		})

		It("stamps auto_abort_prior=true when the flag is true", func() {
			fm, err := f.Format(lib.TaskFrontmatter{}, "slug", date, true, schedule.RecurrenceDaily)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("auto_abort_prior", true))
		})

		It("ignores an operator-supplied auto_abort_prior; spec-level value wins", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{"auto_abort_prior": true},
				"slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("auto_abort_prior", false))
		})

		It("force-sets created_by last, after auto_abort_prior", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{
					"auto_abort_prior": true,
					"created_by":       "impersonator",
				},
				"slug", date, true, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("auto_abort_prior", true))
			Expect(fm).To(HaveKeyWithValue("created_by", "recurring-task-creator"))
		})

		It("auto_abort_prior round-trips through YAML as a boolean, not a string", func() {
			fm, err := f.Format(lib.TaskFrontmatter{}, "slug", date, true, schedule.RecurrenceDaily)
			Expect(err).NotTo(HaveOccurred())
			raw, err := yaml.Marshal(map[string]interface{}(fm))
			Expect(err).NotTo(HaveOccurred())
			var back map[string]interface{}
			Expect(yaml.Unmarshal(raw, &back)).To(Succeed())
			v, ok := back["auto_abort_prior"]
			Expect(ok).To(BeTrue())
			_, isString := v.(string)
			Expect(isString).To(BeFalse(), "auto_abort_prior must not round-trip as a string")
			Expect(v).To(Equal(true))
		})
	})

	Describe("defer_date stamp", func() {
		DescribeTable(
			"stamps the period-start date per recurrence kind",
			func(kind schedule.RecurrenceKind, want string) {
				fm, err := f.Format(lib.TaskFrontmatter{}, "slug", date, false, kind)
				Expect(err).NotTo(HaveOccurred())
				Expect(fm).To(HaveKeyWithValue("defer_date", want))
			},
			Entry("daily → fire date", schedule.RecurrenceDaily, "2026-06-20"),
			Entry("weekday → fire date", schedule.RecurrenceWeekday, "2026-06-20"),
			Entry("ondate → fire date", schedule.RecurrenceOnDate, "2026-06-20"),
			Entry("hourly → fire date", schedule.RecurrenceHourly, "2026-06-20"),
			Entry(
				"weekly → Monday of the firing ISO week",
				schedule.RecurrenceWeekly,
				"2026-06-15",
			),
			Entry("monthly → 1st of firing month", schedule.RecurrenceMonthly, "2026-06-01"),
			Entry("quarterly → 1st of firing quarter", schedule.RecurrenceQuarterly, "2026-04-01"),
			Entry("yearly → 1st of firing year", schedule.RecurrenceYearly, "2026-01-01"),
		)

		It(
			"preserves an operator-supplied defer_date; the computed value does not override it",
			func() {
				fm, err := f.Format(
					lib.TaskFrontmatter{"defer_date": "1999-01-01"},
					"slug", date, false, schedule.RecurrenceMonthly,
				)
				Expect(err).NotTo(HaveOccurred())
				Expect(fm).To(HaveKeyWithValue("defer_date", "1999-01-01"))
			},
		)

		It("preserves an operator-supplied datetime defer_date verbatim", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{"defer_date": "2026-03-19T16:00:00+01:00"},
				"slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("defer_date", "2026-03-19T16:00:00+01:00"))
		})

		It("stamps the computed date when the template supplies an empty defer_date", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{"defer_date": ""},
				"slug", date, false, schedule.RecurrenceMonthly,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("defer_date", "2026-06-01"))
		})

		It("defer_date round-trips through YAML as a date string, not a bool", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{},
				"slug",
				date,
				false,
				schedule.RecurrenceMonthly,
			)
			Expect(err).NotTo(HaveOccurred())
			raw, err := yaml.Marshal(map[string]interface{}(fm))
			Expect(err).NotTo(HaveOccurred())
			var back map[string]interface{}
			Expect(yaml.Unmarshal(raw, &back)).To(Succeed())
			v, ok := back["defer_date"]
			Expect(ok).To(BeTrue())
			_, isString := v.(string)
			Expect(isString).To(BeTrue(), "defer_date must round-trip as a string")
			Expect(v).To(Equal("2026-06-01"))
		})

		It("a supplied datetime defer_date round-trips through YAML and parses as RFC3339", func() {
			const pinned = "2026-03-19T16:00:00+01:00"
			fm, err := f.Format(
				lib.TaskFrontmatter{"defer_date": pinned},
				"slug",
				date,
				false,
				schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			raw, err := yaml.Marshal(map[string]interface{}(fm))
			Expect(err).NotTo(HaveOccurred())
			var back map[string]interface{}
			Expect(yaml.Unmarshal(raw, &back)).To(Succeed())
			v, ok := back["defer_date"]
			Expect(ok).To(BeTrue())
			s, isString := v.(string)
			Expect(isString).To(BeTrue(), "defer_date must round-trip as a string")
			Expect(s).To(Equal(pinned))
			parsed, err := time.Parse(time.RFC3339, s)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed.Format(time.RFC3339)).To(Equal(pinned))
		})

		It("weekly fires on a Sunday and defers to the Monday of the same ISO week", func() {
			// 2026-06-21 (Sun) is in ISO week 2026W25, whose Monday is 2026-06-15.
			sun := schedule.NewDate(2026, time.June, 21)
			fm, err := f.Format(
				lib.TaskFrontmatter{},
				"slug",
				sun,
				false,
				schedule.RecurrenceWeekly,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("defer_date", "2026-06-15"))
		})
	})

	Describe("placeholder rendering in string values", func() {
		DescribeTable(
			"every supported placeholder renders",
			func(key, placeholder, expected string) {
				fm, err := f.Format(
					lib.TaskFrontmatter{key: placeholder},
					"test-slug", date, false, schedule.RecurrenceDaily,
				)
				Expect(err).NotTo(HaveOccurred())
				Expect(fm).To(HaveKeyWithValue(key, expected))
			},
			Entry("date", "planned_date", "{{current_date}}", "2026-06-20"),
			Entry("iso-week", "period_week", "{{current_week}}", "2026W25"),
			Entry("next-iso-week", "next_week", "{{next_week}}", "2026W26"),
			Entry("month", "period_month", "{{current_month}}", "2026-06"),
			Entry("last-month", "previous_month", "{{last_month}}", "2026-05"),
			Entry("quarter", "period_quarter", "{{current_quarter}}", "2026Q2"),
			Entry("last-quarter", "previous_quarter", "{{last_quarter}}", "2026Q1"),
			Entry("year", "period_year", "{{current_year}}", "2026"),
			Entry("last-year", "previous_year", "{{last_year}}", "2025"),
		)

		It("substitutes inside longer strings, not just bare placeholders", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{"note": "due by {{current_date}} (week {{current_week}})"},
				"test-slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("note", "due by 2026-06-20 (week 2026W25)"))
		})

		It("leaves strings without placeholders unchanged", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{"assignee": "alice", "category": "ops"},
				"test-slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("assignee", "alice"))
			Expect(fm).To(HaveKeyWithValue("category", "ops"))
		})

		It("passes non-string values through unchanged (int, slice, map)", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{
					"priority": 4,
					"goals":    []interface{}{"[[Goal A]]", "[[Goal B]]"},
					"meta":     map[string]interface{}{"nested": "value"},
				},
				"test-slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("priority", 4))
			Expect(fm).To(HaveKeyWithValue("goals", []interface{}{"[[Goal A]]", "[[Goal B]]"}))
			Expect(fm).To(HaveKeyWithValue("meta", map[string]interface{}{"nested": "value"}))
		})
	})

	Describe("placeholder rendering in list entries", func() {
		It(
			"renders a token-bearing string entry and leaves a token-free sibling untouched",
			func() {
				fm, err := f.Format(
					lib.TaskFrontmatter{
						"depends_on": []interface{}{
							"Weekly Review {{current_week}}",
							"[[Standup]]",
						},
					},
					"test-slug", date, false, schedule.RecurrenceDaily,
				)
				Expect(err).NotTo(HaveOccurred())
				Expect(fm).To(HaveKeyWithValue(
					"depends_on",
					[]interface{}{"Weekly Review 2026W25", "[[Standup]]"},
				))
			},
		)

		It("renders only the token-bearing entry of a mixed list, preserving other types", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{
					"goals": []interface{}{"[[Goal {{current_month}}]]", "[[Goal B]]", 7},
				},
				"test-slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			v, ok := fm["goals"]
			Expect(ok).To(BeTrue())
			list, ok := v.([]interface{})
			Expect(ok).To(BeTrue(), "list value must stay a []interface{}")
			Expect(list).To(HaveLen(3))
			Expect(list[0]).To(Equal("[[Goal 2026-06]]"))
			Expect(list[1]).To(Equal("[[Goal B]]"))
			Expect(list[2]).To(Equal(7))
			_, isInt := list[2].(int)
			Expect(isInt).To(BeTrue(), "non-string entry must keep its original type")
		})

		It("returns a token-free list equal to its input (backwards compatibility)", func() {
			// The lock is on the Format output, not a YAML round-trip: an
			// operator list with no placeholder must come out byte-identical.
			input := []interface{}{"[[Goal A]]", "[[Goal B]]"}
			fm, err := f.Format(
				lib.TaskFrontmatter{"goals": input},
				"test-slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue("goals", input))
		})

		It("renders a list entry inside a longer string, not just bare placeholders", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{
					"related": []interface{}{"Review {{current_quarter}} planning"},
				},
				"test-slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).To(HaveKeyWithValue(
				"related",
				[]interface{}{"Review 2026Q2 planning"},
			))
		})

		It("rendered list survives a YAML round-trip", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{
					"depends_on": []interface{}{"Weekly Review {{current_week}}", "[[Standup]]"},
				},
				"test-slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			raw, err := yaml.Marshal(map[string]interface{}(fm))
			Expect(err).NotTo(HaveOccurred())
			var back map[string]interface{}
			Expect(yaml.Unmarshal(raw, &back)).To(Succeed())
			v, ok := back["depends_on"]
			Expect(ok).To(BeTrue())
			list, ok := v.([]interface{})
			Expect(ok).To(BeTrue(), "list must round-trip as a list")
			Expect(list).To(Equal([]interface{}{"Weekly Review 2026W25", "[[Standup]]"}))
		})
	})

	Describe("determinism", func() {
		It("same input on a second call produces an equal map", func() {
			input := lib.TaskFrontmatter{
				"planned_date": "{{current_date}}",
				"priority":     4,
				"assignee":     "alice",
			}
			fm1, err1 := f.Format(input, "test-slug", date, false, schedule.RecurrenceDaily)
			Expect(err1).NotTo(HaveOccurred())
			fm2, err2 := f.Format(input, "test-slug", date, false, schedule.RecurrenceDaily)
			Expect(err2).NotTo(HaveOccurred())
			Expect(fm1).To(Equal(fm2))
		})
	})

	Describe("mode/role guard", func() {
		It("refuses an interactive mode with no role and returns a nil map", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{"mode": "interactive"},
				"shutdown-k3s", date, false, schedule.RecurrenceDaily,
			)
			Expect(fm).To(BeNil())
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("shutdown-k3s"))
		})

		It("accepts an interactive mode paired with a human role, keys unchanged", func() {
			fm, err := f.Format(
				lib.TaskFrontmatter{"mode": "interactive", "role": "human"},
				"test-slug", date, false, schedule.RecurrenceDaily,
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(fm).NotTo(BeNil())
			Expect(fm).To(HaveKeyWithValue("mode", "interactive"))
			Expect(fm).To(HaveKeyWithValue("role", "human"))
		})
	})
})
