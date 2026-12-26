# Changelog

## [Unreleased]

## [0.4.1] - 2026-12-27

Released as `v0.4.1`.

### Fixed

- `Localhost` refuses an IPv6 address whose zone ends in `.localhost`, such as `2001:db8::1%x.localhost`. `HTTPS(Localhost)` took plain http to such an address, which can be anywhere: Go ignores a zone it does not know.

## [0.4.0] - 2026-12-23

Released as `v0.4.0`.

### Added

- `Collector` collects the violations of a `Validate` method that checks many settings with ordinary statements: `Add` with a reason, `Addf` with a formatted message and the reason `INVALID`, and `Check` for the error of a nested check. It keeps the first 100 violations and counts the rest in `Omitted`, as `All` does.
- `HTTPS` accepts https URLs, and http ones on the hosts that its arguments permit (`HTTPS`). `Loopback` permits `localhost` and loopback addresses, and `Localhost` names under `localhost`.
- `NotBlank` rejects empty or whitespace-only strings (`NOT_BLANK`).
- `E164` validates ITU-T E.164 international phone numbers (`E164`).
- `IP` and `CIDR` validate IPv4 and IPv6 addresses without a zone (`IP`) and CIDR prefixes (`CIDR`) using `net/netip`.
- `Currency` validates active uppercase ISO 4217 Table A.1 currency and funds codes (`CURRENCY`), and `Country` validates officially assigned uppercase ISO 3166-1 alpha-2 country codes (`COUNTRY`).
- `Slug` validates lowercase ASCII slugs separated by single hyphens (`SLUG`).
- `SemVer` validates Semantic Versioning 2.0.0 strings without a leading `v` (`SEMVER`).
- `Luhn` validates strings of at least two ASCII digits with the Luhn check-digit algorithm (`LUHN`).
- `JSON` validates RFC 7493 JSON text using `encoding/json/jsontext` (`JSON`).

## [0.3.3] - 2026-12-20

Released as `v0.3.3`.

- Document that `Items`, `MinItems` and `MaxItems` validate `[]E`, so a named slice type such as `type Roles []string` is converted first.

## [0.3.2] - 2026-12-18

Released as `v0.3.2`.

- Give each violation its own `Params` map, so modifying one no longer changes later violations of the same rule.

## [0.3.1] - 2026-12-15

Released as `v0.3.1`.

- Preserve mixed error joins and collect all joined violations.

## [0.3.0] - 2026-12-14

Released as `v0.3.0`.

### Added

- `Violation.Params` holds the variable parts of a message for translators: `count` for `TOO_SHORT`, `TOO_LONG`, `TOO_FEW` and `TOO_MANY`, `min` and `max` for `TOO_SMALL`, `TOO_LARGE` and `OUT_OF_RANGE`, `values` for `ONE_OF` and `index` for `DUPLICATE`. Rules share one map per rule; a passing value allocates nothing more.
- `NewRuleParams` and `FailParams` give custom rules params.

### Changed

- **Behavior change:** `Violation` is no longer comparable, since it holds a map: it cannot be compared with `==` or used as a map key, and `slices.Equal` on violations no longer compiles; use `slices.EqualFunc` or `reflect.DeepEqual`. Unkeyed composite literals `veto.Violation{field, reason, message}` must use field names.

## [0.2.0] - 2026-12-14

Released as `v0.2.0`.

### Added

- `Error.Unwrap` returns each violation as an error with a `Field` method, so a caller can report violations one by one without importing veto.
- `NewRule(reason, message, ok)` builds a rule from a predicate and checks the reason and message when the rule is created, so a malformed reason panics at definition instead of on the first invalid input. `Fail` is unchanged.
- `Items(rules...)` is a slice rule that validates every element like `Each`, so element checks compose with other rules in `Field`, `Check` and `Optional`.
- `MinItems[E](n)` rejects a slice with fewer than n elements with the reason `TOO_FEW`.

### Changed

- The documentation of `Required` states more prominently that a string of spaces passes.
- Messages from `Min`, `Max`, `Between` and `OneOf` write durations as they are usually typed, such as `24h` and `1h30m` instead of `24h0m0s` and `1h30m0s`.

### Fixed

- `Min`, `Max` and `Between` reject NaN, which every comparison let through.

## [0.1.0] - 2026-12-10

Released as `v0.1.0`.

### Added

- Validate Go values with typed rules and collect ordered field violations with nested paths.
- Provide built-in checks for comparable and ordered values, strings, and slices.
- Report violations through trans on HTTP and gRPC, and use the same validation contract with conf.
