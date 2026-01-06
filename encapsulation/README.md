# Encapsulation

Encapsulation in Go is about controlling visibility using exported (capitalized) and unexported (lowercase) identifiers. You expose safe operations while hiding internal state.

## In this folder

- `DoctorStrange` has:
  - `Name` (exported): visible outside the package.
  - `power` (unexported): hidden outside the package.
  - `GetPower()` / `SetPower(p string)`: controlled accessors for the private field.
  - `Fly()` / `Fire()`: behavior methods operating on the receiver.

## How it’s used (from main)

```go
import enc "github.com/meyuviofficial/golearnings/encapsulation"

ds := &enc.DoctorStrange{Name: "Stephen Strange"}
ds.SetPower("Magic")
_ = ds.GetPower()
```

## Why this is encapsulation

- Internal state (`power`) cannot be mutated directly by callers outside the package.
- Any validation or invariants can be enforced inside `SetPower`.
