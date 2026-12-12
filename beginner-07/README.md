# About making client-server in Go

- HTTP handlers in Go run concurrently, so shared state needs protection.
- This can be done via mutex.

# Making static pages

- Add `static/` directory, put all static pages there ( `a.html`, `b.html`, ...)
  - You can also add `static/styles/` and `static/images/` for other static resources and styling
- In `main()`, add a handler for the static redirection
  - `http.Handle("/", http.FileServer(http.Dir("./static")))`

# HTTP vs. HTTPS serving

- To serve under HTTP, use Go's `http.ListenAndServe`
  - `log.Fatal(http.ListenAndServe(":8081", nil))`
  - This tells Go to serve the web under HTTP at `localhost:8081` using `DefaultServeMux` (`nil`)
- To serve under HTTPS, use Go's `http.ListenAndServeTLS`
  - `http.ListenAndServeTLS(":443", "server.crt", "server.key", nil)`
    - Wrap with `log.Fatal()` like the above.
  - This tells Go to serve the web under HTTPS at `localhost:443` with the given certificate and key
- Generate `server.crt` and `server.key` using RSA command
  ```
  openssl genrsa -out server.key 2048
  ```
  ```
  openssl ecparam -genkey -name secp384r1 -out server.key
  ```
  ```
  openssl req -new -x509 -sha256 -key server.key -out server.crt -days 3650
  ```

# FAQ

- What is net/http?
  - It is Go's bult-in package for building client-server HTTP network.
  - Among the function most commonly used for running the web servers are `http.HandleFunc`, `http.ListenAndServe`, and `http.FileServer`.
  - All these allow you to run a web server without third-party dependencies.
- How to handle different routes?
  - `http.HandleFunc`
  - `DefaultServerMux` means that the pattern matching is done by prefix, so a handler registered at `/` will catch any route not matched by a more specific pattern.
- Why need mutex?
  - Go HTTP server handles each request by goroutines
    - Goroutines run in parallel
  - If there are shared states accesed by each request, there must be a `sync.Mutex` to prevent race conditions.
- How to serve static files in Go without framework?
  - Two ways:
  - To serve under one directory:
    - `http.FileServer(http.Dir("./static"))`
  - To serve individually:
    - `http.ServeFile`
- `http.Handle` vs. `http.HanldeFunc`?
  - `http.HandleFunc` matches the given address to the function call.
    - `func(http.ResponseWriter, *http.Request)`.
  - `http.Handle` takes an `http.Handler` interface
    - anything with a ServeHTTP method.
    - Use Handle when working with values like `http.FileServer` that already implement the interface.
- Serving HTTPS
  - For localhost, can just use self-signed cert as the above
  - For actual web server, use a cert from Let's Encrypt
