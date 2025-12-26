first i will learn about TCP connections 




final project detail -->
Simple Interaction Flow (Step-by-Step)

This is the entire system in words.

Step 1: Peer A starts

Opens a TCP listener on a known port

Waits

Step 2: Peer B starts

Connects to Peer A using IP + port

Sends a request: “I want file X”

Step 3: Peer A responds

Checks if file exists

Starts sending file data as a stream

Step 4: Peer B receives

Reads chunks

Writes chunks to disk

Stops when sender finishes

That’s the complete lifecycle.
Requester → Peer
  [4 bytes] filename length
  [N bytes] filename

Peer → Requester
  [8 bytes] file size
  [file bytes]
    