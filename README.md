```
minimal implementation of a streaming and fast html parsing library in golang

objectives:

- handle 1B+ pages/day 
- <10MB doc; sub 1% GC overhead
- 2-3x faster queries than goquery


links:

https://andrewkchan.dev/posts/crawler.html
https://skoredin.pro/blog/golang/cpu-cache-friendly-go
https://cs.opensource.google/go/go/+/master:src/net/http/


notes:

- build a selective extractor
- performance metrics (measure allocs, ns/op, GB/s throughput, garbage collector)
- 

```
