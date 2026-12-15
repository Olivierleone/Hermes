# Performance — baseline and regression policy

Observed development UGREEN NAS (Intel Pentium Gold 8505, six logical CPUs, ~31 GiB RAM, HDD media). Local Windows native curl HTTP measurements; not browser click-to-render. OS caches were not flushed. Results are baseline references, not universal guarantees. Reproduce equivalent environment, workload, sample counts and cache state before claiming improvement.

| Metric | v0.5.0 observed |
|---|---:|
| Backend startup RSS | 28.13 MiB, no swap |
| Small CBR (4.66 MiB) metadata + first page | 10.866 ms |
| Large CBR (3.09 GiB, 1071 pages) metadata + first page | 74.705 ms |
| Large CBZ (3.01 GiB) metadata + first page | 30.406 ms |
| Mean page HTTP small CBR / large CBR / large CBZ | 8.574 / 76.546 / 31.418 ms |
| Small CBR index creation / restoration (best mean across samples) | 0.720 / 0.679 ms |
| Large CBR index restoration | 10.867 ms |
| Sequential vs 3-reader mixed large CBR mean | 85.610 / 96.032 ms |
| Sequential vs 3-reader mixed small CBR mean | 7.897 / 13.741 ms |
| Sequential vs 3-reader mixed large CBZ mean | 36.185 / 40.780 ms |

Final checks: 153/153 frontend tests, full backend and decoder tests/vet, 102/102 sampled page hashes, 39/39 final HTTP and 180/180 mixed-reader HTTP, 11/11 DB integrity checks, npm audit and govulncheck no reported vulnerabilities. Race detector not established in prior Windows environment. Browser smoke test owner-confirmed, not automated. 1091/1119 CBR-named archives indexed (97.50%, ~53 MiB disk), 2333 cached scheduled covers. 2334 database book records vs 2333 discovered archives; do not conflate. Historical 5.67s first-page stall compared with optimized 74.705ms combined request had different filesystem cache conditions. One mislabeled ZIP and unsupported solid/multivolume archives retain fallback; one source/decoder checksum issue was reproduced independently of indexing, not proven source corruption.

## Regression method
- Use synthetic fixtures or owner-approved representative read-only archives; no source modifications. Report format, size, solid flag, page sizes, samples and cache state. Separate cold in-memory archive cache, warm OS cache, controlled cold disk and browser rendering.
- Record mean, median, p95, max, TTFB, transfer bytes, throughput, failures, CPU/RSS and background activity. Use comparable runs and multiple repetitions; investigate repeatable regression rather than chase noise.
- Treat >10% reproducible slowdown as a review trigger, not an automatic failure on tiny/noisy timings; no significant unapproved regression. Verify original page hashes and database progress.
- No broad benchmarks for trivial cosmetic changes. Run focused tests first, full regression at feature boundaries. Avoid huge logs; summarize failures.
- Future hardware simulation must be isolated, resource-capped and labeled synthetic. Validate real older hardware separately. No global cache flushing or throttling the owner's running NAS.

## v0.6.0 local authentication measurements

Synthetic Windows fixture measurements on Intel Core Ultra 7 265KF, warm SQLite/OS
caches, three repetitions with 500 ms benchmark windows. These are not NAS or
browser measurements and do not replace the v0.5.0 reader baseline above.

- Session lookup: 10.5–10.8 microseconds/op, 1056 bytes and 32 allocations/op.
- Equivalent 500-book/48-result reading-status listing: original legacy query
  1.16–1.18 ms/op; final account-scoped joined query 0.97–1.03 ms/op. The equivalent
  optimized legacy query measured 0.90–0.91 ms/op. Account scoping still has overhead
  relative to that optimized query. No full-reader speed improvement is claimed.
- Reproduce with `go test ./internal/auth ./internal/database -run '^$' -bench
  'BenchmarkSessionLookup|BenchmarkAccountProgressListing' -benchtime=500ms -count=3`.
- The authenticated synthetic PNG test verifies unchanged page bytes. Mixed-reader
  latency, actual NAS CPU/RSS, browser animation cost and low-end devices remain
  unmeasured for this version.
