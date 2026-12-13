# Notes on `go.mod` and `go get`

- `go.mod` is equivalent to `packages.json`
- Initialize mod file using `go mod init <project-directory-name>`
  ```
  go mod init go-cli
  ```
- Import packages using `go get <package>`
  ```
  go get github.com/urfave/cli/v3@latest
  ```
