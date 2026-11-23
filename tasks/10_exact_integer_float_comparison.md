# Compare Integer with Float exactly

Goal: a comparison between an Integer and a Float gives the mathematically correct answer, as in Ruby. Today `numericSpaceship` in `core/numeric.go` converts the Integer to a Float first, which rounds every Integer above 2^53.

| Expression                                      | Ruby    | Emerald today |
| ----------------------------------------------- | ------- | ------------- |
| `9007199254740993 == 9007199254740992.0`        | `false` | `true`        |
| `9007199254740993 <=> 9007199254740992.0`       | `1`     | `0`           |
| `9007199254740993 > 9007199254740992.0`         | `true`  | `false`       |
| `9007199254740992.0 < 9007199254740993`         | `true`  | `false`       |
| `9223372036854775807 == 9223372036854775808.0`  | `false` | `true`        |
| `9223372036854775807 <=> 9223372036854775808.0` | `-1`    | `0`           |

Scope:

- Change only the two mixed cases of `numericSpaceship`. Every comparison operator of Integer and Float goes through it.
- Follow `rb_integer_float_cmp` in MRI's `bignum.c`: split the Float into its whole part and its fraction. A whole part outside the int64 range decides the result. Otherwise compare the whole part with the Integer as int64, and let the fraction break a tie.

Done when:

- Every row of the table gives the Ruby value.
- `3 == 3.0`, `2 < 2.5`, `1 < (1 / 0.0)` and `1 <=> (0.0 / 0.0)` (`nil`) give the same results as today.
