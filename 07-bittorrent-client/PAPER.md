# Intro

BitTorrent is a file-sharing service that allows downloading a file from multiple **peers** across the internet. Pieces may be downloaded in parallel.

Related services built on the same principles:
Napster, LimeWire, Kazaa.

# Fundamental Concepts

**peer**: Any server that is a member of the network. Peers can be **seeders** or **leechers**.

**tracker**: Stores a list of online **peers** that have a file with a specific hash.

**seeder**: A computer sharing files. The BitTorrent algorithm tries to favor download speed from seeders.

**leechers**: Computers that are downloading but not contributing.

**bootstrappers**: Nodes that ship with torrent client installations and are used to discover other nodes.

**DHT**: Distributed Hash Table. It is a kind of knowledge-base network.

**PEX**: Peer exchange. An evolution of the tracker concept in which each person contributes to supplying network information.

**Merkle Trees**: Cryptographic binary trees that help verify partial hashes from torrents in logarithmic time, aiming to prove the inclusion of file pieces.

# Usage

There are two ways to download a torrent:

1. Through the .torrent file
2. Through a magnet link

When a BitTorrent client connects to a **bootstrapper** node, it joins the **DHT** network.

A magnet link contains a **btih** (BitTorrent info hash) part, which is the expected hash of the file being downloaded.

# Helpful Tools

## transmission-cli

### `transmission-show`: View a torrent's file content
```sh
# Identifies what we're downloading and from where we're going to get it.
transmission-show <fname>.torrent
```

```sh
# Generate a magnet link from a .torrent
transmission-show -m <fname>.torrent
```

# References

- Building a BitTorrent client from the ground up in Go
  https://blog.jse.li/posts/torrent/

- Practical Cryptography - Fábio Akita
  https://youtu.be/iAA8NrfQtHo?t=2777

- Debian torrent downloads
  https://cdimage.debian.org/debian-cd/current/amd64/bt-cd/#indexlist

- BitTorrent 2001
  https://www.bittorrent.org/beps/bep_0003.html

- BitTorrent extensions
  http://www.bittorrent.org/beps/bep_0010.html

- BitTorrent reference implementation
  https://github.com/veggiedefender/torrent-client/tree/2bde944888e1195e81cc5d5b686f6ec3a9f08c25

- Writing a BitTorrent client
  https://luminarys.com/posts/writing-a-bittorrent-client.html
