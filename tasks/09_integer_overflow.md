# Keep Integer arithmetic correct past int64

Goal: Integer arithmetic outside the int64 range gives the correct value, as in Ruby, where an Integer has no size limit. Today it wraps without an error.

| Expression                | Ruby                   | Emerald today          |
| ------------------------- | ---------------------- | ---------------------- |
| `9223372036854775807 + 1` | `9223372036854775808`  | `-9223372036854775808` |
| `9223372036854775807 * 2` | `18446744073709551614` | `-2`                   |
| `-9223372036854775807 - 2`| `-9223372036854775809` | `9223372036854775807`  |
| `1 << 64`                 | `18446744073709551616` | `0`                    |
| `9223372036854775808`     | `9223372036854775808`  | parse error, VM exits  |

Decide first: how a big Integer is stored. `EmeraldValue.Num` holds an int64, so a value outside that range needs a heap object (`math/big.Int`) that is still an `Integer`.

Scope:

- Detect overflow in `+`, `-`, `*` (`core/numeric.go`), `<<` and unary minus (`core/integer.go`), and switch to the big representation.
- Accept Integer literals outside int64 in the lexer and parser.
- Make every Integer method accept both representations, and return to int64 when a result fits.
- Keep the int64 path free of new allocations; check with `BenchmarkIntegerArithmetic`.

Done when:

- Every row of the table gives the Ruby value.
- `(9223372036854775807 + 1) - 1` gives `9223372036854775807` and equals the literal.
- `BenchmarkIntegerArithmetic` shows no slowdown.
