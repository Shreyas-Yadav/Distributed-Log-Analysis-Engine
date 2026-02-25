# Distributed Log Analysis (Lab 4)

See instructions [here](https://www.cs.usfca.edu/~mmalensek/cs677/assignments/log-analyzer.html)

## Architecture

The distributed log analyzer consists of two components:

- **Client (`laclient`)**: Partitions the log file into equal-sized chunks (adjusted to newline boundaries), connects to multiple server nodes concurrently, sends each chunk for processing, and aggregates the results.
- **Server (`laserver`)**: Receives a chunk of log data over TCP, parses each line extracting URLs, domains, and crawler identifiers, and returns per-chunk count maps back to the client.

Communication uses Protocol Buffers (protobuf) over TCP with a custom `MessageHandler` that length-prefixes each message.

## Results

All benchmarks were run on the orion cluster using `large-log.txt` (~1.1 GB).
Results were consistent across runs: **10,852,435 unique URLs** and **215,994 unique domains**.

| Servers | Time (seconds)              |
|---------|-----------------------------|
| 1 (Lab 1 sequential, orion01) | ~65-70        |
| 2       | ~80                         |
| 3       | ~64                         |
| 4       | ~55                         |
| 5       | ~46                         |
| 6       | ~43                         |
| 7       | ~40                         |
| 8       | ~37                         |
| 9       | ~37                         |
| 10      | ~36                         |

> Note: The 2-server run was slower than Lab 1's sequential run, likely due to network overhead and protobuf serialization cost exceeding the gain from parallelism at low server counts.

## Scalability Analysis

The results show clear speedup as more servers are added, but with diminishing returns:

- **2 → 5 servers**: Significant improvement — time drops from ~80s to ~46s (~42% faster).
- **5 → 8 servers**: Moderate improvement — ~46s to ~37s (~20% faster).
- **8 → 10 servers**: Plateau — results stabilize around 36-37s with no meaningful improvement.

The system hits a bottleneck around **8-9 servers** where adding more nodes no longer reduces processing time. This aligns with [Amdahl's Law](https://en.wikipedia.org/wiki/Amdahl%27s_law): the sequential portion of the workload (client-side I/O, chunk partitioning, result aggregation, and network overhead) becomes the limiting factor.

## Proposed Improvements

1. **Overlap I/O and network sends**: Currently the client reads each chunk into memory before sending. Using `io.Reader` streaming could reduce memory pressure and start sending earlier.

2. **Result streaming**: Instead of waiting for all servers to finish before printing results, the client could process and print partial results as they arrive.

3. **Fault tolerance**: If a server fails mid-task, the client currently hangs. Adding timeouts and retry logic (reassigning the chunk to another server) would improve reliability.

4. **Dynamic load balancing**: Rather than statically partitioning the file upfront, the client could use a work-queue model — servers pull chunks on demand — so faster nodes process more data and slower nodes don't become bottlenecks.

5. **Compression**: Compressing chunk data before sending over TCP could reduce network transfer time, especially on slower cluster links.