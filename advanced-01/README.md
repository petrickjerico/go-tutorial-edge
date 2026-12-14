# Websockets in GO

Brief refresher:

> WebSockets are upgraded HTTP connections that live until the connection is killed by either the client or the server.

WebSocket connection allows client and server to perform "duplex communication": communicate to-and-from the server from our client using this single connection.

Communications via WebSockets are done over one single, long-lived TCP connection. This reduces the amount of network overhead required to build real-time applications using WebSockets as no constant polling of HTTP endpoints is needed.

You can use many packages online that can upgrade HTTP to a WebSocket (WS) for you. In here, we do it using [gorilla/websocket](https://github.com/gorilla/websocket).

Configurations required to upgrade the HTTP connection to a websocket (as seen from `gorilla/websocket`):

| Config                              | Description                                                                                              |
| ----------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `HandshakeTimeout`                  | Maximum time allowed to complete the WebSocket handshake.                                                |
| `ReadBufferSize`, `WriteBufferSize` | Sizes of the I/O buffers in bytes; zero uses the HTTP server's buffers. These do not limit message size. |
| `WriteBufferPool`                   | Reuses write buffers across connections, reducing allocations for applications with many connections.    |
| `Subprotocols`                      | Server-supported subprotocols, ordered by preference; the first client-requested match is selected.      |
| `Error`                             | Custom function for generating HTTP error responses; `http.Error` is used when unset.                    |
| `CheckOrigin`                       | Validates request origins to help prevent cross-site request forgery; a safe default is used when unset. |
| `EnableCompression`                 | Enables negotiation of per-message compression when supported.                                           |

# Notes

- Recall routing in `beginner-07`
  - Routing is done by calling `http.HanldeFunc(route string, func endpoint)`
  - This is usually set up in `main()` befoe anything else. (Not in `init()`)
- Open a terminal for each client and server, and see the messages they receive via terminal logs.
- Touched on `Docker` and `live-server`.
