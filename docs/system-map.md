# System Map

This page has moved. The end-to-end explanation of how a task reaches an agent and comes back lives in the `bborbe/agent` docs:

- [From Vault Task to Agent and Back](https://github.com/bborbe/agent/blob/master/docs/task-to-agent-and-back.md) — one code review followed from the vault task through Kafka and a Kubernetes Job back to the task, naming the repo behind each step
- [Task Flow and Failure Semantics](https://github.com/bborbe/agent/blob/master/docs/task-flow-and-failure-semantics.md) — retries, escalation and failure routing
- [Agent Job Lifecycle](https://github.com/bborbe/agent/blob/master/docs/agent-job-lifecycle.md) — what runs inside a Job, phase by phase
- [Kafka Schema Design](https://github.com/bborbe/agent/blob/master/docs/kafka-schema-design.md) — topic and message shapes

## Where this repo fits

`recurring-task-creator` is one of the **task producers** that feed the shared task pipeline. It turns a Kubernetes `Schedule` custom resource into a `task.CreateCommand` on Kafka; the docs above explain what happens to that task after that.
