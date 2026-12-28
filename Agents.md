# go-humanize

Keep `humanize` a single, standard-library package for deterministic English
display text. Start with the [upload example](README.md) and the
[formatting contract](SPECS/00-formatting.md).

## Change a formatter

1. Read the formatter, its public tests, and the rules for
   [quantities](SPECS/10-quantities.md) or [elapsed time](SPECS/20-elapsed-time.md).
2. Reproduce the behavior through the public API. Compare reference implementations
   for a new design or a change to rounding or unit boundaries.
3. Keep the fix and its table-driven regression test with the formatter.
   Use standard-library assertions. Check the affected examples and spec.
4. During development, run only focused checks for the affected packages or test cases. Run the full test suite and verification with `task verify` only at the end of the task, before reporting completion. Preserve the release-script tests.
   They exercise atomic pushes against disposable local Git repositories.

## Commands

[`task help`](Taskfile.yml) lists the available tasks. `task fmt:check` checks
formatting without rewriting Go files.

| Command | Purpose |
| --- | --- |
| `go test -run '^Example' .` | Check all public examples |
| `task test` | Run formatter and release-script tests with the race detector |
| `task lint` | Run the pinned Go linter and check module tidiness |
| `task verify` | Tidy the module and format code, then run vet, lint, race tests, and vulnerability checks |
| `task bench` | Measure formatter allocations and throughput |
| `task deps:update` | Update and tidy module dependencies |

## Design and implementation

- Follow [go.mod](go.mod) and the [package design](SPECS/30-design-decisions.md).
  Keep functions pure and return strings for all inputs. Share behavior only
  when both callers follow the same rule, as the two byte scales do.
- Keep byte arithmetic exact on `int64` inputs and round the shortest decimal
  representation of a percent fraction. Preserve the boundary tests when
  changing either.
- Keep the reference time explicit in relative-time calls. Use fixed test
  times and include cutovers, negative values, special floats, and integer
  extrema where relevant.
- Give each new formatter a concrete caller, public contract tests, and a
  Go example. Keep the surface free of parsers, locale data, formatting
  options, unused helpers, and policy-only test gates.

Report dependency defects in `reports/<dependency-name>.md` with the version,
trigger, expected and actual behavior, and relevant output. Keep dependent
changes on hold until the upstream behavior is resolved.

## References

- Compare byte and time behavior against the Go, Python, and PHP references.
  [Go](.references/go-humanize/) · [Python](.references/humanize/) · [PHP](.references/php-humanizer/)

## Agent skills

| Skill | When to use |
| --- | --- |
| [code-simplifying](.agents/skills/code-simplifying/SKILL.md) | Simplify names and control flow without changing behavior. |
| [modernizing](.agents/skills/modernizing/SKILL.md) | Use language and standard library features supported by the module's Go version. |
| [go-best-practices](.agents/skills/go-best-practices/SKILL.md) | Check Go naming, error handling, interfaces, and tests. |
| [code-review](.agents/skills/code-review/SKILL.md) | Review the diff for correctness, regressions, and missing tests. |
