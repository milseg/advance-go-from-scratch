TCP calls must be made after establishing a standard TCP connection with a node.

# Routes

## Get Trackers and Announce Presence

*HTTP* GET `<announce_url>?info_hash=<info_hash>&peer_id=<peer_id>&[other params]`

**Response:**
```
d
  8:interval
    i900e
  5:peers
    252:(another long binary blob)
e
```

`<announce_url>` = URL supplied in the `.torrent` file

`<info_hash>` = identifies the file we are trying to download, calculated from the bencoded info dictionary

`<peer_id>` = a 20-byte name used to identify ourselves to trackers and peers. Note: the real-world convention is something like `-TR2940-k8hj0wgej6ch`, where `TR2940` stands for Transmission client 2.94.

*interval:* How often we should connect to the tracker again to refresh our list of peers, e.g. `i900e`: every 15 minutes (900 seconds).

*peers:* A long binary blob containing the IP addresses of each peer. It is made up of groups of six bytes. The first four bytes in each group represent the peer's IP address, where each byte represents one number in the IP. The last two bytes represent the port as a big-endian uint16, meaning that we can interpret the two bytes from left to right as one number. For example, the bytes 0x1A and 0xE1 make 0x1AE1, or 6881 in decimal.

## Peer Handshake

A BitTorrent _handshake_ is made up of five parts:

1. The **length of the protocol identifier**, which is always 19 (0x13 in hex)
2. The protocol identifier, called the **pstr**, which is always `BitTorrent protocol`
3. Eight **reserved bytes** specifying extension support. We keep them as 0 (no extension support).
4. The **infohash** that we calculated earlier to identify which file we want
5. The **Peer ID** that we made up to identify ourselves

After we send a _handshake_ to our peer, we should receive a _handshake_ back in the same format. The **infohash** we get back should match the one we sent. If it does not match, we may terminate the communication due to the unexpected behavior.

Once we have completed the initial _handshake_, we are considered *choked* by the other peer. They will send us an _unchoke_ message to let us know that we can begin asking them for data.

Once we have been *unchoked*, we can begin _sending requests for pieces_, and they can send us messages back containing pieces.

## Receive Messages

A message has a `<length>`, `<ID>`, and `<payload>`.

`<length>` | `<ID>` | `<payload>`

`<length>` = 32-bit integer

`<ID>` = 1 byte: `0` - Choke, `1` - Unchoke, `2` - Interested, `5` - Bitfield, etc.

`<payload>` = remaining bytes

A **bitfield** message carries a payload with a bitmap indicating which pieces the peer has.

## Downloading Pieces

When we make requests for data from peers, we are actually requesting **blocks**. A **block** is a part of a piece.

We can fully define a **block** by the **index of the piece** it is part of, its **byte offset** within the piece, and its **length**.

A peer is supposed to halt the connection if it receives a request for a block larger than 16 KB, according to the spec. Nevertheless, in practice it is common to find peers serving up to 128 KB without any further hassle.

### Peer rotation algorithm

Try to assign a piece to a peer. If the peer does not have the piece, the hash of the piece does not match, or the network fails, put the work back on the queue. In the latter case, also kill the thread.

See [here](peer-rotation-algo.png) and [p2p.go](../p2p/p2p.go), `startDownloadWorker` function.

# Proof-of-Concept Torrent File

https://cdimage.debian.org/debian-cd/current/amd64/bt-cd/debian-13.7.0-amd64-netinst.iso.torrent
