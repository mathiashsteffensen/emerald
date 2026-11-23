# Print Floats like Ruby

Goal: a Float prints as Ruby prints it. Today a whole Float looks like an Integer, so `2 * 1.5` shows `3`.

| Float                | Ruby                | Emerald today      |
| -------------------- | ------------------- | ------------------ |
| `3.0`                | `3.0`               | `3`                |
| `1 / 0.0`            | `Infinity`          | `+Inf`             |
| `-1 / 0.0`           | `-Infinity`         | `-Inf`             |
| `999999999999999.0`  | `999999999999999.0` | `999999999999999`  |
| `1000000000000000.0` | `1.0e+15`           | `1000000000000000` |
| `0.00001`            | `1.0e-05`           | `0.00001`          |

The rule is `flo_to_s` in MRI's `numeric.c`: the shortest digits that round-trip, always with a fraction, and exponent form for very small and very large values.

Scope:

- Two places format a Float, with different Go formats: `floatToS` in `core/float.go` (`to_s`, `inspect`) and `EmeraldValue.Inspect` in `object/emerald_value.go`. Give both one formatter.
- Leave `EmeraldValue.HashKey` as it is; it is not shown to the user.

Done when:

- `to_s`, `inspect`, `puts`, string interpolation and `[3.0].inspect` give the Ruby column for every row.
- `1.5`, `0.0001` and `0.0 / 0.0` (`NaN`) print as they do today.
