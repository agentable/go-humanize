# go-humanize

A single Go package for deterministic English display text. Use the README for
caller examples, the API spec for observable output, and the design spec for
package boundaries. [README](README.md) · [API](SPECS/00-formatting.md) · [Design](SPECS/30-design-decisions.md)

## Agent operating rules

- Read the owning formatter, its public tests, and the relevant spec before
  changing behavior.
- Keep changes within this package. Consult relevant reference implementations
  when evaluating a new design or changing a rounding or unit boundary.
- Reproduce changes through the public API. Keep regression tests in the
  relevant domain and use table-driven standard library assertions.
- Preserve release-script regression tests. They use local Git fixtures and
  exercise atomic push behavior without interacting with origin.

## Commands

| Command | Purpose |
| --- | --- |
| `task deps:update` | Update and tidy module dependencies |
| `task test` | Run race-enabled formatter and release-script tests |
| `task lint` | Run the pinned Go linter and check module tidiness |
| `task verify` | Run dependency, format, vet, lint, race, and vulnerability checks |
| `task bench` | Measure formatter allocations and throughput |

## Design and implementation

- Follow the toolchain in `go.mod`, use standard-library imports, one package, and pure
  formatting functions that return strings on all inputs.
- Keep formatter ownership in `bytes.go`, `duration.go`, `relative.go`,
  `number.go`, `ordinal.go`, `percent.go`, and `count.go`. Share behavior only
  when both callers have the same rule, such as the two byte scales.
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

## References and skills

- Compare byte and time behavior against the Go, Python, and PHP references.
  [Go](.references/go-humanize/) · [Python](.references/humanize/) · [PHP](.references/php-humanizer/)
- Use the writing skills for the corresponding documentation surface.
  [Agent guide](.agents/skills/agent-md-writing/) · [README](.agents/skills/readme-writing/) · [Specs](.agents/skills/spec-writing/)
- Use Go best practices and TDD guidance for implementation and behavioral
  coverage. [Go practices](.agents/skills/go-best-practices/) · [TDD](.agents/skills/tdd-implementing/)
