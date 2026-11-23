# Make Integer division floor like Ruby

Goal: Integer divided by Integer gives an Integer, rounded toward negative infinity. Today a division with a remainder gives a Float.

| Expression | Ruby | Emerald today |
| ---------- | ---- | ------------- |
| `5 / 2`    | `2`  | `2.5`         |
| `-7 / 2`   | `-4` | `-3.5`        |
| `7 / -2`   | `-4` | `-3.5`        |
| `5 / 2.0`  | `2.5`| `2.5`         |

Scope:

- Change the Integer branch of `numericDivide` in `core/numeric.go`. Go's `/` rounds toward zero, so adjust the quotient when the remainder is not zero and the signs differ.
- The test `dividing with remainder` in `core/integer_test.go` pins `5/2` as `2.5`. Change it to `2`.

Done when:

- Every row of the table gives the Ruby value.
- `6 / 3` still gives `2`.
