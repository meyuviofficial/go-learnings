# Polymorphism

Polymorphism in Go is achieved through interfaces: a single function can accept any concrete type that satisfies the interface and operate on it uniformly.

## Intended example

`main.go` calls:

```go
poly.CallSuperHero(&poly.SuperMan{Name: "Clark Kent"})
poly.CallSuperHero(&poly.Batman{Name: "Bruce Wayne"})
```

This assumes:

- A function like `CallSuperHero(h interfaces.SuperHero)` that invokes `h.Call()`, `h.Fly()`, `h.Fire()`.
- Concrete types `SuperMan` and `Batman` that each implement the `interfaces.SuperHero` contract.

## Sketch of the shape (for reference)

```go
// func CallSuperHero(h interfaces.SuperHero) {
//     h.Call()
//     h.Fly()
//     h.Fire()
// }
// 
// type SuperMan struct { Name string }
// func (s *SuperMan) Call() { /* ... */ }
// func (s *SuperMan) Fly()  { /* ... */ }
// func (s *SuperMan) Fire() { /* ... */ }
// 
// type Batman struct { Name string }
// func (b *Batman) Call() { /* ... */ }
// func (b *Batman) Fly()  { /* ... */ }
// func (b *Batman) Fire() { /* ... */ }
```

## Why this is polymorphism

- The same function (`CallSuperHero`) works with multiple concrete types.
- Substitution: any type implementing `interfaces.SuperHero` can be passed without changing the function.
