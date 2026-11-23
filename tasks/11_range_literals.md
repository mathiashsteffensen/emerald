# Parse Range literals and match them in `case`

Goal: `1..5` and `1...5` create a Range, and a Range in a `when` matches the values inside it. Today the literal is a parse error (`no prefix parse function for ..`), and `Range` has no `===` of its own, so it never matches.

| Expression                    | Ruby    | Emerald today |
| ----------------------------- | ------- | ------------- |
| `r = 1..5`                    | a Range | parse error   |
| `r = 1...5`                   | a Range | parse error   |
| `Range.new(1, 5) === 3`       | `true`  | `false`       |
| `Range.new(1, 5) === 5`       | `true`  | `false`       |
| `Range.new(1, 5) === 2.5`     | `true`  | `false`       |
| `Range.new(1, 5, true) === 5` | `false` | `false`       |
| `Range.new(1, 5) === "a"`     | `false` | `false`       |

Scope:

- The lexer already emits `RANGE_INCLUSIVE` and `RANGE_EXCLUSIVE`. Add the infix parse function, an AST node and the compile step. `rt.NewRange` in `core/range.go` builds the value.
- Precedence: `..` binds looser than `||` and tighter than the ternary. `1..nil || 5` is `1..5`.
- Add `Range#===`: true when the value lies between begin and end by `<=>`. An exclusive Range leaves out its end. A value that cannot be compared gives `false`.

Done when:

- Every row of the table gives the Ruby value.
- `(1..3).map { |n| n }` gives `[1, 2, 3]` and `(1...3).map { |n| n }` gives `[1, 2]`.
- `case 3 when 1..5 then "hit" else "miss" end` gives `"hit"`.
