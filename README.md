# Go OOP Concepts in Go (Interfaces, Embedding)

This repo demonstrates core OO-adjacent concepts in Go using small superhero-themed examples. Go favors composition and interfaces over classical inheritance, so these examples lean on interfaces and struct embedding.

## Overview

| Concept | Folder | What it shows |
| --- | --- | --- |
| Abstraction | [abstraction](abstraction/) | Program to an interface (`interfaces.SuperHero`) and hide implementation details behind it. |
| Interfaces | [interfaces](interfaces/) | Define behavior contracts (`Call`, `Fly`, `Fire`) that any type can satisfy implicitly. |
| Encapsulation | [encapsulation](encapsulation/) | Control visibility via exported/unexported identifiers; getters/setters for private state. |
| Embedding (Inheritance-like) | [Inheritance](Inheritance/) | Reuse and method promotion via struct embedding; simple overriding by defining methods on the outer type. |
| Polymorphism | [polymorphism](polymorphism/) | Use interfaces to accept many concrete types interchangeably. |

## Run the examples

The `main.go` wires examples together.

```
go mod tidy
go run .
```

Notes

- Go does not have classical inheritance; it uses struct embedding for reuse and method promotion.
- Interfaces are satisfied implicitly: any type with the methods is considered to implement the interface.
