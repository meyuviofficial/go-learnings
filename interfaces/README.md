# Interfaces

Interfaces in Go define behavior via method sets. A type implements an interface implicitly by providing all required methods—no `implements` keyword needed.

## In this folder

- `SuperHero` interface declares the behavior contract:
  - `Call()`
  - `Fly()`
  - `Fire()`

Any type that has these methods satisfies `SuperHero`.

## Example implementer

See [abstraction](../abstraction/) for `IronMan`, which implements all three methods and thus satisfies `SuperHero`.

## Why interfaces matter

- Enable abstraction: depend on behavior, not concrete types.
- Enable polymorphism: the same function can accept any type that satisfies the interface.
