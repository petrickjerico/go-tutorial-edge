# About initialization `init()`

- Every `*.go` files (package block) can have a setup code that can be defined in the `init()` function.
  - Only called once in one run.
- If there are two files in the same package, order of initialization:
  - Say we have `a.go` and `b.go`.
  - If any part of `init()` in `a.go()` depends on `init()`in `b.go`, `b.go` wil be initialized first.
- You can have multiple `init()` declarations in one block
  - Order of `init()` invocation is based on declaration order (so take care!)
  - Amongst other meta initializations:
    - `import --> const --> var --> init()`

# Caveats

- Some may consider initializing a database in the `init()` function, but that is a poor design.
- Some use cases may be better suited with the `New()` method instead.
