# gopurs-node-net

Go adaptation of the `Node.Net` PureScript library (`purescript-node-net`).
The public API is in `src/Node/`; the sibling `.go` files supply the Go FFI
backed by Go's `net` and `net/netip` packages, and the `.js` files keep
JavaScript FFI parity.

## Local Go development

This checkout is part of the gopurs library family. Use the
[local Go development guide](../gopurs/README.md#develop-one-library-locally)
for toolchain setup, sibling dependencies, Spago configuration (`spago.yaml`),
and Go commands. Run the PureScript test suite (`Test.Main`) with:

```sh
./bin/test
./bin/test --dev
```

## Overview

Provides bindings for Node's [`net`](https://nodejs.org/api/net.html) API,
including TCP and IPC servers, sockets, socket addresses, and IP validation
helpers (`isIP`, `isIPv4`, `isIPv6`).

## Documentation

Module documentation is [published on Pursuit](https://pursuit.purescript.org/packages/purescript-node-net).
