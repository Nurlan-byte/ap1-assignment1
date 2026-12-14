# ap1-assignment1

Advanced Programming 1, assignment 1, variant 8.

## task1: number report

`Factorize`, `IsPerfect` and `IsArmstrong` in `task1/numbers.go`. Factorization uses trial division while `p*p <= n`, perfect numbers sum divisor pairs up to the square root, Armstrong numbers work only with `% 10` and `/ 10`.

```
go run ./task1
```

## task2: catalog items

`Book`, `Magazine` and `DVD` implement `Item` and `fmt.Stringer`. `ByTitle` sorts items by title ignoring case, `Describe` uses a type switch, `DueDate` adds the loan days of any item.

```
go run ./task2
```

Requires Go 1.22 or newer.
