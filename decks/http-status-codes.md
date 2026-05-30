---
name: HTTP Status Codes
tags: [http, web]
---

# What does the 1xx class of HTTP status codes represent?
**Informational** responses. The request was received and the server is continuing the process. Provisional, sent before a final response.

---

# What does the 2xx class of HTTP status codes represent?
**Success**. The request was received, understood, and accepted.

---

# What does the 3xx class of HTTP status codes represent?
**Redirection**. Further action (usually a new request to a different URL) is needed to complete the request.

---

# What does the 4xx class of HTTP status codes represent?
**Client error**. The request contains bad syntax, is unauthorized, or otherwise cannot be fulfilled as sent.

---

# What does the 5xx class of HTTP status codes represent?
**Server error**. The server failed to fulfill an apparently valid request.

---

# Q: A response code of `418` falls into which class?
- [ ] 3xx redirection
- [x] 4xx client error
- [ ] 5xx server error
- [ ] 2xx success
> 418 I'm a teapot — a joke code from RFC 2324, but still a client-error class.

---

# What is `100 Continue`?
Server received the request headers and the client should proceed to send the request body. Used with `Expect: 100-continue`.

---

# What is `101 Switching Protocols`?
Server is switching protocols as requested by the client (e.g., upgrading from HTTP/1.1 to **WebSocket**).

---

# What is `200 OK`?
Standard success response. The request succeeded and the response body contains the requested resource.

---

# What is `201 Created`?
Request succeeded and a new resource was created. Typically returned by `POST` or `PUT`. Often includes a `Location` header.

---

# What is `202 Accepted`?
Request accepted for processing but **not yet completed**. Used for async/queued work.

---

# What is `204 No Content`?
Request succeeded but the response intentionally has **no body**. Common for `DELETE` or `PUT` updates.

---

# What is `206 Partial Content`?
Server delivered only part of the resource due to a `Range` header. Used for resumable downloads and video streaming.

---

# Q: Which status code indicates a successful request with no response body?
- [ ] 200
- [ ] 201
- [x] 204
- [ ] 304
> 204 No Content — succeeded, but the server returns no payload.

---

# What is `301 Moved Permanently`?
Resource has been **permanently** moved to a new URL. Clients/search engines should update bookmarks. Method may change to `GET` on follow.

---

# What is `302 Found`?
Resource **temporarily** at a different URL. Historically ambiguous: many clients change `POST` to `GET` on follow.

---

# What is `303 See Other`?
The response to the request can be found at another URL using `GET`. Explicitly tells the client to use `GET` for the redirect.

---

# What is `304 Not Modified`?
Cached resource is still fresh. Sent in response to conditional `GET` (with `If-Modified-Since` or `If-None-Match`). No body.

---

# What is `307 Temporary Redirect`?
Like 302 but **preserves the HTTP method and body**. A `POST` stays a `POST` on the redirect.

---

# What is `308 Permanent Redirect`?
Like 301 but **preserves the HTTP method and body**. Permanent move without method rewrite.

---

# Q: A `POST` request returns `307`. What does the client do?
- [ ] Convert to `GET` and follow
- [x] Repeat the `POST` to the new URL with the same body
- [ ] Drop the body and follow with `POST`
- [ ] Cache the response and not re-request
> 307 (and 308) explicitly preserve method and body, unlike historical 302.

---

# Q: Which redirect is permanent AND preserves the HTTP method?
- [ ] 301
- [ ] 302
- [ ] 307
- [x] 308
> 301 is permanent but may change method; 307 preserves method but is temporary; 308 = permanent + preserve method.

---

# What is `400 Bad Request`?
Server cannot process the request due to a **client-side error** (malformed syntax, invalid framing, deceptive routing).

---

# What is `401 Unauthorized`?
**Authentication is required** and has failed or has not been provided. Despite the name, it really means "unauthenticated."

---

# What is `403 Forbidden`?
Server understood the request but **refuses to authorize** it. Authentication won't help — the client lacks permission.

---

# Q: What is the key difference between `401` and `403`?
- [ ] 401 is permanent, 403 is temporary
- [x] 401 means not authenticated; 403 means authenticated but not allowed
- [ ] They are functionally identical
- [ ] 401 is for APIs only, 403 for pages
> 401 = who are you? 403 = I know you, but no.

---

# What is `404 Not Found`?
Server cannot find the requested resource. Used widely for unknown URLs and may also hide existence (vs. 403).

---

# What is `405 Method Not Allowed`?
The HTTP method is not supported for the target resource (e.g., `DELETE` on a read-only endpoint). Response should include an `Allow` header.

---

# What is `406 Not Acceptable`?
Server cannot produce a response matching the client's `Accept` headers (content negotiation failure).

---

# What is `408 Request Timeout`?
Server timed out waiting for the client to finish sending the request.

---

# What is `409 Conflict`?
Request conflicts with the current state of the resource (e.g., edit conflict, duplicate creation).

---

# What is `410 Gone`?
Resource was here but has been **permanently removed**. Stronger and more deliberate than 404.

---

# What is `413 Payload Too Large`?
Request body exceeds the server's limits. (Formerly "Request Entity Too Large".)

---

# What is `415 Unsupported Media Type`?
The request's `Content-Type` is not supported by the endpoint (e.g., sending XML to a JSON-only API).

---

# What is `418 I'm a teapot`?
Joke code from RFC 2324 (HTCPCP). Server refuses to brew coffee because it is, permanently, a teapot.

---

# What is `422 Unprocessable Entity`?
Request is syntactically valid but **semantically invalid** (e.g., JSON parses but fails validation). Common in REST APIs.

---

# What is `429 Too Many Requests`?
Client has sent too many requests in a given time. Used for rate limiting; often paired with `Retry-After`.

---

# What is `451 Unavailable For Legal Reasons`?
Resource is blocked for legal reasons (court order, censorship). Number is a nod to *Fahrenheit 451*.

---

# What is `500 Internal Server Error`?
**Generic** server-side failure. The server encountered an unexpected condition.

---

# What is `501 Not Implemented`?
Server **does not support** the functionality required to fulfill the request (e.g., unknown HTTP method).

---

# What is `502 Bad Gateway`?
Server, acting as a gateway/proxy, received an **invalid response** from an upstream server.

---

# What is `503 Service Unavailable`?
Server is **temporarily unavailable** (overloaded or down for maintenance). May include `Retry-After`.

---

# What is `504 Gateway Timeout`?
Server, acting as a gateway/proxy, **did not receive a response** from upstream in time.

---

# What is `505 HTTP Version Not Supported`?
The server does not support the HTTP protocol version used in the request.

---

# Q: An upstream microservice took too long to reply. What does the gateway return?
- [ ] 502 Bad Gateway
- [x] 504 Gateway Timeout
- [ ] 503 Service Unavailable
- [ ] 500 Internal Server Error
> 502 = upstream gave a bad/garbage reply. 504 = upstream gave no reply in time.
