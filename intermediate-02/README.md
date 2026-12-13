# Emulating Golang developers in testing

- In the Golang official repo, the `strings` package are beinb tested by utilizing table-driven testing.
  - This guarantees that the expected functionality remains unchanged despite numerous code changes.

  ```
  // strings_test.go

  type IndexTest struct {
    s   string
    sep string
    out int
  }

  var lastIndexTests = []IndexTest{
    {"", "", 0},
    {"", "a", -1},
    {"", "foo", -1},
    // more members...
  }
  ```

- Tests centred on functionality can make use of a `testdata` directory to store any required files for testing within that directory.
  - See Standard Library under `src/archive/tar/` in which a `testdata/` directory is defined and contains a number of `.tar` files
  - These `.tar` files are then used in `reader_test.go`

  ```
  func TestReader(t *testing.T) {
    vectors := []struct {
        file    string    // Test input file
        headers []*Header // Expected output headers
        chksums []string  // MD5 checksum of files, leave as nil if not checked
        err     error     // Expected error to occur
    }
  } {
      file: "testdata/gnu.tar",
      headers: []*Header{{
          Name:     "small.txt",
          Mode:     0640,
          Uid:      73025,
          // more members...
      }, {
          Name:     "small2.txt",
          Mode:     0640,
          Uid:      73025,
          // more members...
      }},
      chksums: []string{
          "e38b27eaccb4391bdec553a7f3ae6b2f",
          "c65bd2e50a56a2138bf1716f2fd56fe9",
      },
  },
  // more test cases
  ```

- To test components requiring third-party services, we can mock HTTP responses using the `net/http/httptest` package

  ```
  func TestHttp(t *testing.T) {
    handler := func(w http.ResponseWriter, r *http.Request) {
        // here we write our expected response, in this case, we return a
        // JSON string which is typical when dealing with REST APIs
        io.WriteString(w, "{ \"status\": \"expected service response\"}")
    }

    req := httptest.NewRequest("GET", "https://tutorialedge.net", nil)
    w := httptest.NewRecorder()
    handler(w, req)

    resp := w.Result()
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        t.Fatalf("failed to read response body: %v", err)
    }
    fmt.Println(resp.StatusCode)
    fmt.Println(resp.Header.Get("Content-Type"))
    fmt.Println(string(body))
  }
  ```

# Caveats

- Be mindful of using separate packages to prevent cyclic dependencies in imports.
- Carry out integration tests and unit tests separately for efficiency.
  - Naming convention: `*_integration_test.go`
  - Config: add the flag`// +build integration` to the top of your test file
  - Test for integration separately using `go test -tags=integration` in terminal
