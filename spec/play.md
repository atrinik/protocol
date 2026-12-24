# Browser play protocol

These are the messages between a browser and the Atrinik server. The package is
`atrinik.play.v1alpha1`. The design behind it is
[Walk around](https://github.com/atrinik/server/blob/main/decisions/0006-walk-around.md)
in `atrinik/server`.

The package is separate from Game Protocol 1. The rules in
[transport.md](transport.md) and [access-tokens.md](access-tokens.md) do not apply
here, except where this page says so.

**It is not stable yet.** `v1alpha1` may change in any release until it becomes
`v1`, before the first public test server. Then it also gets a baseline for the check
against breaking changes, which does not cover it today.

So far it contains saying hello, logging in, coming back and signs of life. The
world, movement and other players follow.

## Connection

- The browser opens one connection to `/v1/play`: a WebSocket, later also
  WebTransport. The way in is encrypted, except on the player's own computer.
- On a WebSocket, each binary message is one `ClientMessage` or `ServerMessage`. A
  text message is a bad message.
- On a WebTransport stream, each message has its length in front, written as in
  [Framing](transport.md#framing). Only the form of the length is the same: there is no
  `StreamHeader`, and the sizes below apply.
- All messages here are **ordered**: each arrives once and in the order it was sent.

## Order

| When | The browser may send | The server answers |
| --- | --- | --- |
| Start | `ClientHello`, once | `ServerHello`, or `Goodbye` |
| After `ServerHello` | `Login` or `Resume` | `LoggedIn`, or `LoginRefused` |
| After `LoggedIn` | `TokenReceived`, at once | nothing |
| After `AliveCheck` | `Alive` with the same number, at once | nothing |

- The first message must be `ClientHello`. Anything else, unknown kinds included, is a bad
  message. The server also ends a connection that sends nothing: it waits no longer for
  `ClientHello` than `login_seconds`.
- The browser waits for each answer before it sends the next `Login` or `Resume`. After
  `LoginRefused` it may try again on the same connection.
- A known message at the wrong time is a bad message.
- An `Alive` with a number that was not asked for is ignored.
- After `Goodbye` neither side sends anything, and the server closes the connection.

## Features instead of versions

Client and server need not have the same version, and never compare versions.

1. The browser names every feature it knows. The server answers with those that it
   knows too. Only these are used on this connection.
2. Unknown numbers, 0 and repeated numbers in the browser's list are ignored.
3. A message or field that a browser must understand is only sent if it named the
   feature.
4. A server that cannot do without a feature answers a browser that lacks it with
   `Goodbye`, `REASON_FEATURE_MISSING` and the numbers. The page then asks the player to
   reload.
5. Unknown fields are ignored, and so are messages without a known member. They still
   count towards the limits.
6. An unknown reason is treated like 0: the page says that it did not work, without
   saying why.
7. A field never changes its type or meaning. Numbers of removed fields, features and
   reasons are reserved.

There are no features yet. Every browser and server knows the messages on this page.

## Values

| Value | Allowed |
| --- | --- |
| Message from the browser | 1 byte to `max_message_bytes`; 4096 until `ServerHello` |
| Message from the server | 1 to 65,536 bytes |
| Features in a list | at most 64 |
| `Login.name` | 1 to 64 bytes of UTF-8 |
| `Login.password` | 1 to 256 bytes of UTF-8 |
| Every token | exactly 32 bytes |
| `max_message_bytes` | 4096 to 65,536 |
| `login_seconds`, `silence_seconds`, `resume_seconds` | 1 to 3600 |
| `retry_seconds` | 0 to 3600 |

Size is checked before anything is read. A message that is too large, damaged or has a
value outside this table has no effect. The server answers it with `Goodbye` and
`REASON_BAD_MESSAGE`. The browser closes the connection, does not come back by itself, and
says that the server sent something it cannot read.

The server decides which characters a name may have, and how many messages and logins it
accepts.

## Login and coming back

- **A wrong name and a wrong password** get the same answer, after the same work.
  `REASON_TOO_MANY_ATTEMPTS` also counts attempts for names that do not exist, so it does
  not say whether one does.
- **The token** in `LoggedIn` is random and new each time. The browser keeps it in memory
  only. Neither side writes a token or a password to a log, and the server stores only a
  hash of the token.
- **After a break**, the browser connects again, says hello and sends `Resume` with the newest
  token it has. This works for `resume_seconds`. It also works while the server still
  believes in the old connection, which then ends with `REASON_TAKEN_OVER`.
- **A lost answer does no harm.** The server accepts the new token and the one before it,
  until `TokenReceived` arrives or the new token is used. If the browser comes back with
  the one before, the server drops the new token it never received and sends another.
- **`Login`** ends every earlier token of that character. An older connection ends with
  `REASON_TAKEN_OVER`.
- After `REASON_TOKEN_ENDED` the player has to log in again.
- **Only the newest connection counts.** Before the page opens another one, it closes the old
  one, and ignores whatever still arrives there, also `Goodbye` and `LoggedIn`. So
  `REASON_TAKEN_OVER` for its own old connection does not stop it, and a late token does not
  replace a newer one.

After which `Goodbye` does a page come back by itself?

| Reason | The page |
| --- | --- |
| `REASON_TAKEN_OVER`, `REASON_FEATURE_MISSING`, `REASON_BAD_MESSAGE`, `REASON_TOO_MANY_MESSAGES` | does not |
| `REASON_SHUTTING_DOWN`, `REASON_SERVER_FULL` | may try again later, with growing pauses |
| `REASON_LOGIN_TIMEOUT` | connects when the player logs in |
| 0 or unknown | does not |

A connection that ends without `Goodbye` has broken, also when the page ended it because it
heard nothing for `silence_seconds`. The only exception is a bad message from the server, as
said under [Values](#values). If the page has a token, it comes back: the first time at once, then with growing
pauses, so that many pages do not storm a server that is starting. The pauses start again
from the beginning only after a connection has lasted a minute. Without a token, or when
`resume_seconds` have passed since the break, it shows the login.

## Signs of life

The server sends `AliveCheck` several times within `silence_seconds`, and the browser
answers. The browser needs no clock of its own for this, because browsers slow down the
clocks of pages in the background. A side that has heard nothing for `silence_seconds`
ends the connection. Any message counts.

## Examples

[`fixtures/play-v1alpha1.json`](../fixtures/play-v1alpha1.json) has example messages for
every implementation. `hex` holds the bytes, `from` says who sends them, and `result`
what reading them must give:

| `result` | Meaning |
| --- | --- |
| `same` | It is `message`, and writing `message` gives the same bytes |
| `read` | It is `message`, apart from unknown fields |
| `ignored` | No known member |
| `too-large`, `malformed`, `invalid` | It is refused, for this reason |

With `pad_to`, add field 1000 with zero bytes until the message has that many bytes.

`tools/try-play-messages.sh` lets Go write the examples and Node read them, and the
reverse.

**Damaged bytes.** Go and TypeScript read every well-formed message alike. If a known
field has the wrong wire type, or a field reaches past the end of the message around it,
the TypeScript library is more lenient than Go and may still read it. No correct sender
writes this, and the server reads with Go. An implementation must not rely on either
result.
