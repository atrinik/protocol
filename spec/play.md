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

So far it contains saying hello, logging in, coming back, signs of life, the world
around the player, and walking. Items, fighting and chat follow.

## Connection

- The browser opens one connection to `/v1/play`: a WebSocket, later also
  WebTransport. The way in is encrypted, except on the player's own computer.
- On a WebSocket, each binary message is one `ClientMessage` or `ServerMessage`. A
  text message is a bad message.
- On a WebTransport stream, each message has its length in front, written as in
  [Framing](transport.md#framing). Only the form of the length is the same: there is no
  `StreamHeader`, and the sizes below apply.
- `Steps` and `Positions` are **latest** messages: a newer one replaces an older one,
  so one may be lost or overtaken. On WebTransport each is a datagram, without its
  length in front. On a slow WebSocket the browser may leave out
  all but the newest `Steps`, and the server all `Positions` but those of the newest tick.
- All other messages are **ordered**: each arrives once and in the order it was sent.

## Order

| When | The browser may send | The server answers |
| --- | --- | --- |
| Start | `ClientHello`, once | `ServerHello`, or `Goodbye` |
| After `ServerHello` | `Login` or `Resume` | `LoggedIn`, or `LoginRefused` |
| After `LoggedIn` | `TokenReceived`, at once | nothing |
| After `AliveCheck` | `Alive` with the same number, at once | nothing |
| After the first `Arrived` | `Steps` | `Positions` with `self` |
| After the first `Arrived` | `UseExit` | nothing, or what comes of it |
| After the first `Arrived` | `Corrections` | nothing |

- The first message must be `ClientHello`. Anything else, unknown kinds included, is a bad
  message. The server also ends a connection that sends nothing: it waits no longer for
  `ClientHello` than `login_seconds`.
- The browser waits for each answer before it sends the next `Login` or `Resume`. After
  `LoginRefused` it may try again on the same connection.
- A known message at the wrong time is a bad message. When a message was sent counts, not when
  it arrives: `Positions` can overtake the first `Arrived`, and the browser ignores it then.
- With `FEATURE_WORLD`, the server sends `Arrived` soon after each `LoggedIn`, and only
  after it `Place`, `Pieces`, `Sight` and `Positions`. Without the feature neither side
  sends any of the messages about the world.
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

| Feature | Means |
| --- | --- |
| `FEATURE_WORLD` = 1 | The messages under [The world](#the-world) and [Walking](#walking), and pieces of [version 1](https://github.com/seraphinastudios/tilewright-world/blob/main/docs/spec/PIECE.md) |
| `FEATURE_WALKING` = 2 | Version 1 of the [rule for walking](https://github.com/seraphinastudios/tilewright-world/blob/main/docs/WALKING.md). Without it the browser does not foresee where the player goes, but shows what the server says |
| `FEATURE_CORRECTIONS` = 3 | The message under [Corrections](#corrections). It needs `FEATURE_WALKING` too |

Every browser and server knows the other messages on this page.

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
| `Steps`, `Positions` | at most 1100 bytes for the whole message, on a WebSocket too |
| `Steps.steps` | 1 to 8, and `last` is at least their number |
| `Step.x`, `Step.y` | -127 to 127 |
| All numbers in `Corrections` together | 1 to 1200, one for each tick of a minute |
| `Arrived.plane` | 1 to 128 bytes of UTF-8 |
| `Arrived.chunk_tiles` | 1 to 255 |
| Every `arrival`, `own_id`, and every number of a thing | not 0 |
| `Arrived.self`, `Arrived.walking`, and every `position` | must be there |
| `Walking.radius`, `Walking.speed` | 1/16 to 0.9, and more than 0 to 8 |
| `Walking.thing_radius` | 0 to 512 |
| `Pieces.chunks` | 1 to 1024 |
| `Chunk.names` | at most 32, each exactly 16 bytes |
| `x` and `y` of a chunk, tile or `UseExit` | -2,097,152 to 2,097,151, the tiles that a position can reach |
| `Sight.things`, `Sight.moved`, `Positions.moved` | at most 256 each |
| `Sight.gone`, `Sight.tiles` | at most 1024 each |
| `facing` | 0 to 255 |
| Every other text about the world | at most 128 bytes of UTF-8; empty means none |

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

## The world

What never moves comes in **pieces**, which the browser fetches over HTTP and keeps. The
messages say which pieces there are, and everything that moves or changes.

**Places.** A position has a level, and `x` and `y` in units of 1/1024 tile. `x` grows
to the east and `y` to the south. The tile of a position is `x / 1024`, rounded down.
Height follows from the ground of the tile; `above_ground` is only for what is above it.

**Ticks.** The server moves the world 20 times a second and counts each tick. `tick` says
after which one something was so. It only grows during a connection.

### Arrived

`Arrived` starts a picture of the world: after login, after coming back, and when the
player gets to another plane. The browser forgets all pieces listed, tiles, things and
the place, and the server lists everything again. Pieces that the browser has kept need
not be fetched again. `arrival` counts these messages on a connection, from 1.

`own_id` is the number of the player's character, which is one of the things in sight.
`walking` holds what the rule for walking takes, in the same units. `speed` must be used
exactly as sent.

Another place on the same plane, such as upstairs, is only another position.

### Pieces

- The server sends one `Pieces` right after `Arrived`, with every chunk around the player that
  has pieces. A chunk that it does not mention has none for this player, and the browser need
  not wait for it.
- Later ones list what is new or different, chunk by chunk. For a chunk this replaces all
  that was listed before. A chunk without names is gone, with its pieces and all that was said
  about its tiles.
- A piece is at `/v1/pieces/<name>`, with the name as 32 lowercase hex digits. The browser
  checks the data against the name.
- Where several pieces of a chunk hold the same tile, the last one counts.
- A tile without a piece, or whose piece has not arrived, is dark and solid.

### Sight

`Sight` says what has changed in sight. What it does not mention is as before. If it does not
fit into one message, the server sends several with the same tick.

- **`things`**: new ones, and those that look different now. A `Thing` replaces all that was
  known about it.
- **`moved`**: only the position and facing changed. The server sends this where
  something stops, and whenever something is moved in another way than by walking. It
  need not send each step of the way, because `Positions` does.
- **`gone`**: not in sight any more. The browser ignores numbers that it does not know.
- **`tiles`**: every door that comes into sight, open or not, exits that take players along, and
  other tiles that differ from their piece. A `Tile` replaces what was said about the tile
  before; one with nothing in it is again as in the piece. It stays valid out of sight.

A tile's `door` says whether the door is open. A closed door opens by touch, unless
`blocked` is set. `blocked` without a door stops the player, but does not stop sight.

`takes_along` says that an exit on the tile, such as stairs or a portal, takes along whoever
steps on it. It changes nothing about walking: with it, the browser can find a way that does not
lead over the tile, unless the player chose that tile. It does not say where the exit leads. A
tile without it can still have such an exit, because the server does not speak of hidden ones, of
those in walls that let people pass, nor of those that the player has not seen yet. An exit that
needs `UseExit` never sets it.

`facing` has 256 steps for a full turn: 0 is north, 64 east, 128 south.

An unknown `kind`, `body` or `door` counts as 0.

### What blocks the way

This belongs to `FEATURE_WALKING`: both sides must give the rule for walking the same.
A piece says two things about its things by their tags. The server's rules for pieces must
give the tag `ground` to everything that people can stand on, such as a wooden floor, and
`door` to everything that it can open.

- The **height** of a tile is that of its ground in the piece.
- A tile has **ground** if a ground layer of the piece has something there, or a thing with the
  tag `ground` is on it.
- A tile is **solid** if it has no piece or no ground, if anything of the piece on it has a square
  body, the ground included, if a thing with `BODY_SQUARE` is on it, if it is `blocked`, or if
  it has `DOOR_CLOSED`, whatever body the door has in the piece.
- It has a **round** thing of `thing_radius` if anything of the piece on it has a round body, or a
  thing with `BODY_ROUND` is on it. That stands in the middle of the tile, wherever the
  thing itself is.
- The player's own character never counts. Other players are sent without a body, because
  players pass through each other.
- On a tile with `DOOR_OPEN`, whatever has the tag `door` in the piece counts neither for the way
  nor for sight. Everything else on the tile still does.
- A closed door that is not `blocked` is solid for the step that touches it, and open from the
  next step. The browser opens it by itself at once. When `self` confirms the step that touched
  it, only what the server has said counts again.
- A door that the server has said nothing about blocks as its body in the piece says, and touching
  it opens nothing.

### Positions

`Positions` says where things in sight are that moved in this tick, and where the player
is. What does not fit into one message goes into another one with the same tick. The
player's own character is only in `self`; the browser turns it the way it walks. The
browser ignores:

- the whole message, if `arrival` is not that of the last `Arrived`;
- a position of a thing it does not know;
- a position older than the newest one it has for that thing. This also applies to positions
  from `Sight`, and to `self`.

`sights` counts the `Sight` messages since `Arrived` that the server sent before this one.
Those of a tick go before the `Positions` of that tick. The browser uses the newest `self`
whose `Sight` messages have all arrived, and keeps newer ones aside until theirs have; until
then they do not make an older one too old. So it always knows which doors were open when it
compares.

### What the server must not tell

Whoever changes the client sees every message. So the server:

- lists a piece of a hidden room only once the player has seen or entered the room, and before
  that says nothing about its chunk that differs from other chunks;
- lists such a piece before it speaks of things or tiles in it;
- gives out the numbers of things for each connection anew, from 1 and without gaps, in the order
  in which it tells about them. Something that comes back into sight has a new number;
- sends a message only if something changed that the player may see, or as an answer;
- does not say why something is gone or why a tile is blocked;
- sets `takes_along` only for an exit that is neither hidden nor in a wall that lets people pass, and
  only once the player has had its tile in sight;
- says nothing about a wall that lets people pass. Whoever walks into it finds out by the
  position.

The protocol cannot check this; tests of the server must.

## Walking

1. While the player walks, the browser makes 20 steps a second and numbers them from 1, on
   each connection anew. It sends each one at once in a `Steps`, together with the ones
   before it, usually five. The numbers are consecutive, and `last` is that of the newest.
2. The server uses each number once, in order, and at most as many in a tick as it allows.
   It may leave out steps that came too late. If numbers are missing, it goes on with those it
   has.
3. It answers with `Positions.self`: the last step it used or left out, and where the
   player then was. It also answers a `Steps` that has nothing new, because the answer
   before may be lost.
4. The browser starts from this position, applies its steps after `last_step`, and compares.
5. When the player stops, the browser sends steps with 0, 0 until one of them is confirmed.
   If only steps with 0, 0 follow the confirmed one, they count as confirmed too.

A position of `own_id` from `Sight` does not say which steps it includes. While steps wait
for an answer, the browser only remembers it: it ignores every `self` of an older tick, as
said above, but takes the steps that such a one confirms as confirmed. Once no step is waiting,
it uses the position it remembers, unless a newer `self` came.

Steps that are not confirmed when `Arrived` comes stay valid: those after its `last_step` go
on from the new position. On a new connection there are none.

**Exits** that work by themselves (`takes_along`) need no message. `UseExit` uses one that does not: the
stair or portal on the tile that it names. The server waits up to a second until the middle of
the body is on that tile, because the steps there may still be on their way. Only the newest
`UseExit` waits, one with another `arrival` than the last is ignored, and none survives an `Arrived` or a use. So a second press cannot take the
player back. If there is no exit, or the player may not use it, nothing happens and nothing is said.

### Corrections

With `FEATURE_CORRECTIONS`, the browser counts how often the server has the player elsewhere than
foreseen, so that whoever runs the server learns whether walking feels right.

- **What is compared:** the position in a `self` that the browser uses, and the position that the
  browser had foreseen after the same step, `last_step`. This is before it applies the waiting
  steps again. What it foresees then replaces what it had foreseen before, so one correction
  counts once, however many steps are waiting.
- **What counts:** every difference, by its distance in `x` and `y` together. Usually there is none,
  to the last bit.
- **What does not count:**
  - A `self` that confirms no new step with a direction: since the `self` used before it, that of
    `Arrived` included, `last_step` has not grown, or only by steps with 0, 0. Without such a step
    only a push or an exit moves the player.
  - A position for which the browser had foreseen nothing, for example because pieces were missing.
  - A position on another level.
  - The first `self` used after an `Arrived`, or after a `Sight` that moved `own_id` by surprise: to a
    place where the browser neither last had the player confirmed nor had foreseen the player after a
    waiting step. That was an exit or a push. A correction at the same moment is left out with it.
    After a break in the connection the `Sight` names a place that the browser knows, so what follows
    does count.
- **When:** each minute after the first `Arrived` the browser sends what it has counted since the last
  report, and starts again from 0. If that is nothing, it sends nothing. At 1200 it stops counting
  until the next report. A new connection starts from 0.
- **Too soon:** the server counts a report only if 30 seconds have passed since the first `Arrived` and
  since the last report that it counted. It ignores any other; that is not a bad message. Before
  the first `Arrived`, or without the feature, a report is a bad message.
- **It decides nothing.** A changed client can send any numbers. The message does not say where or why,
  and the server keeps only totals of all players.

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
writes this, and the server reads with Go. The same is true of more than 100 unknown groups inside
each other, which only Go reads. An implementation must not rely on either
result.
