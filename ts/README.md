# @atrinik/play-protocol

The messages between a browser and the Atrinik server, in TypeScript.

```ts
import { decodeServer, encodeClient } from '@atrinik/play-protocol';

socket.send(encodeClient({ message: { case: 'hello', value: { features: [] } } }));

const { message } = decodeServer(new Uint8Array(event.data));
if (message.case === 'aliveCheck') {
  socket.send(encodeClient({ message: { case: 'alive', value: { number: message.value.number } } }));
}
```

A message whose `case` is `undefined` is of a kind this version does not know. Ignore it.

[The specification](https://github.com/atrinik/protocol/blob/main/spec/play.md) says what
the messages mean. The package is attached to each
[release](https://github.com/atrinik/protocol/releases); it is not in the npm registry.
`v1alpha1` may change in any release, so install an exact one.
