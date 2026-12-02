# Advanced Go From Scratch

This repository contains advanced Go examples that grow progressively more complex, featuring patterns commonly used in distributed systems and system architecture.

## Table of Contents

| Project | Description |
|-|-|
| [Rate Limiter](01-rate-limiter/bucket) | Implements token bucket, leaky bucket, fixed window, sliding window log, and sliding window counter algorithms. |
| [Consistent Hashing](02-consistent-hashing) | Distributes keys across servers on a hash ring with minimal reshuffling when nodes join or leave. |
| [Bloom Filter](03-bloom-filter) | Provides probabilistic membership checks for fast blacklist lookups with bounded false positives. |
| [Worker Pool](04-worker-pool) | Processes jobs concurrently with a bounded queue, graceful shutdown, and cancellation. |
| [TCP Chat Server](05-tcp-chat-server) | Serves multi-room chat over TCP with nicknames and slash commands. |
| [LRU Cache](06-lru-cache) | Implements a least-recently-used cache with constant-time get and put operations. |
| [BitTorrent Client](07-bittorrent-client) | Implements bencoding, tracker announces, peer handshakes, and piece downloads. |

## References

- Xu, Alex. *System Design Interview: An Insider's Guide*, Volume 1. ByteByteGo, 2020.
