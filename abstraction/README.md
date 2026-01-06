# Abstraction

Abstraction in Go is achieved by programming to interfaces. You depend on a behavior contract (the interface) rather than a concrete type. Any type that implements the interface’s methods can be used.

## In this folder

- `IronMan` is a concrete type that implements the `interfaces.SuperHero` contract (`Call`, `Fly`, `Fire`).
- The interface itself lives in the sibling [interfaces](../interfaces/) package.

## How it’s used (from main)

```go
import (
    abs "github.com/meyuviofficial/golearnings/abstraction"
    . "github.com/meyuviofficial/golearnings/interfaces"
)

var im SuperHero = &abs.IronMan{Name: "Tony Stark"}
im.Fly()
im.Fire()
```

## Why this is abstraction

- Code depends on the interface type (`SuperHero`), not the concrete `IronMan`.
- You can swap `IronMan` for any other implementation (e.g., `SuperMan`) without changing the calling code.

> Tip: Keep business logic operating on interfaces; construct concrete implementations at the edges (composition root).
