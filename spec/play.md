# Browser play protocol

These are the messages between a browser and the Atrinik server. The package is
`atrinik.play.v1alpha1`. The designs behind it are
[Walk around](https://github.com/atrinik/server/blob/main/decisions/0006-walk-around.md) and
[Play one area](https://github.com/atrinik/server/blob/main/decisions/0007-play-one-area.md)
in `atrinik/server`.

The package is separate from Game Protocol 1. The rules in
[transport.md](transport.md) and [access-tokens.md](access-tokens.md) do not apply
here, except where this page says so.

**It is not stable yet.** `v1alpha1` may change in any release until it becomes
`v1`, before the first public test server. Then it also gets a baseline for the check
against breaking changes, which does not cover it today.

So far it contains saying hello, registering, logging in, coming back, signs of life, the
characters of an account, the world around the player, walking, items, what others look like, dyeing, choosing a look,
fighting, resting, talking, the journal, trade, and the calendar and weather.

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
| After `ServerHello` | `Login`, `Resume`, or with `FEATURE_CHARACTERS` `Register` | `LoggedIn`, or `LoginRefused` |
| After `LoggedIn` | `TokenReceived`, at once | nothing |
| After `AliveCheck` | `Alive` with the same number, at once | nothing |
| After the first `Arrived` | `Steps` | `Positions` with `self` |
| After the first `Arrived` | `UseExit` | nothing, or what comes of it |
| After the first `Arrived` | `Corrections` | nothing |
| [At the list](#characters) | `MakeCharacter`, `NameCharacter` | `Characters`, or `Refused` |
| At the list | `Enter` | `Arrived`, or `Refused`; perhaps `Leaving` before |
| In the world, with `FEATURE_CHARACTERS` | `Leave` | `Characters`, or `Refused`; perhaps `Leaving` before |
| After `Leaving` | `Stay` | `Refused` for the request that waits, or nothing |
| In the world, with `FEATURE_ITEMS` | [Requests about items](#requests-about-items) | `Done`, `ItemDetails` or `Refused` |
| In the world, with `FEATURE_DYES` | [`Dye`](#dyeing) | `Dyed` or `Refused` |
| In the world, with `FEATURE_FIGHTING` | [Requests in a fight](#requests-in-a-fight) | `Done` or `Refused` |
| In the world, with `FEATURE_RESTING` | `Sit` | `Done` |
| In the world, with `FEATURE_TALKING` | `Talk`, `Answer`, `EndTalk` | `Done` or `Refused` |
| In the world, with `FEATURE_TRADE` | `Accept`, `Sell`, `EndTrade` | `Done` or `Refused` |

- The first message must be `ClientHello`. Anything else, unknown kinds included, is a bad
  message. The server also ends a connection that sends nothing: it waits no longer for
  `ClientHello` than `login_seconds`.
- The browser waits for each answer before it sends the next `Login`, `Register` or `Resume`.
  After `LoginRefused` it may try again on the same connection.
- A known message at the wrong time is a bad message. When a message was sent counts, not when
  it arrives: `Positions` can overtake the first `Arrived`, and the browser ignores it then.
- With `FEATURE_WORLD`, the server sends `Arrived` soon after each `LoggedIn`, and only
  after it `Place`, `Pieces`, `Sight` and `Positions`. Without the feature neither side
  sends any of the messages about the world.
- With `FEATURE_CHARACTERS`, `Arrived` comes after `LoggedIn` only if the player comes back into the
  world. Otherwise `Characters` comes instead, and `Arrived` answers `Enter`.
  [Characters](#characters) says more.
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
| `FEATURE_CHARACTERS` = 4 | [Registering](#registering) and everything under [Characters](#characters). It needs `FEATURE_WORLD` too |
| `FEATURE_ITEMS` = 5 | Everything under [Items](#items). It needs `FEATURE_CHARACTERS` too |
| `FEATURE_FIGHTING` = 8 | Everything under [Fighting](#fighting). It needs `FEATURE_ITEMS` too |
| `FEATURE_TALKING` = 11 | Everything under [Talking](#talking) and [The journal](#the-journal). It needs `FEATURE_ITEMS` too |
| `FEATURE_TRADE` = 12 | Everything under [Trade](#trade). It needs `FEATURE_TALKING` too, and offers of spells also need `FEATURE_FIGHTING` |
| `FEATURE_FIGURES` = 14 | Everything under [What others look like](#what-others-look-like), and `Item.dyes`. It needs `FEATURE_ITEMS` too |
| `FEATURE_RESTING` = 15 | Everything under [Resting](#resting). It needs `FEATURE_FIGHTING` too |
| `FEATURE_DYES` = 16 | Everything under [Dyes](#dyes). It needs `FEATURE_ITEMS` and `FEATURE_FIGURES` too, and washing also needs `FEATURE_TRADE` |
| `FEATURE_WEATHER` = 17 | Everything under [Calendar and weather](#calendar-and-weather), version 1 of its rules. It needs `FEATURE_WORLD` too, and `Own.cold` also needs `FEATURE_FIGHTING` |
| `FEATURE_CHOICES` = 18 | Everything under [Choosing a look](#choosing-a-look). It needs `FEATURE_FIGURES` too, and changing a look later also needs `FEATURE_TRADE` |
| `FEATURE_SPEED` = 9 | The message under [Change of speed](#change-of-speed). It needs `FEATURE_WALKING` too. It is apart from fighting, because items alone can already make a character slower |

Every browser and server knows the other messages on this page. A server that has several
characters for an account requires `FEATURE_CHARACTERS`. With one that does not know it, a
browser logs in as before, and `Arrived` follows `LoggedIn`.

### Numbers set aside

The parts that come next are made at the same time. So that they do not collide, each has
numbers of its own. The schema reserves them, and whoever adds a part takes its numbers out
of `reserved`.

| Numbers of | Characters | Items | Fighting and spells | Talking, journal, trade |
| --- | --- | --- | --- | --- |
| `Feature` | 4 | 5; 6, 7 are free | 8, 9; 10 is free | 11, 12; 13 is free |
| Members of `ClientMessage` and `ServerMessage` | up to 15 | 16 to 28, and 16 to 22; the rest up to 31 is free | 32 to 35; the rest up to 47 is free | 48 to 53; the rest up to 63 is free |
| `Refused.Reason`; 1 to 9 are for all | 10 to 15; the rest up to 19 is free | 20 to 37; 38 and 39 are free | 40 to 45; the rest up to 59 is free | 60 to 68; the rest up to 79 is free |
| `Thing.Kind` | | 3 to 5 | 6 to 8, all free | 9 to 11, all free |
| Fields of `Thing` | | 10 to 12 | 13 to 15 | 16; 17, 18 are free |
| Fields of `Sight` | | 6, 7, both free | 8, 9 | 10, 11, both free |

Anywhere else a part takes the next free number, and the one merged later moves on. So `FEATURE_FIGURES` came later and has
14, fields 19 and 20 of `Thing`, and 12 and 13 of `Sight`. `FEATURE_RESTING` came after it and has 15, field 21 of `Thing`, 14 of `Sight`,
and 64 of `ClientMessage`. `FEATURE_DYES` has 16, and belongs to the items otherwise.
`FEATURE_WEATHER` has 17, 64 to 67 of `ServerMessage`, 80 to 82 of `Refused.Reason`, and field 12 of `Own`.
`FEATURE_CHOICES` has 18, fields 2 and 3 of `Figure`, and 14 and 15 of `Refused.Reason`.

## Values

| Value | Allowed |
| --- | --- |
| Message from the browser | 1 byte to `max_message_bytes`; 4096 until `ServerHello` |
| Message from the server | 1 to 65,536 bytes |
| Features in a list | at most 64 |
| `name` in `Login`, `Register`, `MakeCharacter` and `NameCharacter` | 1 to 64 bytes of UTF-8 |
| `password` in `Login` and `Register` | 1 to 256 bytes of UTF-8 |
| `Register.invite` | 1 to 64 bytes of UTF-8 |
| Every token | exactly 32 bytes |
| `max_message_bytes` | 4096 to 65,536 |
| `login_seconds`, `silence_seconds`, `resume_seconds` | 1 to 3600 |
| `retry_seconds` | 0 to 3600 |
| `Characters.characters`, `Characters.looks` | at most 16, at most 64 |
| `Character.name` | at most 20 bytes of UTF-8; empty means none |
| `Character.look` | must be there |
| `request`, except in `Characters`; `number`, except in the look of a character; `character` and `look` in what the browser sends | not 0 |
| `Leaving.seconds` | 1 to 3600 |
| `Steps`, `Positions` | at most 1100 bytes for the whole message, on a WebSocket too |
| `Steps.steps` | 1 to 8, and `last` is at least their number |
| `Step.x`, `Step.y` | -127 to 127 |
| All numbers in `Corrections` together | 1 to 1200, one for each tick of a minute |
| `Arrived.plane` | 1 to 128 bytes of UTF-8 |
| `Arrived.chunk_tiles` | 1 to 255 |
| Every `arrival`, `own_id`, and every number of a thing or item | not 0 |
| `items` in `Inventory` and `Contents` | at most 256 |
| `gone` in them | at most 1024 |
| `Inventory.groups` | at most 32, each with a group that is not 0 |
| `Item.count`, `DropMoney.copper`, `UseBag.group` | not 0 |
| `quality_percent`, `condition_percent` | 0 to 100. Both 0, and `is_magical` not set, if the item is not `identified` |
| `Bag.weight_percent` | 1 to 100 |
| `Take` | with `thing` or `item` |
| `ItemDetails.facts` | at most 64, each with a name and a value |
| `ItemDetails.description`, `Reading.text` | at most 4096 bytes of UTF-8 |
| `Arrived.self`, `Arrived.walking`, and every `position` | must be there |
| `Walking.radius`, `Walking.speed` | 1/16 to 0.9, and more than 0 to 8 |
| `Walking.thing_radius` | 0 to 512 |
| `Pieces.chunks` | 1 to 1024 |
| `Chunk.names` | at most 32, each exactly 16 bytes |
| `x` and `y` of a chunk, tile, `UseExit` or `on_tile` | -2,097,152 to 2,097,151, the tiles that a position can reach |
| `Sight.things`, `Sight.moved`, `Sight.health`, `Positions.moved` | at most 256 each |
| `Sight.gone`, `Sight.tiles` | at most 1024 each |
| `facing`, every `direction` | 0 to 255 |
| `health_percent`, `Health.percent` | 0 to 100 and 5 to 100, in steps of 5 |
| `danger` | only of a `KIND_CREATURE` |
| `Sight.figures`, `Sight.conditions` | at most 256 each, a figure with `figure` |
| `Figure.parts` | at most 32, but a server sends [at most 20](#figures) for now |
| `FigurePart.slot` | not 0 |
| `FigurePart.name`, and each of `Item.dyes` | at most 40 letters `a` to `z`, digits and `_`; empty means none. A part has a name or `magic` |
| `FigurePart.colours` | at most 4, each 0 or 0x01000000 to 0x01FFFFFF |
| `people` | at most 16,777,215; 0 means none, and then there are no `choices`. Not 0 in `PeopleChoices` |
| Every list of `choices` | an even count, at most 64 pairs, and at most 256 bytes for all its numbers as Protobuf writes them |
| Options and values in it | at most 33,554,431. Options are not 0, and each is higher than the one before |
| `Characters.offers` | at most 16, each people only once, and at most 16 KiB for all as they are written |
| `PeopleChoices.options` | 1 to 64, each option only once, not 0 and at most 33,554,431. At most 1024 `values` in all of them together |
| `ChoiceOption.values` | each only once, and at most 16,777,215. Not empty without `any_colour` |
| `Service.offers` | must be there for `KIND_LOOK`. Its limits hold for every kind, but no other uses it |
| `Item.dyes` | at most 4 |
| `Item.dye_colours` | not more than `dyes`; each as in `FigurePart.colours`, and 0 where the name is empty |
| `DyePot.name`, `DyePot.colour` | as in `Item.dyes` and `FigurePart.colours`, and never empty or 0 |
| `ItemLook.parts`, `ItemLook.takes` | 1 to 4, and at most 4 |
| `ItemPart` | `slot`, `name` and `colours` as in `FigurePart`, always with a name. At most 4 `numbers`, each from 1 to the number of `takes` |
| `Dye.pot`, `Dye.item`, `Dye.number`, `Dye.count` | not 0 |
| `conditions` of a thing | at most 16 |
| `Sight.sitting` | at most 256 |
| `Sitting.from`, `Sitting.seated` | not 0; `seated` is not before `from`, and at most 200 ticks after it |
| `SpeedChange.from_step`, `SpeedChange.speed` | not 0; as `Walking.speed` |
| `Own.skills`, `Own.effects`, `Own.spells`, `Own.facts` | at most 64 each, a fact with a name and a value |
| `Own.effects_gone`, `Own.spells_gone` | at most 1024 each |
| `Own.quick_slots` | at most 32 |
| `slot` of a quick slot | 1 to 32 |
| `Cold.now`, `Cold.goal` | 0 to 100 |
| `Calendar.day_ticks` | 240 to 10,000,000 |
| `Calendar.day`, `Calendar.month`, `Calendar.year` | 1 to 28; 1 to the number of `months`; not 0 |
| `Calendar.months` | 1 to 24 |
| `fixed_hour`, `fixed_month` | 0 to 23; as `month` |
| `Month.temperature`, `AreaStart.warmer` | -100 to 100 |
| `Weather.areas`, `Weather.areas_gone` | at most 64 each, and each area only once in both together |
| Every name of an area | 1 to 128 bytes of UTF-8 |
| `AreaStart.ground` | must be there |
| `Ground.snow`, `Ground.wet` | 0 to 100,000 |
| `AreaWeather.lines` | at most 8, each `kind` only once |
| `WeatherLine.points` | 1 to 32, each with a larger `tick` than the one before |
| `strength` of a point | 0 to 100 |
| Every number of a skill, effect or spell, every `level` in `Progress`, `max_health`, `Hit.on` | not 0 |
| `Skill.progress` | must be there |
| `description` of an effect or spell | at most 4096 bytes of UTF-8 |
| `hits`, `acts` and `shots` in `Fight` | at most 256 each |
| `Shot.from`, `Shot.to` | must be there |
| `Shot.ticks` | 1 to 200 |
| `Act.ticks` | 0 to 200, with `KIND_DRAW` not 0 |
| Every number of a speech, answer, quest, part or offer; `Need.count`, `Accept.count` | not 0 |
| `Answer` | with `answer` or `typed`; `typed` has 1 to 128 bytes of UTF-8 |
| `Speech.parts`, `Speech.answers` | at most 64, at most 16 |
| The `text` of all `Speech.parts` together | at most 4096 bytes of UTF-8 |
| `QuestPart.text`, `Service.description` | at most 4096 bytes of UTF-8 |
| `Choice.text`, `Line.text` | 1 to 256 and 1 to 4096 bytes of UTF-8 |
| `Line.seconds` | 0 to 3600 |
| `Journal.quests`, `Journal.parts` | at most 64 each |
| `state` of a quest or part | not 0 |
| `Need.have` | at most `count` |
| `Trade.offers`, `Trade.prices` | at most 256, at most 1024 |
| `Journal.quests_gone`, `Trade.offers_gone`, `Trade.prices_gone` | at most 1024 each |
| `Accept.count` | at most 65,535 |
| Every `price` | at most 2^48 - 1 |
| `Offer` | with `item`, `spell` or `service`, and at most 16 `costs` |
| Every other text about the world, characters, looks, items, fighting, talk and trade | at most 128 bytes of UTF-8; empty means none |

Size is checked before anything is read. A message that is too large, damaged or has a
value outside this table has no effect. The server answers it with `Goodbye` and
`REASON_BAD_MESSAGE`. The browser closes the connection, does not come back by itself, and
says that the server sent something it cannot read.

The server decides which login names and passwords it accepts, and how many messages and
logins.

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
- **`Login`** ends every earlier token of that account. An older connection ends with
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

### Registering

`Register` makes an account and logs in to it, so its answers are those of `Login`. It needs an
invite code, which the player has from whoever runs the server.

- **The order.** The server checks the limit first, then the code, and only then whether it can save, the
  name and the password. `REASON_WRONG_INVITE` does not say whether the code is unknown, too old or used
  up. So only somebody with a valid code
  can find out by `REASON_NAME_TAKEN` which login names exist. Only a new account uses the code up.
- **Limits.** The server counts every `Register` like a failed login, also one that succeeds, and
  answers `REASON_TOO_MANY_ATTEMPTS` when there are too many.
- **A lost answer.** If the connection breaks before the answer, the account may already exist. The page
  then tries `Login` with the same name and password, and `Register` again only if that is refused.
- **Secrets.** Neither side writes a code to a log, and the server stores only a hash of it.

## Characters

With `FEATURE_CHARACTERS`, an account has up to 16 characters, and at most one of them is in the
world. After login the player is **at the list** and picks one or makes one.

| The player is | since | Until |
| --- | --- | --- |
| At the list | `Characters` | `Arrived` |
| In the world | `Arrived` | `Characters` |

- After `Login` and `Register` the server sends `LoggedIn` and then `Characters`.
- After `Resume` it sends `LoggedIn`, and then `Arrived` if the player was in the world with a
  character that is still there, or `Characters` if not.

The token belongs to the account's one session, wherever the player is.

### The list

`Characters` holds the whole list and all looks for a new character, and replaces the ones
before. It comes when the player gets to the list, as the answer to `MakeCharacter` and
`NameCharacter`, and whenever something in it has changed while the player is there. `request` names
the request that it answers, or is 0.

- `number` names a character or a look on this connection. It stays the same in every list, and says
  nothing about other accounts.
- `in_world` says that the character is still in the world, for example after a login from elsewhere.
  Whoever enters with it goes on where it stands. If nobody does, it leaves by the same rule as after a
  break: `resume_seconds` after the player last had it. Later breaks do not make this longer.
- `race` and `gender` say what a look is, `image` and `animation` how it is drawn.

**Names.** A character's name is not the login name. Everyone who sees the player sees it, in
`Thing.name`. It has 4 to 20 letters from A to Z in either case, digits, spaces, hyphens and
apostrophes. It starts and ends with a letter or digit and has no two spaces in a row. The fixture
lists examples under `character_names`. The server can refuse more names, and
`REASON_NAME_NOT_ALLOWED` does not say why.

`REASON_NAME_TAKEN` says that a character has the name, in whatever case. This is the one answer that
tells of something the player cannot see, so the server allows at most five of them in a minute, and then
answers `REASON_TOO_MANY_ATTEMPTS`.

**A character without a name** has an empty one, for example because it is older than this
rule. It cannot enter (`REASON_NAME_MISSING`) until `NameCharacter` has given it one. For a character that
has a name, `NameCharacter` is refused with reason 0.

### Entering and leaving

- **`Enter`** leads into the world. The answer is `Arrived`, with a higher `arrival` than any before on
  this connection.
- **`Leave`** leads back to the list. The answer is `Characters`. The server never moves a player from the
  world to the list in any other way.
- **Waiting.** A character that was attacked a moment ago cannot leave at once. The server then
  sends `Leaving` with the time, once. Until the time is over the character is in the world and can be
  hit, and the player can play on. This also happens at `Enter`, if another character of the account is
  still in the world and has to leave first. The browser counts the seconds itself, but the waiting
  ends only with an answer: `Refused` with the number, `Characters` with the number for `Leave`, or `Arrived` for
  `Enter`. Other messages of these kinds do not end it: during a waiting `Leave`, `Arrived` says that the player got to
  another plane, and during a waiting `Enter`, `Characters` with 0 says that the list has changed.
- **`Stay`** ends the waiting. The server refuses the request that waited with `REASON_STAYED`, and the
  player stays where they are: in the world, or at the list. If nothing waits under this number, the
  server ignores `Stay`, because the answer may have been on its way.
- **A break in the connection** ends the waiting too. The character stays in the world for as long as
  it would have without the request.

### Requests

`MakeCharacter`, `NameCharacter`, `Enter` and `Leave` have a number, `request`. The browser counts them from 1
on each connection. `Characters`, `Leaving` and `Refused` name it. The server only gives the number back and does
not compare it with earlier ones. Requests of later parts work the same.

- `Refused` gives a reason and never a text. The page finds the words. Reason 0 stands for everything
  that a correct page does not cause, such as a number that is not in the list.
- The browser sends one of these four only when the one before has been answered. While one waits,
  another is a bad message. `Stay` is not one of them.
- `MakeCharacter`, `NameCharacter` and `Enter` are bad messages in the world.
- **Messages can cross.** What the browser sends for the world until it receives `Characters` can arrive
  when the player is already at the list. So if there was an `Arrived` on this connection, the server ignores such
  messages at the list: `Steps`, `UseExit`, `Corrections` and the requests about items, in a fight, for resting, in a talk and in a trade, which get no
  answer then. Without one they are bad messages. `Leave` cannot
  cross, so at the list it is always one.
- After `Characters` the browser sends none of them until the next `Arrived`, and ignores `Positions` that come
  late. It forgets its unconfirmed steps and never sends them again. The numbers of its steps go on, also in
  `last_step` of the next `Arrived`, and so do those of the things in sight.

### When the server cannot save

`Saving` with `failing` says that the server cannot save what players do, so that what happens now would be
lost if it stopped. It can come at any time after `LoggedIn`, and comes again without `failing` when saving
works. On a new connection saving works until the server says otherwise. Meanwhile the
server lets nobody new in: `Register`, `MakeCharacter`, `NameCharacter` and `Enter` get `REASON_CANNOT_SAVE`.
Whoever is in the world stays and can come back, and `Enter` works with a character that is `in_world`.

## The world

What never moves comes in **pieces**, which the browser fetches over HTTP and keeps. The
messages say which pieces there are, and everything that moves or changes.

**Places.** A position has a level, and `x` and `y` in units of 1/1024 tile. `x` grows
to the east and `y` to the south. The tile of a position is `x / 1024`, rounded down.
Height follows from the ground of the tile; `above_ground` is only for what is above it.

**Ticks.** The server moves the world 20 times a second and counts each tick. `tick` says
after which one something was so. It only grows during a connection.

### Arrived

`Arrived` starts a picture of the world: after login or `Enter`, after coming back, and when the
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
fit into one message, the server sends several with the same tick. In a crowd it may also tell of new things only in later
ticks. Until then they count as not in sight, in every other message too. The player's own character, and whatever has a `body`, are never held back.

- **`things`**: new ones, and those that look different now. A `Thing` replaces all that was
  known about it.
- **`moved`**: only the position and facing changed. The server sends this where
  something stops, and whenever something is moved in another way than by walking. It
  need not send each step of the way, because `Positions` does.
- **`health`**, **`figures`**, **`conditions`** and **`sitting`**: only this changed. One thing can be in several of these lists and in `moved`, and each
  replaces only its own part. What is in `things` is in none of them.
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
player's own character is only in `self`; the browser turns it the way it walks, and
[to what it shoots at](#requests-in-a-fight). The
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
- gives a player's `Thing` the name of the character, and never tells others a login name;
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
on from the new position. On a new connection there are none, nor after the
[list](#entering-and-leaving).

**Exits** that work by themselves (`takes_along`) need no message. `UseExit` uses one that does not: the
stair or portal on the tile that it names. The server waits up to a second until the middle of
the body is on that tile, because the steps there may still be on their way. Only the newest
`UseExit` waits, one with another `arrival` than the last is ignored, and none survives an `Arrived` or a use. So a second press cannot take the
player back. If there is no exit, or the player may not use it, nothing happens and nothing is said.

### Change of speed

With `FEATURE_SPEED` the speed of the player's character can change, for example when it carries too much.
`Sight.speed` names the new speed and the first step that has it. Steps before that keep the one before, also if they
arrive or are repeated later.

- **`from_step`** is higher than every step that the server has used or left out, and not lower than that of an earlier
  change. With the same number the later change counts. If the server names a step some way ahead, the message
  arrives before the browser makes that step, and nobody sees a jolt. It names one at most 20 steps ahead, a second of walking.
- **No false corrections.** `Positions.sights` says how many `Sight` messages came before, so the browser never
  uses a `self` before it knows the speeds of the steps in it. As soon as a `Sight` with `speed` arrives, and before it uses a newer
  `self`, it goes over its waiting steps again, each with its own speed. What it foresees anew replaces what it had foreseen, also for [Corrections](#corrections).
- **`Arrived` ends all changes**, those still ahead too. `Walking.speed` counts from the step after its `last_step`.
- `speed` must be used exactly as sent, as in `Walking`.
- It is only told of the player's own character. How fast others go is seen by their positions.

Without the feature the server still decides how fast the character is, and the browser is corrected.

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

## Items

With `FEATURE_ITEMS` the server says what the player carries and wears, what lies on the ground and what is in
an open chest or corpse. It decides everything, and the browser shows it. Without the feature it sends
neither the messages below nor things of the kinds `KIND_ITEM`, `KIND_CHEST` and `KIND_CORPSE`.

### An item

An `Item` is a stack of equal ones. Its number counts for this connection, in a count of its own apart from that
of things. It stays while the stack is in the same place: carried, or in what is open. In another place
it has a new number. If only a part goes, the rest keeps the number. What is said about an item replaces all that was said before.

- **`name`** is for one, `plural` for several if it differs. `given_name` is what a player has called it.
- **`group`** is the part of the inventory where it belongs. A group that the browser does not know counts as
  `ITEM_GROUP_MATERIALS`.
- **`worn`** says where it is worn. `fits` says where it can be worn, and `use` what `UseItem` does with it. So
  the browser needs no list of kinds. Unknown values of `use` count as `ITEM_USE_OTHER`, of `fits`
  and `worn` as places without a picture. The server finds the place for something whose `fits` is unknown if `Wear` has none.
- **`grams`** is for one, without bags. This and every other weight that is larger than its field can hold is sent as the largest.
- **`dyes`** has a place for each different colour of the item's look, in the order in which they first come in all its parts. So one dye
  for the metal colours the chest and the shoulders of plate mail alike. An empty or missing one means that this colour is not dyed. The names are those
  of the world, such as `dark_red`; the page can show `_` as a space. It comes only with `FEATURE_FIGURES`.
- **Money** that is carried is only in `Inventory.money`, never an item. Elsewhere it is an item with `copper`. It is
  taken as a whole.

### What is carried

`Inventory` comes after the first `Arrived` in the world, that is after `Enter` and after coming back, and starts with
`is_start`. An `Arrived` for another plane changes nothing about it. Later ones say only what is new,
different or gone. The browser forgets everything about items when it gets `Characters` or connects anew.

- **In parts.** As long as `has_more` is set, the next `Inventory` belongs to this one. The browser shows the
  parts together when the last one is there. The server waits until a part has gone out before it sends the next, and
  sends no other changes of the inventory in between. The same is true of `Contents`.
- **What is missing has not changed.** A whole list has `money` and `load` in its first message.
- **`groups`** gives the weight of each group before and after its bags, and how many bags it has room for.
  A group that was never mentioned has nothing in it and no room for bags.
- **`load`** is what counts in the end, and the limit above which the character gets slower.
- **Bags** are items too. `used_for` names the group whose slot a bag is in, and the bag then weighs as a worn item.

Equal items form one stack, so the player cannot split one up inside the inventory. The requests have a `count` instead.
Items with different dyes are not equal. `dyes` shows why, with `FEATURE_FIGURES`.
But what is worn, lit or in a bag slot is always a stack of its own:

- `Wear` takes one of a stack, but the whole stack of ammunition and of what is thrown. `UseBag` takes one, and
  so does `UseItem`, for example to light one of several lamps.
- That one gets a new number if others remain. So `Wear` twice with the number of two equal rings, one for each hand, wears both.
- When it comes off or goes out, it joins the equal ones again, unless it is not identified. If there are any, its number is `gone`.

### On the ground

Of the items on a tile, only the one that was dropped last is in sight, as a `Thing` with `KIND_ITEM`. `count` says
how many it is, and `others` how many stacks lie below it. If somebody takes it, the next one comes into sight as a new
thing. So a heap of a thousand things costs those who see it no more than one.

`opens` is set for whatever this player may try to open: every item on the ground, every chest, and corpses that
are not kept for others.

### Opening

`Open` shows what is in a chest or corpse, or all items on the tile of a `KIND_ITEM`. The server sends `Contents`, starting with
`is_start`, and then `Done`. From then on it sends what changes there, also when others take or add something.

- Only one thing is open at a time. `Contents` with `is_start` closes the one before without another message. Until
  then the one before stays open and its changes still come, also if the server refuses `Open`.
- The numbers of the items in it end when it closes. Opened again, they are new.
- `Closed` says that the server has closed it, for example because the player went away or it is gone. `Contents.thing`
  and `Closed.thing` are the number that `Open` named, also if that thing itself is gone from a tile
  where others still lie.
- `Close` closes it from the browser's side. The answer is always `Done`, also if that thing is not open any more, and
  then nothing else closes.
- `Arrived` closes it too, without a message.
- `Closed`, `Arrived` and another `is_start` also end a list of `Contents` that has not all come. Nothing more of it
  comes, and the browser forgets its parts. If this happens to the list for an `Open`, the answer is `REASON_GONE`, and nothing is open then.
- **What is open is only what the server's messages say, in their order.** The page can hide a window as soon as the
  player closes it, but goes on reading `Contents` until the answer to `Close`. So nothing is mixed up if the same thing is closed and
  opened again at once.

### Requests about items

These have a `request`, counted together with those under [Characters](#requests). The browser need not wait for one
answer before it sends the next, but at most 16 of them may wait, those [in a fight](#requests-in-a-fight), for [resting](#resting), in a talk and in a trade included. More are too many messages, and the server ends the
connection with `REASON_TOO_MANY_MESSAGES`. It works through them in order, and begins the next only when the answer to the one before is
on its way, with all parts of a list. So a slow connection holds up only its own requests. `Leave` begins in this order
too, but while it waits, requests about items go on. Each gets exactly one
answer: `Refused`, `ItemDetails` for `Examine`, `Dyed` for [`Dye`](#dyeing), and otherwise `Done`. What a request has changed is
sent before `Done` and `Dyed`. If the player leaves the world or the connection breaks, the open ones get no answer.

| Request | Does |
| --- | --- |
| `Take` | Takes from the ground in sight, or out of what is open |
| `TakeAll` | Takes all that can be carried out of what is open. Refused only if nothing could be taken |
| `Drop`, `DropMoney` | Lays something down where the player stands |
| `Put` | Puts something into what is open. If `thing` is not open at that moment, it is refused with `REASON_GONE` |
| `Wear` | Puts an item on; what was there comes off. `slot` chooses between places, such as the two for rings. With 0 the server chooses |
| `TakeOff` | Takes an item off, or a bag out of its slot |
| `UseBag` | Puts a bag into a free slot of a group |
| `UseItem` | Eats, drinks, reads, lights or puts out, or uses it on another item, a thing or a tile. What the player reads comes as `Reading` before `Done`, a long text as several, whose `text` belongs together |
| `Examine` | Asks for `ItemDetails` of an item that is carried, in what is open, or in an offer of the open [trade](#trade) |
| `Open`, `Close` | See above |

- **`count`**: 0, or more than there are, means all. A request either works for the whole count or is refused; only
  `TakeAll` can work in part.
- **`DropMoney`** with more than the player has is refused with `REASON_GONE`.
- **A number that the player does not have, or not any more,** gets `REASON_GONE`, whether or not something has it elsewhere.
- **`on_tile`** has the `arrival` of the last `Arrived`, as `UseExit` has. If the server has sent another since, the
  answer is `REASON_GONE`.
- **`facts`** in `ItemDetails` have names from the [world](https://github.com/atrinik/content/blob/main/docs/WORLD_FIELDS.md),
  such as `protection.fire`, and a number in thousandths or a text. The page leaves out names that it does not know.

### Piercings

A server can demand that places such as ears, brow, nose, lip and belly are pierced before anything is worn there. Which places these are is up to the server.

- `Wear` gets `REASON_NOT_PIERCED` where this has not been done. The item can be carried, bought and sold all the same.
- A [service](#trade) of the kind `KIND_PIERCE` does it, once for each place. It has no `for_item`, and its name and text say which place it is for. If that is pierced already, or with a `count` other than 1, the answer is `REASON_NOT_POSSIBLE`, and nothing is paid.
- After that jewellery goes in and out there like anything else that is worn, without a service. The place stays pierced.
- No message says which places are pierced, neither to others nor to the player's own page. That learns it from the refusal.

### What a player may not know about items

A changed client sees every message, so these rules bind the server:

- **An item that is not identified** says only what is true of its plain kind: name, picture, weight, group, where it
  fits, its use, and as a bag its plain `weight_percent`. Added to that are its `count`, its `dyes`, where it is worn, whether it is lit or can be
  dropped, and the name that a player gave it. That it is not identified is told; its quality, condition, magic and curse are not. Both
  implementations refuse to write such an item with the first three. Its `copper` in `ItemDetails` is the price of its plain
  kind, and its `facts` and `description` give nothing away.
- **Trying it out** may tell more: that a level is too low, or how much a bag in its slot really takes off.
- `curse` is only sent once the player can know of it: the item is identified, or the curse has held it
  (`REASON_CURSED`).
- **Such an item never joins another**, also not one that looks the same. Two that did not join would show that
  they differ.
- **`opens` is set for every chest.** That one is locked or has a trap is told only as the answer to `Open`.
- What is in a chest or corpse, and how much, is told only when it is open. For a corpse that is kept for others,
  nobody is told for whom.
- What others carry or have open is never told. Of what they wear, only the [figure](#what-others-look-like) is.
- **`dyes`** are told of an item that is not identified too, because everybody can see them.
- **The own figure** shows whether a worn item is magical, and whether it is fire, cold or lightning, also if it is not
  identified. That is trying it out. The `Item` still does not say it.
- `REASON_OUT_OF_REACH` is only for things in sight. For anything else the answer is `REASON_GONE`.

## What others look like

With `FEATURE_FIGURES` the server tells what somebody looks like by what they wear, and in which state they are.
Without it `figure`, `figures`, `conditions` and `dyes` are empty. A server whose world has no looks does not offer it.

### Figures

`Thing.figure` is there for every player, also for the own character, and also if nothing that is worn shows. Then it has no parts. The page draws it on the body that
`animation` names. It is a list of parts:

- **`slot`** says where the item is worn. One item can have several parts, such as plate mail its chest and shoulders.
- **`name`** says what to draw, from the [figures](https://github.com/atrinik/content/blob/main/docs/FIGURES.md) of the content. It is empty for an item without a
  picture, such as a ring, and then only its `magic` shows. Something without a picture and without magic is not told at all.
- **`colours`** are for the areas of the part that can have one, in the order of the content. 0, or none, is as the picture has it. Others are red, green
  and blue, with 0x01000000 added, so black differs from 0. A new dye thus needs no new page.
- **`magic`** is a gleam, flames, frost or sparks. An unknown one counts as a gleam. If an item has several parts, each has it.
- **Of parts that cover the same place** the page draws the first. So the server sends a cloak before armor, and armor for the legs before boots.
- **`SLOT_WEAPON` and `SLOT_RANGED`** can both be there. The page shows the weapon, and the other from `KIND_DRAW` on and after a shot.
- **`SLOT_UNDERCLOTHES` and `SLOT_SOCKS`** are under all other clothes, socks over underclothes. So they come last, socks first. The server does not know what covers
  them, and tells them also when something does. What is drawn over them where nothing else is worn is up to the page. They came later, so an older page
  leaves them out.
- **A name that the page does not know** counts as empty, so its magic still shows. A part with an unknown slot is left out. In both places the
  page draws plain clothes, as where nothing is worn.
- **`people` and `choices`** say what the player has [chosen](#choosing-a-look). Without them the page takes body, skin and hair as for everybody who has chosen nothing.
- **Jewellery** comes before socks, in the order hair, hat ornament, ears, wrists, ankles. What is worn at brow, nose, lip and belly is not told, not even its magic, because it is too small to see.
  The page draws `SLOT_HAT_ORNAMENT` only on a hat. These places came later too, so an older page leaves them out.
- **What goes beyond 20 parts** the server leaves out. A page has to accept 32, so that servers can send more later. Pages with a protocol
  up to 2.48 take a figure with more than 20 for a bad message and end the connection. A server must therefore not send more before it can tell such pages apart.
- **More than 16 conditions** are left out as well.

Creatures and townspeople have no figure. The page draws whatever has none as before, by its `animation`.

### Conditions

`Thing.conditions` says what everybody can see about the state of a player or creature, also of the own character: weakness after a death, poison, disease, sleep, confusion, paralysis,
slowness, fear, blindness. The page ignores those that it does not know, and 0. What acts on the own character is still told in full by `Own.effects`.

### Changes

- `Sight.figures` has whole figures, and `Sight.conditions` whole lists. An empty list of conditions ends them all. The page ignores numbers there that it does not know.
- A `Thing` that is sent again has its figure and conditions again, because it replaces all. The figure is never left out: it is the one that
  was told last, or the newest, which then counts as told.
- **Figures of others may come late.** The server tells one at most once a second, and in a crowd spreads newcomers and new figures
  over several ticks. A figure of 10 parts has about 300 bytes, and the largest 1590 with 20 parts. So 200 newcomers may not fit into one message. The own figure
  comes at once. Conditions come in the same tick, for at most 200 things; the rest follow in the next.

### What a player may not know from looks

- **Never sent:** the name of what others wear, whether it is identified, its quality, condition, level, a curse, how
  strong its magic is, or what it does beyond the kind that shows. The look can still give an item away, because the content is public, and a look
  that changes can show that an item was just identified.
- **A part depends only on** the slot, the picture that the owner sees, the dyes, and the kind of magic. An item that is not identified has the look
  of its plain kind, and its real magic.
- **`magic`** does not say whether it is good or bad. The server shows it for every enchantment, also a harmful one. Only for [jewellery that is too small to see](#figures) it shows nothing.
- **Nothing is sent if the figure stays the same**, for example after one ring without magic replaced another. A message would show that something was done.
- **Conditions** come without their strength, how long they last, or who caused them. That somebody is invisible, or slow from
  a heavy load, is never told as one.

## Dyes

With `FEATURE_DYES` a player can dye items. Without it `Item.dye`, `Item.dye_colours` and `ItemDetails.look` are empty, a pot of dye looks like any other item,
and nothing is told of services for washing. Dyes themselves are told with `FEATURE_FIGURES` alone.

**What a dye is called and looks like** comes from the world. The page needs no list of them, and the server never sends one. A new dye needs no new page.

- **`Item.dye`** says that the item is a pot of dye: its name, its colour, and whether it is for metal. All others are for cloth, leather and wood. A pot is always identified.
- **`Item.dye_colours`** are the colours of the names in `dyes`, so that a list can show them. 0, or none, means that there is no dye, or that the world does not know it any more.

### What can be dyed

**`ItemDetails.look`** says what the item looks like when it is worn, and what can be used on which colour. With it, and the colour of a pot, the page can show an item in a dye
before anything is used up. That works for all items that can be examined, also those in an offer.

- **`parts`** are what the item would have in a [figure](#figures): place, name and present colours. Its order is the same. They have no `magic`: whether an item is magical is said by `Item.is_magical`, and
  the page can take the kind from the own figure while the item is worn.
- **`numbers`** has for each area of a part the number of its colour, from 1, as in `Item.dyes`. Areas with the same number, also in two parts, are always dyed together. An area for which there is none cannot change.
- **`takes`** says for each number what can be used on it: a dye for cloth, leather and wood, one for metal, or nothing. The page treats an unknown one as nothing.
- **An item that is not identified takes nothing**, because it can have another look afterwards. Its `look` is that of its plain kind.
- Without `look` there is no picture of the item when it is worn, and it cannot be dyed.
- **`look` is as of the answer.** After the item has changed, for example because it was washed or identified, the page asks again with `Examine`.

### Dyeing

`Dye` uses up one pot and dyes one colour of one item. The character must carry both; the item may be worn, and may be cursed. The rules are those of the [requests about
items](#requests-about-items), and `Dye` counts among them.

- **One of a stack** is dyed and leaves it. The rest keeps the number.
- **`Dyed.item`** is the number that the dyed item has now. It is another one than before if the item has left a stack, and also if it has joined an equal one. The page needs it to
  dye the next colour. `Inventory` comes before `Dyed`, so the page knows the number already.
- **A dye that was there is replaced** and lost. Nothing asks again, so the page should.
- **`count`** is how many the stack of the item has, as the page has shown it. It is there so that a second click cannot dye the next one: if there are not so many, or more, the answer is `REASON_GONE`.
- `REASON_GONE` also if the character does not carry the pot or the item, for example because it lies in a chest or is on offer.
- `REASON_CANNOT_USE` if `pot` is no pot of dye.
- `REASON_CANNOT_DYE` if the look has no colour with this `number`, or it does not take this kind of dye. That is so for every number of an item that is not identified or has no look.
- `REASON_SAME_DYE` if this colour has this dye already.
- `REASON_TOO_MANY_ITEMS` if one of a stack would become a stack too many. A last pot makes room for it.

Refused requests use up nothing.

### Washing

A [service](#trade) of the kind `KIND_WASH` takes all dyes off an item, also unknown ones. It has `for_item`, and like every such service a price for each of the player's items
that it can be done to: those that have a dye. The price can be 0. The dyes are lost.

### What a player may not know about dyes

- **Which dyes there are** is told only by pots and dyed items that the player can see.
- **`look` and `takes`** depend only on the picture that the player sees and on whether the item is identified, and `colours` also on its dyes. So they tell nothing that `Item` and the figure do not.

## Choosing a look

With `FEATURE_CHOICES` a player can choose how a character looks, such as its body, skin and hair, and everybody sees it. A server whose world has no list of choices does not
offer the feature. Without it `people`, `choices` and `offers` are empty, nothing is told of services for looks, and the server ignores what the browser sends in `choices`.

**The numbers are those of the content** ([ADR 0011](https://github.com/atrinik/server/blob/main/decisions/0011-look-choices.md)). They mean the same in every release of it. The page has their names, colours and pictures from its own release, and the server never sends them.

- **`people`** is such as human or dwarf. It follows from the race of the character and never changes. The browser never sends it.
- **`choices`** are pairs: an option, such as the hair style, and its value. The options rise, so none comes twice.
- **A value** of 1 to 16,777,215 is an entry of the list. One with 0x01000000 added to red, green and blue is a colour. **0 is none that was chosen**, such as a bald head or a shaven face.
- **An option that is not there was not chosen.** That is not the same as 0. The page then shows it as without choices: the body by `animation`, skin and hair colour by the name, the hair and beard that the body has.
- **The body is one of the options.** `Look.gender`, `image` and `animation` stay those of the gender, whatever body was chosen.

### Where it is

| Field | Has |
| --- | --- |
| `Figure` | Both, or neither if nothing was chosen |
| `Look` of a character in the list | `people` always, and the `choices` |
| `Look` for a new character | `people` always, no `choices` |
| Either, of a character whose people the world does not know any more | Neither. The server keeps what was chosen |
| `MakeCharacter.choices`, `Accept.choices` | What the player has chosen |

What the page does not know never keeps it from showing somebody:

- An option that it does not know it leaves out. A value that it does not know, or has no picture for, counts as not chosen.
- With a `people` that it does not know it takes the body that `animation` names, and the values that it knows.

### What is offered

`PeopleChoices` has for one people the options and their values, in the order for the screen, and with `any_colour` every colour besides. **The server says what it offers, not which release of the content it has.** The page shows of it what it can draw.

- `Characters.offers` has one for each people that can choose something. They are all in every `Characters`, like `looks`. A people without one can choose nothing.
- `Service.offers` has the one for the player's own character, because the page may have been loaded anew since.
- A value that is not offered any more can still be in the `choices` of somebody.

### With a new character

`MakeCharacter.choices` has only what the player has chosen, and is empty if that is nothing. If one of it is not offered to the people of this look, the answer is `REASON_LOOK_NOT_OFFERED`, and no character is made.

### Changing it later

That is a [service](#trade) of the kind `KIND_LOOK`, without `for_item`. `Accept` takes it with `choices` and a `count` of 1.

- **What is not in `choices` stays as it is.** So a page keeps what it does not know. Nobody can go back to having chosen nothing.
- **The server is strict only about what changes.** A pair that the character has already is allowed, also if it is not offered any more. Any other must be offered, or nothing happens and the answer is `REASON_LOOK_NOT_OFFERED`.
- `REASON_SAME_LOOK` if nothing would change, also with empty `choices`. Nothing is paid then.
- `REASON_GONE` for `choices` with any other offer. `REASON_NOT_POSSIBLE` for a `count` other than 1.
- The own figure comes before `Done`. Others see it as every [new figure](#changes).
- If only the first change is free, that one and the paid one are two offers. After the first the free one is `gone` and the other comes, so a second click gets `REASON_GONE` and pays nothing.

### What a player may not know from choices

- What somebody has chosen is there for all to see. That they have chosen at all is told with it.
- **`offers` say nothing about others.** They depend only on the world and on the people.

## Fighting

With `FEATURE_FIGHTING` the player picks a target, and the character strikes by itself while it is in reach. The server
decides everything: who is hit, how much, and when the character can act again. Without the feature it sends
none of the messages below, and leaves `health_percent`, `danger`, `can_be_attacked` and `Sight.health` empty.

### The own state

`Own` says how the player's character is. The first one comes after the first `Arrived` in the world, as
`Inventory` does, and starts with `is_start`. If the state does not fit into one message, others follow, and the server may
wait between them, as with `Inventory`. Later ones say only what is new, different or gone; **what is missing has not changed**. An `Arrived` for another
plane changes nothing about it. The browser forgets everything here when it gets `Characters` or connects anew.

- **`vitals`**: health and mana in whole points, rounded up. So 0 health is never sent for somebody who lives. A whole
  state has `vitals` and `progress`.
- **`busy_ticks`**: all actions share one timer. A strike, shot or spell starts it, and it is over so many ticks after the message.
  The page counts them with its own clock, 20 a second, and only for display.
- **`progress`** and **`skills`**: level and experience, and where the level began and ends, so that the browser needs no
  table. Money and weight are in `Inventory`.
- **`effects`**: what acts on the character for a time. The page counts `seconds` down for display; the effect is over
  only when it is in `effects_gone`. The weakness after a death is one, and so is poison. An unknown `kind` counts as 0.
- **`spells`**: those that the character knows. An unknown `aim` counts as 0.
- **`facts`**: strength, armor class, protections and the like, named and counted as in `ItemDetails`.
- **`quick_slots`**: see below. A slot that was never mentioned is empty.

### Target

`Target` picks a creature or player in sight, or nobody, and says whether to attack. `Targeted` says what the
character has now. It comes after every change, before the `Done` of the `Target` that made it, and also when the server changes
the target: whoever is attacked while `attacks` is set, and has no target, gets the attacker as target, if that one is in sight.
Without `attacks` being hit changes nothing here.

- While `attacks` is set, the character strikes whenever the target is within reach, nothing is between them, and the
  last action is over. The player walks freely meanwhile, except to [shoot or cast](#requests-in-a-fight). A strike has no answer of its own.
- A player can be a target too, for a spell that helps. To attack someone without `can_be_attacked` is refused with
  `REASON_WRONG_TARGET`.
- `attack` without a target stands ready: the next target is attacked at once.
- A target that is dead or out of sight is none any more. `Arrived` ends target and attack without a message.
- Something that is neither a creature nor a player gets `REASON_WRONG_TARGET` too.
- Only the order of the server's messages counts, as with [Opening](#opening). So nothing is mixed up if the player and the server pick
  at the same time: the one that the server handles later wins, and the last `Targeted` names it.

### Requests in a fight

They follow the rules of the [requests about items](#requests-about-items): one count, one order, and at most 16 waiting
together. Each gets `Done` or `Refused`. Only a `Shoot` with a bow can get its answer later, as said below.

| Request | Does |
| --- | --- |
| `Target` | See above |
| `Shoot` | Shoots or throws once with what is worn at `SLOT_RANGED`, wands and rods included |
| `Cast` | Casts a spell once |
| `SetQuickSlot` | Puts a carried item or a spell into a quick slot. With neither it empties the slot |

- **Where to.** `thing` is somebody in sight, `direction` counts like `facing`. With neither it goes to the target. A shot and a spell with
  `AIM_LINE` fly towards that and hit the first enemy on the way. A spell with `AIM_PLAYER` helps that player. Without `thing` it helps the
  target if that is a player, and otherwise the caster. A spell with aim 0 needs neither.
- **`REASON_WRONG_TARGET`** is the answer if a shot or a spell with `AIM_LINE` goes to somebody without `can_be_attacked`, the player's own character
  included, and if the `thing` for an `AIM_PLAYER` is no player.
- **`Done`** says that the shot or spell is on its way, not that it hits.
- **Nothing waits for the last action.** A `Shoot` or `Cast` that comes before it is over gets `REASON_INTERRUPTED` at once. It costs nothing and
  changes nothing, so a page need not show it. If something else is wrong too, such as too little mana, that is the reason.
  The same holds until the browser has been told of an `Arrived`. An item whose spell flies always gets `REASON_NOT_POSSIBLE` before the last action is over.
  Only a `Shoot` with a bow can come earlier, by as many ticks as its drawing takes. So the arrow can fly as soon as the last action is over.
  While `attacks` is set and the target is within reach, the next strike begins as soon as the last is over. So the player has to switch `attacks` off to cast or throw.
- **A bow is drawn before each arrow.** [`KIND_DRAW`](#what-happens) says so to everybody in sight. The arrow flies when it is drawn, and `busy_ticks` begin then.
  - The answer to the `Shoot` comes when the arrow flies, or when it is certain that it does not. It holds up no other request.
  - What the shot needs is checked when the `Shoot` arrives and again when the arrow would fly. Where it goes is settled when the `Shoot` arrives, also without `thing` and
    `direction`: a target picked later changes nothing. If the settled target is gone, the answer is `REASON_GONE`.
  - A newer `Shoot` with the bow takes over the drawing, which takes no longer by that. A `Cast` ends it. Both only if they are not refused. Then the older `Shoot` gets `REASON_INTERRUPTED`. So
    does one whose character sits down, dies or gets to another plane, or if something else that shoots takes the place of the bow.
    If the player leaves the world or the connection breaks, it is dropped without an answer.
  - Steps and being hit do not end the drawing. The arrow is used up only when it flies.
  - Until then the character strikes nobody, and an item whose spell flies gets `REASON_NOT_POSSIBLE`.
- **Whoever shoots or casts stands still**: while the bow is drawn, for 6 ticks from `KIND_SHOOT` on, and for 12 from `KIND_CAST` on. So a step can lead somewhere
  again in the sixth tick after that of a shot, and in the twelfth after that of a spell. Wands and rods are shots. This holds for `Shoot`, `Cast` and an item whose spell flies, not for strikes.
  - The server uses steps meanwhile as if they were 0, 0. They count as used in `last_step`, and are neither refused nor kept. Those that had arrived when the standing began still count.
  - The later end counts if one act follows another. It ends at once if the drawing comes to nothing and no act before still holds, when the character dies, and with an `Arrived`. An exit within the plane does not end it.
  - The character turns to where something flies: at `KIND_DRAW` and again at `KIND_SHOOT`, or at `KIND_CAST`. A spell that helps turns nobody. Others are told in `Positions`, and for
    the player's own character the browser does it.
  - No message says so. The browser sends steps with 0, 0 by itself from the `Shoot`, the `Cast` or the use of such an item on until after it ends. Otherwise the player is corrected. If the answer is a
    `Refused`, the character can walk on at once, unless an act before still holds.
- An item, spell or thing that is not there gets `REASON_GONE`. A line without a target and without `at` gets `REASON_NO_TARGET`.
- **Quick slots** are kept with the character. The server remembers which kind of item is in one. If its stack gets another
  number or the character has none left, it sends the slot again: then with `name` and `image` instead of `item`, until there is one again.
  An item that is not identified is remembered only as this one stack, because a slot that finds another like it would show that they are the same.
  The browser keeps a number that it does not know yet, because the item can be in a later part of `Inventory`.

### What others look like in a fight

- `health_percent` of a creature or player is in steps of 5, rounded up. If only that changes, `Sight.health` says so in a few
  bytes. The browser ignores numbers there that it does not know.
- `danger` goes from `DANGER_GREEN` to `DANGER_PURPLE` by the levels of the creature and of this player. Unknown values count as 0.
- `can_be_attacked` tells enemies from townspeople, for example for a key that picks the next enemy.
- A dead creature is `gone`, and its corpse is a new thing.

### What happens

`Fight` is for showing only: strikes, arrows and numbers above heads. What counts is in `Own`, `Targeted` and `Sight`.

- **`hits`**: only what the player's character does or gets, with the amount. For a hit on it, `damage` names the main kind, such as `poison`;
  `by` is 0 if nobody did it, or nobody whom the player can see. A hit with amount 0 did no harm.
- **`acts`**: that somebody in sight, also the player, strikes, draws a bow, shoots or casts. It does not say at whom, nor whether it hit.
- **`KIND_DRAW`**: somebody begins to draw a bow. The arrow flies `ticks` later, which `KIND_SHOOT` tells, or it does not fly at all.
  It never flies later than that.
  - **Nothing says that a drawing comes to nothing.** From the arrival of `KIND_DRAW` the page counts `ticks` with its own clock, 20 a second. If no `KIND_SHOOT` has
    come then or shortly after, it lowers the bow. A `KIND_SHOOT` that comes later still shows as usual. The page lowers the bow earlier if it sees the reason: a strike
    or spell, somebody who sits down, no longer the same thing in `SLOT_RANGED`, or somebody who is gone. A new `KIND_DRAW` begins anew.
  - **`KIND_SHOOT` without `KIND_DRAW` before it** is usual. Whoever comes into sight in between was not told of the drawing, `acts` can be left out,
    and whatever is not a bow is not drawn. Which things are drawn is up to the server.
- **`shots`**: something flies in a straight line from one place to another and takes `ticks` for it. Where it ends is certain when it
  starts; the server says what it does there when it arrives. The page turns the picture along the way.
- **Order:** what the world does in a tick comes as `Fight`, `Died`, `Arrived` if there is one, `Sight`, `Inventory`, `Own`, `Targeted`, `Journal`, `Trade`. `TalkEnded`, `TradeEnded`, `Line` and a `Speech`
  that answers no request follow, in the order in which they happened. Where the other messages go is said with each of them. What a request changes comes with that request, before its answer, one request after the other. So whoever dies in it is still known in `Fight`, and an attacker is known before it becomes the target. Somebody
  who comes into sight only in this tick is not in it. The browser ignores numbers that it does not know.
- Unknown values of `result` and `kind` show nothing.
- If much waits to be sent to a player, the server may leave out `acts` and `shots`, but no `hits`.

### Death

`Died` says that the character has died, and by whom. The character wakes up at its safe place at once: in the same tick
come `Own` with full health and the effect `KIND_WEAKNESS`, `Targeted` with none, and `Arrived` or a `Sight` that moves `own_id`.
Its steps go on as after an exit. A waiting `Leave` goes on waiting. If it died while the player was not there, because the
connection was broken or the player at the list, `Died` comes after the first `Own` of the next time. If the character has left the world since,
it does not come.

### What a player may not know about others

- Of a creature: only `danger`, never its level, protections, what it carries, or whom it is after. An `Act` therefore names no target.
- Of a player: neither level nor `danger`, mana or spells. Of effects, only the [conditions](#conditions) are told, as of a creature. Both implementations refuse to write a
  `danger` for anybody but a creature, and health that is not in steps of 5.
- How much others hit for is never told, and hits between others not at all.
- A `Shot` starts and ends where the player can see. If a part of the way is out of sight, only the rest of it is told, or nothing.
- Shooting into the dark tells nothing: a hit on somebody out of sight is not in `hits`. `Refused` for a thing out of sight
  is `REASON_GONE`, as with items.
- `facts` and `vitals` may show what an unidentified item does once it is worn. That is trying it out.

## Resting

With `FEATURE_RESTING` the character can sit down. Once it is seated, its health and mana come back faster than while it stands.
It can do so at any time, also in a fight, but whoever is hit then loses more. How much faster and how much more is for the server
to decide. Without the feature `sitting` is empty, so somebody who sits seems to stand.

### Sitting down and standing up

`Sit` follows the rules of the [requests about items](#requests-about-items). `Done` comes at once and says that the server has understood, not that the
character sits already. That is only so when `sitting` says it, which can come after `Done`, or never if the player has walked on.

- **With `down`** the character sits down once its turn has come, as said next. The attack ends as soon as the request arrives: the target stays, and `Targeted` comes
  without `attacks`. A `Shoot` for which a bow is drawn gets `REASON_INTERRUPTED`.
- **Without `down`** it stands up at once, and a `Sit` that waits is dropped. `last_step` does not count then.

**The turn of a `Sit`.** Steps can arrive later than a request that was sent after them, or earlier than one that was sent before them. So `last_step` names the last step that the
browser made before the request, also one with 0, 0.

- The server waits until it has used or left out that step, but a second at most. Only the newest `Sit` waits.
- If the character sits at that moment, it does not begin anew. Only the newer `last_step` counts from then on.
- If the server has already used a later step that is not 0, 0, the player has walked on, and the character does not sit down.
- Once it sits, steps up to `last_step` that arrive after all do nothing, and the browser is corrected. They do not make it stand up.
- `last_step` counts only on its own connection. After coming back every step that is not 0, 0 makes the character stand up.

**What makes it stand up**, whether it is seated or still sitting down. All but the first also drop a `Sit` that waits.

- A step after `last_step` that is not 0, 0, also if something is in the way. One that is used as 0, 0 after a shot or spell does not count. A `Sit` that waits for a still later step goes on waiting.
- `Target` with `attack`, `Shoot` and `Cast`, unless they are refused when they arrive. Also using an item whose spell flies, because that is an action like a shot. Other items are not.
- An exit that takes the character along, death, and whatever else puts it elsewhere.
- A hit, as said [below](#a-hit-on-somebody-who-sits).

**What does not:** everything else, such as talking, trading, sorting and using items, opening a chest, picking a target without `attack`, and waiting to leave. If the connection breaks,
the character goes on sitting, and still sits when the player comes back into the world where it stayed. Only a `Sit` that waits is dropped. A character that was not in the world stands when it enters.

**Standing up takes no time.** The step that ends sitting already moves the character. So the browser foresees its steps as always and need not wait. Nobody who sits is
moved to make room for others.

### Who sits

`Thing.sitting` is there for everybody who sits or is sitting down, also for the own character. Whoever has none stands.

- **`from`** is the tick in which it began to sit down, and **`seated`** the one in which it is down. Only from then on do health and mana come back faster. Both are ticks as in `Sight.tick`.
- So the page needs no message at `seated`. From the newest tick that it knows it counts on with its own clock, 20 a second, and only for display. It shows the way down between the two, and after that somebody who sits. For somebody who comes into sight later, `seated` can be
  long past; then the page shows no way down.
- **`Sight.sitting`** says that only this changed, in the same tick. The browser ignores numbers there that it does not know. Without `sitting` in it somebody has stood up. The page may show the way up, but the character can already walk,
  strike and be hit like anybody who stands.
- A `Thing` that is sent again has it again, because it replaces all.

### A hit on somebody who sits

- A blow, shot, spell, trap or bad food that does harm makes the character stand up at once, whether it is already seated or still sitting down. `Fight.hits` with the larger amount, and
  `Sight` without its `sitting`, come in the same tick. Nothing sits the character of a player down again by itself.
- A blow that misses does not do this, and neither does poison, which does no more harm than usual.

### What a player may not know about resting

- That somebody sits says nothing about health or mana, and the server does not say why somebody stood up.
- `from` also tells somebody who comes later since when the other sits. That is meant to be so.

## Talking

With `FEATURE_TALKING` a player can talk to those in the world who have `can_talk`. The server works through what they say
and sends the finished text, with the answers that this player may give now.

- **`Talk`** begins with somebody who is at most 3 tiles away and in line of sight. Otherwise it is `REASON_OUT_OF_REACH`, or
  `REASON_GONE` for a thing out of sight, as with items. The server sends `Speech`, and then `Done`.
- **`Answer`** names the `Speech` that it answers, and one of its answers. What it causes is sent first, then the texts in
  `Line`, then **always** the next `Speech`, or `TalkEnded` if nothing follows, and then `Done`.
- **A second click does no harm.** An accepted answer uses up its `Speech`. An answer to any but the newest `Speech` gets `REASON_GONE`, and so
  does a number that is not in it, or any answer when no talk is open.
- **`typed`** says something in the player's own words. `asks_for_words` is set only if the world says that the character openly asks
  for it, never because there are words that it would understand. The page may offer it at any time. Words that lead nowhere get `REASON_NOT_UNDERSTOOD`, also if they would mean something at
  another time.
- **`REASON_NOT_POSSIBLE`**: the answer cannot be given now, for example because an item for it is gone. Nothing has changed, and
  the talk goes on with the same `Speech`. `Talk` with somebody who has nothing to say or without `can_talk` gets `REASON_NOTHING_TO_SAY`.
- **`EndTalk`** ends the talk. The answer is always `Done`. `TalkEnded` comes when the server ends it, for example because
  the player has walked away. `Arrived`, `Characters` and a new connection end it without a message.
- **If an answer moves the player**, its `Speech` comes after `Arrived` and `Sight`, so that it can be read at the new place. Its `thing` is then the player's own
  character, and walking away does not end this talk. Without a text it is `TalkEnded` as always. The browser ignores that if no talk is open.
- The server can also begin a talk by itself, for example when a guard stops the player. Then `Speech` answers no request.
- Only one talk is open. The first `Speech` of another one closes the one before; if `Talk` is refused, that one stays open. **What is
  open is only what the server's messages say, in their order**, as with [Opening](#opening).
- `Talk` can also get `Done` without a `Speech` before it: somebody only did something, or a trade window opened.

**A speech** consists of `parts`, in the order in which to show them: text, and items that are shown, received or handed
over. The last two say what has happened, never what an answer will do. The items have numbers of
their own, never that of a carried one, until the next `Speech` or the end of the talk. Nothing can be done with them; what was received is in `Inventory`. An unknown `kind` is shown as its text and item. If `shows_player` is set, the window shows the
picture of the player's character, and otherwise that of `thing`.

**Texts** can contain marks of the world, such as `[b]`. The page leaves out those that it does not know. It never treats a text as
HTML.

**`Line`** is a text outside of the window: for this player, said aloud for all who are near, or a hint on how to play. It can
come without a talk, and changes nothing. What is said aloud is sent only to those who see the speaker.

## The journal

`Journal` says which quests the character has begun. The first one comes after the first `Arrived` in the world, as `Inventory`
does, and starts with `is_start`. If it does not fit into one message, others follow. Later ones say only what is new, different or gone; what is
missing has not changed. A quest or part replaces all that was said about its number. The browser forgets the journal when it gets
`Characters` or connects anew.

- A quest comes before its parts, or in the same message, and a part before those that are `inside` it.
- They are shown in the order in which they were told first. The whole journal has them in the order of the quest.
- `need` says how many the part needs and how many the player has. An unknown `kind` is shown like an item.
  It is sent only while the part is running, because what was needed is taken at the end.
- `inside` is 0 as long as the part around it has not begun. If that begins later, the part is sent again.
- `quests_gone` names quests that can begin again. Then they have new numbers.
- An unknown `state` counts as running.

## Trade

With `FEATURE_TRADE` there is one window for goods, barter and services. The server opens it, as what follows from `Talk` or `Answer`.

- **`Trade`** with `is_start` opens the window and closes the one before. `has_more` works as in `Inventory`, and what ends an unfinished
  list is as with `Contents`. But the `Talk` or `Answer` that opened it gets `Done` even then, because it has happened. Later ones say only what is new, different or gone, for example when others buy.
- **`EndTrade`** closes it from the browser's side, and the answer is always `Done`. `TradeEnded` says that the server has closed it, and
  `Arrived`, `Characters` and a new connection close it without a message. The numbers of its offers end with it. Talk and trade end apart from each other, but walking away ends both.

**An offer** gives an item, a spell or a service, for money, items, or both.

- It always gives the same and costs the same items. If that changes, it is `gone` and another one comes. Its price and stock can change; then
  the offer is sent again with its number.
- `item.count` says how many one gets each time, and the `count` in `costs` how many are paid each time. These items have numbers like all others, and
  `Examine` works for them while the offer is there. The number of a spell is the one that it has in `Own` once the character knows it.
- An unknown service counts as 0. An offer with none of the three that the browser knows is a bad message, so new ones need a new feature.

**`prices`** say what the player's own items bring here, and with `offer`, what a service with `for_item` costs for them. What a message says about an item
replaces all prices that it had, so all prices of one item are in the same message. An item without a price for something is not taken for it. What is worn has prices only for
services. The server sends them for all that is carried, and again when `Inventory` has changed. When the number of an item ends, so do its prices.

**Money** is counted in thousandths of a copper coin, because one of many cheap things can be worth less than a coin. The sum is price times
count. What the player pays is rounded up to whole coins, and what the player gets is rounded down. Selling for less than one coin
is refused with `REASON_NOT_TAKEN`, so nothing is given away by accident. The page can tell this by itself. The server must not let a product wrap: a sum to pay, in money
or `costs`, that is more than it can count is more than the player has. If the money or items to receive are too many to count, it is `REASON_TOO_MANY_ITEMS`.

**`Accept`** takes an offer `count` times, and `Sell` sells `count` of an item. As with items, a `count` of 0 or too high in `Sell`
means all.

- **Both name the price for one that the page has shown.** If it is another by now, nothing happens: the server sends the new
  price if it has not done so, and then `REASON_PRICE_CHANGED`. So nobody pays more than they have seen.
- **Everything or nothing.** The whole count is bought, paid and received at once, or nothing is.
- `Accept` names an `item` only for a service with `for_item`. `count` is then how many of that stack.
- `REASON_GONE`: the offer or item is not there any more, not so many of the item, or another window or none is open.
- `REASON_TOO_LITTLE_MONEY`, `REASON_MISSING_ITEMS`, `REASON_SOLD_OUT` if there are not so many left, `REASON_NOT_TAKEN` for an item without a
  price or a sale below one coin, `REASON_ALREADY_KNOWN` for a spell. `REASON_TOO_HEAVY` and `REASON_TOO_MANY_ITEMS` are as with items.
- What is worn is neither sold nor taken as payment, and quest items never are. `Sell` gets `REASON_NOT_TAKEN` for them.
- **Items as payment** are those of the same kind as the one in `costs`, whatever their quality, condition or given name, the worst first.
  Items that are unidentified, magical, cursed or dyed are never taken, and nothing says whether one would have fit. The one in `costs` is always sent as
  identified, not magical and without dyes.

## What a player may not know from talk, journal and trade

- **Answers that this player may not give** are not sent, and nothing says that there are others or why. The numbers of the answers
  count only those sent, from 1.
- **`can_talk`** is set for everybody who ever talks, also if there is nothing to say to this player now. It says nothing about quests or trade.
- What an answer will do is not told before. `REASON_NOT_POSSIBLE` does not say why.
- **Quests and parts that have not begun** are not told, nor that there are more. Numbers are given out without gaps, in the order
  in which the server tells about them. The names that the world has for quests, parts and topics are never sent.
- `Need.have` goes by what the player can see of an item. So it does not say what an unidentified one is.
  The server decides by the same count whether the part has all it needs.
- `KIND_HANDED_OVER` tells nothing new: the player has just had the item.
- Offers that this player cannot have because of a condition are not sent.
- **An item that is not identified** has the prices of its plain kind, for selling and for every service. So prices show neither magic nor
  curse. That there is no price must not show it either: a service against curses has a price for each item that is not identified. The rules for [items](#what-a-player-may-not-know-about-items) are valid for those in talk and trade too.
- What others talk about, have in their journal or buy is not told. Only the `stock` shows that somebody has bought.

## Calendar and weather

With `FEATURE_WEATHER` the world has a time of day, seasons and weather. The design is
[Calendar, day and night, and weather](https://github.com/atrinik/server/blob/main/decisions/0010-weather.md) in `atrinik/server`.
Without the feature none of its messages is sent, and the browser shows noon and a clear sky as before. What the weather does still
holds: speed changes as always, whoever is hidden by fog is not told, and the reasons below can come, which such a browser treats as unknown.

All divisions in this part round **down, also below 0**: -7 / 2 is -4. Go and JavaScript cut towards 0 by themselves.
[Examples](#examples) say how to test an implementation of the rules.

### The calendar

The server sends `Calendar` after each `Arrived`, before the first `Weather`, if the world has a calendar. A world without one has no areas. The browser counts on from it with its
tick, as it does for `Sitting`, and needs no message when an hour, a day or a year begins. A new `Calendar` replaces the old one.

- `midnight` is the tick of a midnight that is not after now. Ticks begin with the server, so it can be negative.
- The hour at a tick is ((tick - `midnight`) mod `day_ticks`) × 24 / `day_ticks`, from 0 to 23. The sun rises at 6 and sets at 18. How a page draws that is its own matter.
- `day`, `month` and `year` count from 1. Each month has 28 days, and a year has as many months as `months`. The moon is new on day 1 and full on day 15.
- With `fixed_hour` or `fixed_month` it is always this hour, or the middle of this month, for light, sun, season and temperature. The date still goes on.

**The temperature** of the calendar at a tick, in whole degrees:

1. *d* is the day of the month, counted from 0, and *b* the `temperature` of the month. *a* is that of the month before and *c* that of the month after, where the last and the first month are
   next to each other.
2. Until day 13 it is (*a* × (14 - *d*) + *b* × (14 + *d*)) / 28, from day 14 on (*b* × (42 - *d*) + *c* × (*d* - 14)) / 28. With `fixed_month` it is *b* of that month.
3. The hour adds, from 0 to 23: -4, -4, -3, -3, -2, -1, 0, 1, 2, 3, 3, 4, 4, 4, 3, 3, 2, 1, 0, -1, -2, -3, -3, -4.

In an area it is `warmer` degrees more.

### Areas and their lines

An **area** is a part of the world with one weather. A zone in a piece names its area in the field `weather_area`. A zone without it has no weather.

- `Weather` tells of each area with `start` before anything else about it, and only of areas that are in the pieces listed for the browser. It comes after the `Pieces` that lists the first of them, soon.
- `start` begins an area anew. What the browser knew of it no longer counts. Without `start` the lines named in it go on. The browser ignores an area without `start` that it does not know.
- `areas_gone` names areas of which the server says no more. It comes after the `Pieces` that takes away the last of their pieces. If they come back, `start` is there again.
- After `Arrived` the browser knows no areas.

**A line** says how strong something is over time: rain, snow, fog or wind. An area has one of each kind. A kind that has not been named is 0. The browser ignores unknown kinds.

- Between two points the strength goes straight: *v* + (*w* - *v*) × (*n* - *t*) / (*u* - *t*) at tick *n* between *v* at tick *t* and *w* at tick *u*. Before the first point it is that of the first, and **after the
  last one it stays as it is**. The direction of the wind goes the same way, by the shorter way round. If both are the same, it grows. It is only for display.
- **New points only follow.** Without `start` the first new one is as strong as the last one before, with the same direction if that is not 0. The server sends it at least 600 ticks ahead, and otherwise the area with `start`. So nothing changes about ticks that have
  passed, and the browser never has to work out anything again. For a kind that has not been named, the last one before is 0. The browser leaves out a new point that is not after its last one.
- **Whatever cuts or bends a line already told sends the area with `start`**, such as calling the weather: with all lines, and with snow and water as they are now.
- With `start` all lines are there that are not 0 from now on or since the tick of `ground`. **They have the points that the server uses itself**, never one worked out in between, because rounding would give other strengths. A line begins with
  its last point that is not after the tick of `ground`, if there is one.
- A **storm** is rain or snow of at least 75. How a page draws it is its own matter.

### Snow and water on the ground

`Ground` says how deep the snow is and how wet the ground is, both from 0 to 100,000, after the step at `tick`. That is the last step not after now, so it is never older than 100 ticks when the server sends it. Then a **step** follows every 100 ticks. It takes the strength of rain *r* and of snow *s*, and the temperature *t* of the area,
at its own tick, and does this in order:

| | When | What |
| --- | --- | --- |
| 1 | always | snow + 4 × *s* |
| 2 | always | wet + 8 × *r*, and snow - 4 × *r*, but not below 0 |
| 3 | *r* and *s* are both 0, and *t* is at most 0 or no snow lies | wet - 250. If *t* is above 15 it is 500 instead, and at 0 or below 50 |
| 4 | *s* is 0 and *t* is above 0 | *m* = 40 × *t*, but at most all the snow. snow - *m*, and wet + *m* / 2 |
| 5 | snow is above 12,000 | snow - 1 - (snow - 12,000) / 1000 |
| 6 | always | both are at least 0 and at most 100,000 |

The server never sends snow and water again while an area stays known, unless something else than this rule has changed them. Then `start` comes.

**Which tiles have weather.** Only those whose zone has an area, and that are under the open sky: `sky_above` of the zone is `open` or `linked`, and there is neither an object with `is_roof` nor ground of a higher level
above the tile in the pieces that the browser knows. The server leaves out ground of a hidden room, for everybody. So a browser that has found the room may draw the tile below it dry, although its weather counts. With `is_inside_too` it is all tiles of the area. The ground's field `weather_ground` says what a tile does with it:

| `weather_ground` | Snow | Water |
| --- | --- | --- |
| `soil` | as deep as the area's | as wet as the area |
| `hard` | the same, but it slows like half as much | as wet as the area |
| `path` | none | as wet as the area |
| `snow` | at least 30,000 | none |
| `water`, `none`, or another value | none | none |

### What the weather does

- **`snow_slows`**: deep snow makes slower in this area, from a depth of 30,000, and more from 60,000 and 85,000. The page only shows why, because the speed comes in `SpeedChange`.
- **`limits_sight`**: in fog the server tells of people, creatures, things, doors and shots only up to a shorter distance. The browser lets the fog close there, so that nobody seems to appear out of nothing.
  With *f* the larger of the strength of fog and that of rain or snow less 20, the latter only in a storm, one sees 18 tiles up to *f* = 40, and above it 18 - (*f* - 40) × 3 / 20.
  It counts for whoever is on a tile that has weather. Between two the shorter distance counts.
- **`Own.cold`**, with `FEATURE_FIGHTING`: how cold the player's character is, and what that moves towards. The server sends it when the goal changes, and while it moves, once a second at most. A whole state has it unless both numbers are 0. Cold makes tired: from 50 health and mana do not come back outside,
  and from 80 the character also is slower. It never does harm.
- **`Lightning`** can be shown at `tick`, or at once if that has passed. The browser ignores it for an area that it does not know, and a `tile` with another `arrival`. `tile` is there only if the browser has been told of a piece with this tile. A page leaves flashes out for whoever does not want them.

### Calling the weather

Whoever uses an item that changes the weather gets `Done`, or `Refused`:

| Reason | When |
| --- | --- |
| `REASON_WEATHER_CALLED` | Somebody has done so in this area not long ago, or the player anywhere. `retry_seconds` says how long to wait. The item is still there |
| `REASON_NO_WEATHER_HERE` | In towns, under a roof and in some areas nobody can do so |

`WeatherCalled` tells everybody in the area who has called what. The lines change with it. A flame that does not burn in the rain is refused with `REASON_TOO_WET`.

### What a player may not know about the weather

- **What comes.** A server tells of a change only 2 minutes before it begins, and never how long rain or snow will last. The end is told once it is that near.
- **Places.** The server names no area, and no tile of a flash, that is not in pieces which the browser has been told of. An area that is only in a hidden room is told with that room.
- **People.** The server never says that fog hides somebody. A shot out of the fog comes as [always](#what-happens), with the part of its way that the player can see.
- How cold others are is never told.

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

[`fixtures/play-weather-v1.json`](../fixtures/play-weather-v1.json) has examples for the rules under
[Calendar and weather](#calendar-and-weather). `temperatures` has the temperature of a calendar at some ticks, `strengths` that of a line, and `grounds` the snow and the water after some steps. There `then` has messages about the area that come later, each at its tick `now`.
An implementation gets exactly these numbers.

The secrets in the messages are made up. `character_names` lists names that a character may have, and
others that it may not.

With `pad_to`, add field 1000 with zero bytes until the message has that many bytes.

`tools/try-play-messages.sh` lets Go write the examples and Node read them, and the
reverse.

**Damaged bytes.** Go and TypeScript read every well-formed message alike. If a known
field has the wrong wire type, or a field reaches past the end of the message around it,
the TypeScript library is more lenient than Go and may still read it. No correct sender
writes this, and the server reads with Go. The same is true of more than 100 unknown groups inside
each other, which only Go reads. An implementation must not rely on either
result.
