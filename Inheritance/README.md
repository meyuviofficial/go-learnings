# Embedding (Inheritance-like)

Go doesn’t have classical inheritance. Instead, you embed structs to promote their fields and methods, achieving reuse and an inheritance-like feel.

## In this folder

- `Thor` defines `Fly()` and `Fire()`.
- `CaptainAmerica` embeds `Thor` and defines its own `Fly()` and `Fire()` that delegate to the embedded `Thor`.

## Key behaviors

- Method promotion: methods of the embedded type are callable on the embedding type.
- “Override”: define a method with the same name on the embedding type to take precedence.
- Not a subtype: `CaptainAmerica` is not a `Thor`; they’re different types.

## Example usage

```go
ca := inheritance.CaptainAmerica{
    Name: "Steve Rogers",
    Thor: inheritance.Thor{Name: "Thor Odinson"},
}
ca.Fly()  // uses CaptainAmerica.Fly, which delegates to Thor.Fly
ca.Fire() // uses CaptainAmerica.Fire, which delegates to Thor.Fire
```
