# Raise ZeroDivisionError for Integer division by zero

Goal: `1 / 0` raises `ZeroDivisionError: divided by 0`, as in Ruby. Today it crashes the VM with the Go panic `integer divide by zero`.

Scope:

- Add the `ZeroDivisionError` class (superclass `StandardError`) the way `LocalJumpError` is added.
- Raise it from the Integer branch of `numericDivide` in `core/numeric.go` when the divisor is the Integer `0`.
- Keep Float division as it is: `1 / 0.0` and `1.0 / 0` give `Infinity`.

Done when:

- `1 / 0` raises `ZeroDivisionError` with the message `divided by 0`.
- `begin; 1 / 0; rescue ZeroDivisionError; end` rescues it.
- `1 / 0.0` and `1.0 / 0` still give `Infinity`.
