# veto

veto validates Go values with plain functions and collects field violations.

## Benchmarks

Five fields using Required, MaxRunes, OneOf, Each and Email, among other
rules. Apple M4, Go 1.27.3, median of 10 runs.

| Request | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Valid | 45.91 | 0 | 0 |
| Invalid | 279.05 | 1,016 | 21 |
