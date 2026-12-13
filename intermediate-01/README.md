# Testing conventions in Go

- Unit test naming convention: `FILE_test.go`
- Test case callsign: `func TestFunctionName(t *testing.T)`
  - For every function name `X` to be tested, name the test case `TestX`.
  - In the test case, call `t.Error(message)` for unexpected/failing output.

  ```
  // main.go

  func Calculate(x int) (result int) {
    result = x + 2
    return result
  }


  // main_test.go

  func TestCalculate(t *testing.T) {
    if Calculate(2) != 4 {
        t.Error("Expected 2 + 2 to equal 4")
    }
  }

  ```

- Consider coming up with multiple test cases and running tests with a for-loop
  - Commonly called Table-Driven testing

# Subtests, Parallel tests & Fuzz tests

- Generate subtests using `t.Run(subtest_name, test_function)`
  - `test_function` follows th etest case callsign
  - test with `go test -v` to see subtest results in verbosity.

  ```
  tests := []struct {
        name     string
        input    int
        expected int
    }{
      // tests here
    }

  for _, test := range tests {
        t.Run(test.name, func(t *testing.T) {
            if output := Calculate(test.input); output != test.expected {
                t.Errorf("expected %d, got %d", test.expected, output)
            }
        })
    }
  ```

- Parallel test using `t.Parallel()`
  - Tells Go that the test does not access shared state and can be run concurrently with other parallel tests.

  ```
  func TestCalculateParallel(t *testing.T) {
    t.Parallel()
    // tests here
  }
  ```

- Fuzzing tests using `f.Fuzz(test_function)
  - f is from `testing.F`
  - Used to automatically generate test input.
  - Useful to find edge cases
  - Run with `go test -fuzz=<fuzz-test-name>`

  ```
  func FuzzCalculate(f *testing.F) {
      f.Add(1)
      f.Add(0)
      f.Add(-5)

      f.Fuzz(func(t *testing.T, input int) {
          result := Calculate(input)
          if result != input+2 {
              t.Errorf("Calculate(%d) = %d, want %d", input, result, input+2)
          }
      })
  }
  ```

  ```
  // terminal call
  go test -fuzz=FuzzCalculate
  ```

# Coverage

- Run `go test -cover` to run tests and see coverage percentage
- Go also allows visualizing missed coverage
  - Run `go test -coverprofile=<coverage-outfile-name>.out` to generate outfile
  - Then see using `go tool cover -html=<coverage-outfile-name>.out`
