# ⏱️ GOKe Benchmarks

[← Back to README](./README.md)

> Detailed performance analysis and hardware specifications for the GOKe ECS engine.

## Environment

Earlier published results were captured on an Apple M1 Max. Benchmarks are now run on a
different, weaker machine — all numbers below reflect that:
- **CPU:** Intel(R) Core(TM) i5-8265U CPU @ 1.60GHz
- **Go Version:** 1.27.0
- **OS:** Linux

## Scalability Validation

The structural operations (`Editor`, `ValueEditor`, `Remover`, `Remove`) were measured for 3.8.0,
medians of 3 runs at `-benchtime=2000x -cpu=1`; the other tables are from the versions they name or
earlier.

All operations below are benchmarked at a population of **1,024** entities, except `Remove`
(100,000) and `Factory.Create` (accumulates to 1,024 across the run). A wider-population (2²⁰)
sweep isn't currently run on this machine.

## Performance Metrics

### Structural Operations — Editor

`Editor.Update` migrates an entity to a new archetype in one move. Its cost is driven by the **width of the source and destination archetypes**, not by how many components the edit itself changes (see [`internal/ent/editor.go`](internal/ent/editor.go) for the full explanation) — that's why `Add` (starting from a 1-component anchor) stays cheap longer than `Del` (starting from a 10-component archetype), even though both add/remove the same number of components.

`subset=512 sorted`/`subset=512 random` migrate half the population, in creation order or randomly sampled (cache-unfriendly, jumps between memory locations); `subset=1,024` migrates the whole population in one pass. All entries are 0 allocs/op unless noted.

#### Add (`comp=1`, growing toward `comp=1+N`)
| N added | subset=512 sorted ns/ent | subset=512 random ns/ent | subset=1,024 ns/ent |
| :--- | ---: | ---: | ---: |
| 1 | 13.0 | 33.7 | 5.41 |
| 2 | 12.1 | 34.8 | 5.27 |
| 3 | 12.6 | 36.7 | 5.67 |
| 4 | 12.6 | 36.1 | 5.51 |
| 5 | 12.7 | 38.4 | 5.47 |
| 6 | 12.7 | 38.8 | 5.65 |
| 7 | 12.7 | 39.3 | 5.56 |
| 8 | 12.5 | 39.1 | 26.9 † |
| 9 | 12.8 | 40.8 | 27.5 † |
| 10 | 12.5 | 41.4 | 27.9 † |

† `subset=1,024` at N=8–10 allocates (65,541 B/op, 1 alloc/op) — the archetype's chunk pool has to grow past its pre-warmed size at that width; every other cell above is 0 allocs/op.

#### Add Tags (`comp=1`, growing toward `comp=1+N` zero-size tags)
| N tags | subset=512 sorted ns/ent | subset=512 random ns/ent | subset=1,024 ns/ent |
| :--- | ---: | ---: | ---: |
| 1 | 12.5 | 32.6 | 5.29 |
| 2 | 12.5 | 32.9 | 5.42 |
| 3 | 12.6 | 32.4 | 5.25 |
| 4 | 13.2 | 34.2 | 5.27 |
| 5 | 12.4 | 33.1 | 5.38 |
| 6 | 12.7 | 32.1 | 5.48 |
| 7 | 12.7 | 33.1 | 5.36 |
| 8 | 12.7 | 33.2 | 5.48 |
| 9 | 12.7 | 32.7 | 5.35 |
| 10 | 12.5 | 33.0 | 5.31 |

All cells above are 0 allocs/op — tags are zero-size, so a migration touching only tag bits never has to grow a chunk's byte columns.

#### Del (`comp=10`, shrinking by N)
| N removed | subset=512 sorted ns/ent | subset=512 random ns/ent | subset=1,024 ns/ent |
| :--- | ---: | ---: | ---: |
| 1 | 24.9 | 101.9 | 30.1 † |
| 2 | 24.0 | 95.7 | 23.2 |
| 3 | 24.0 | 93.9 | 22.7 |
| 4 | 24.0 | 90.9 | 22.7 |
| 5 | 24.5 | 85.0 | 22.8 |
| 6 | 23.0 | 83.5 | 21.1 |
| 7 | 23.2 | 80.7 | 25.6 |
| 8 | 23.8 | 78.7 | 26.1 |
| 9 | 22.9 | 70.9 | 25.2 |
| 10 | 23.2 | 70.4 | 24.3 |

† `subset=1,024` at N=1 allocates (32,775 B/op, 1 alloc/op) — the shrunk-to archetype's chunk pool grows past its pre-warmed size; every other cell above is 0 allocs/op.

#### Mix (combined add+remove in one migration, `comp=N+1 → comp=N+1`, swapping N components)
| N swapped | comp (src=dst) | subset=512 sorted ns/ent | subset=512 random ns/ent | subset=1,024 ns/ent |
| :--- | :--- | ---: | ---: | ---: |
| 1 | 2 | 12.7 | 35.7 | 5.45 |
| 2 | 3 | 13.4 | 41.3 | 6.10 |
| 3 | 4 | 17.2 | 49.1 | 9.11 |
| 4 | 5 | 17.3 | 55.1 | 8.95 |
| 5 | 6 | 18.1 | 62.1 | 9.03 |
| 6 | 7 | 18.7 | 64.3 | 9.03 |
| 7 | 8 | 18.8 | 67.1 | 9.50 |
| 8 | 9 | 22.0 | 71.0 | 21.5 |
| 9 | 10 | 23.0 | 82.3 | 22.7 |
| 10 | 11 | 23.1 | 79.1 | 20.3 |

All cells above are 0 allocs/op.

### ValueEditor.Add (add one component, writing a per-entity value)

`ValueEditor` is `Editor`'s value-carrying counterpart: unlike `Editor`, which migrates entities to an archetype and leaves the new component at its zero value, `ValueEditor` writes a caller-supplied value per entity through `CmdBuf.AddCompValue` during the same pass. Because it exists specifically to add one component with a value, there is no `comps=N` sweep to run — this is the value-carrying equivalent of `Editor.Add`'s `N=1` row, isolating the payload mechanism's overhead (arena reservation, per-run copy, slow-path compaction) from everything else.

| subset=512 sorted ns/ent | subset=512 random ns/ent | subset=1,024 ns/ent |
| ---: | ---: | ---: |
| 11.9 | 37.5 | 5.30 |

0 allocs/op across all three.

### Batch Entity Creation (`Factory.Create`)

| Components | ns/ent | B/op | Allocs |
| :--- | ---: | ---: | ---: |
| 1 | 12.71 † | 16,497 | 0 |
| 2 | 7.969 | 24,717 | 0 |
| 3 | 9.063 | 33,142 | 1 |
| 4 | 9.599 | 37,054 | 1 |
| 5 | 11.90 | 41,310 | 1 |
| 6 | 15.55 | 45,340 | 1 |
| 7 | 16.01 | 53,573 | 1 |
| 8 | 17.05 | 61,862 | 1 |
| 9 | 17.83 | 70,165 | 1 |
| 10 | 18.82 | 78,377 | 1 |

† `Factory.Create` never frees what it allocates (entities accumulate for the whole run — there's nothing to reuse), so its very first batch pays a one-time "cold start" cost later batches don't. A single-repetition measurement of `comp=1` carries that cost fully (previously measured at 59.41 ns/ent, 108,212 B/op — nearly 7× the steady-state byte cost below). Measured correctly with `-benchtime=50000x -count=10` (see [How to benchmark](#how-to-benchmark)): 1 of 10 runs was the cold-start outlier (84.05 ns/ent, 89,897 B/op), discarded; the other 9 were tight and consistent on B/op (16,497 B/op every time) with normal OS-jitter spread on ns/ent (10.18–15.67) — mean 12.71 ns/ent, median 13.11 ns/ent. The value above is that mean.

### Query.All (full archetype scan, SoA chunks)

The four query tables below are 3.6.0's, medians of 5 runs at `-benchtime=10000x` interleaved
with 3.5.0 on the same machine: against it `All` within the noise, `Pick` −6%, `Seek` −6%,
`SeekH` −9% (medians over the component counts), as a query's walk now lives in the Query and
`Seek` reads tables baked as archetypes come.

`Seek` and `SeekH` are measured again for 3.10.0, the same way against 3.9.1: `Seek` −4%; `SeekH`,
which now checks that the entity is alive, 0.3–0.7 ns dearer up to 2 components and up to 12% cheaper
from 3 on. `Pick` is −1%.

| Components | ns/ent |
| :--- | ---: |
| 0 (entity only) | 0.3850 |
| 1 | 0.7155 |
| 2 | 0.9270 |
| 3 | 1.155 |
| 4 | 1.226 |
| 5 | 1.859 |
| 6 | 2.316 |
| 7 | 2.747 |
| 8 | 3.328 |
| 9 | 3.709 |
| 10 | 4.123 |

Branch-free, zero-allocation, linear in component count — 0 B/op and 0 allocs/op across the board.

### Query.Pick (per-entity subset iteration, 100 of 1,024 entities)

`sorted` = first 100 entities in creation order. `random` = 100 entities randomly sampled from the full population, in random order (cache-unfriendly, jumps between memory locations).

| Components | sorted ns/ent | random ns/ent |
| :--- | ---: | ---: |
| 0 | 5.349 | 5.343 |
| 1 | 7.069 | 7.592 |
| 2 | 7.904 | 7.786 |
| 3 | 9.438 | 9.920 |
| 4 | 9.499 | 10.69 |
| 5 | 10.45 | 11.68 |
| 6 | 12.00 | 12.92 |
| 7 | 13.76 | 14.96 |
| 8 | 13.67 | 15.71 |
| 9 | 14.50 | 16.71 |
| 10 | 15.45 | 17.08 |

### Query.Seek (single-entity access, 512 of 1,024 entities)

`Seek` resolves an entity's address directly through the index (no mask filtering), independent of `Query`'s include/exclude mask. `sorted` = entities in creation order. `random` = randomly sampled, same technique as `Pick`'s random column.

| Components | sorted ns/ent | random ns/ent |
| :--- | ---: | ---: |
| 0 | 3.827 | 4.019 |
| 1 | 5.802 | 6.018 |
| 2 | 6.503 | 6.938 |
| 3 | 8.794 | 9.473 |
| 4 | 8.614 | 9.445 |
| 5 | 10.16 | 11.69 |
| 6 | 10.90 | 12.27 |
| 7 | 12.63 | 14.18 |
| 8 | 12.89 | 14.93 |
| 9 | 15.38 | 17.74 |
| 10 | 14.85 | 16.92 |

### Query.SeekH (homogeneous seek fast path, 512 of 1,024 entities)

`SeekH` finds an entity of the archetype cached by a prior `Seek` call, and no other — the pattern for a batch of entities already known to belong to one archetype. It checks that the entity is alive, as `Seek` does, and inlines into the caller, where `Seek` is a call. Each iteration below seeds the cache with one `Seek`, then runs `SeekH` for the rest of the subset.

| Components | sorted ns/ent | random ns/ent |
| :--- | ---: | ---: |
| 0 | 2.477 | 2.493 |
| 1 | 4.116 | 4.153 |
| 2 | 4.498 | 4.836 |
| 3 | 6.199 | 7.167 |
| 4 | 6.365 | 7.418 |
| 5 | 7.820 | 8.964 |
| 6 | 7.948 | 9.293 |
| 7 | 9.701 | 11.41 |
| 8 | 10.10 | 11.99 |
| 9 | 12.14 | 14.03 |
| 10 | 12.10 | 14.55 |

### Query.Optional vs. two Include/Exclude queries

`Optional[T]()` lets one query read a component that only some matched entities carry, without excluding the rest. The alternative — before `Optional` existed — is two disjoint queries (`Exclude[T]()` for the entities without it, `Include[T]()`/`Track` for the ones with it), each doing a full pass. This compares the two approaches over the same 1,024-entity population, split 50/50 between a component-only archetype and a component+extra-tag archetype (`bench/optional_test.go`, `-benchtime=1000x -count=10`).

| Approach | ns/op | ns/ent |
| :--- | ---: | ---: |
| Two queries (Exclude + Include) | 944.7 ± 4% | 0.9225 |
| One query with Optional | 809.7 ± 4% | 0.7907 |

The single `Optional` query is **~14% faster** — same total entities visited, but one iteration setup/teardown instead of two. 0 B/op and 0 allocs/op on both sides.

### Query.All with read-only columns (`CompRO` vs `Comp`)

One query writing `Pos` and reading `Vel` and `Acc`, the two read columns tracked through `Comp`
(`rw`: `velSlice[i].X`) or through `CompRO` (`read`: `velSlice.At(i)`), the loop otherwise the same
(`bench/matcher_all_read_test.go`, `-benchtime=10000x -count=5`, two rounds interleaved, medians
of the 10 runs).

| Columns read through | ns/ent |
| :--- | ---: |
| `Comp` | 1.480 |
| `CompRO` | 1.586 |

`CompRO` is **~7% slower** here: `At(i)` hands out a copy, so the loop loads both values before it
writes `Pos`; neither loop has a bounds check left. 0 B/op and 0 allocs/op on both sides.

### Many queries (`bench/many_queries_test.go`, `internal/query/catalog_bench_test.go`)

A world's queries each keep a matcher in the catalog; past 64 the catalog adds a block of
matchers instead of refusing. Iterating one query of two components over 1,024 entities does not
depend on how many others are registered; announcing a new archetype walks every matcher, once per
archetype ever created — each test is one mask comparison of eight words. Measured on an Apple M1
Max (Go 1.27.1, `-cpu=1 -benchtime=1000x`, mean of two runs).

| Queries registered | Query.All ns/op | OnArchetypeCreated ns/op (mask of 8 words) | (mask of 2 words, 3.2.x) |
| ---: | ---: | ---: | ---: |
| 8 | 616.5 | 80.56 | 20.77 |
| 56 | 620.8 | 604.3 | 144.8 |
| 256 | 625.1 | 2,820 | 646.9 |
| 1,024 | 618.5 | 13,144 | 3,253 |

The mask of 8 words (512 component types) makes announcing an archetype about four times as
dear as the 2 words of 3.2.x (128 types); iteration, Seek, Pick, migrations and factories measure
alike with either (interleaved runs, every difference within noise).

Since 3.6.0 the catalog keeps each matcher's rule (its masks and tracked columns) beside the
matcher blocks, and a new archetype is tried against the rules alone. On the i5-8265U, medians
of 10 runs at `-benchtime=1000x`, interleaved:

| Queries registered | Query.All ns/op | OnArchetypeCreated ns/op, 3.5.0 | 3.6.0 |
| ---: | ---: | ---: | ---: |
| 8 | 1,471 | 78.2 | 53.7 |
| 56 | 1,489 | 576.5 | 412.9 |
| 256 | 1,452 | 2,916 | 1,902 |
| 1,024 | 1,455 | 12,970 | 8,056 |

All 0 B/op and 0 allocs/op. A matcher is 80 bytes (504 in 3.5.0, its walk then still inside
it); up to 3.2.4 it was 320 KB — its Seek cache an array over every possible archetype — which
put about 21 MB on the heap of every world.
Benchmarks that allocate (Editor, Factory) read faster with that ballast under the default GC,
which then collects less often; with `GOGC=off` 3.3.0 and 3.2.4 measure alike.

### Entity Lifecycle

| Operation | ns/op | B/op | Technical Mechanism |
| :--- | ---: | ---: | :--- |
| **Remove** (population 100,000) | 99.8 | 0 | Swap-and-pop + index recycling |
| **Stability (interleaved create/destroy under growth)** | 167.3 | 46 | Generation-based ID recycling under churn |

### Bulk Removal (`Remover.Remove`)

The `Remove` row above times `cb.RemoveOne`'s single-entity swap-and-pop at a fixed 100,000-entity population. `Remover.Remove` is the bulk counterpart: entities are removed through the production `CmdBuf` path — a system queues one `cb.Remove` per chunk, and only the `Sync` that executes the shared `Remover`'s migration is timed. `subset=1,024` removes the whole population in one pass; `subset=512` additionally exercises source-chunk compaction.

| subset=512 sorted ns/ent | subset=512 random ns/ent | subset=1,024 ns/ent |
| ---: | ---: | ---: |
| 30.4 | 70.0 | 20.1 |

### Wide entities, and the SIMD build

Entities of eight equal components, half of 1,024 removed or migrated (`bench/wide_test.go`);
ns/ent, medians of 5 runs at `-benchtime=2000x -cpu=1`, the three builds interleaved on the
i5-8265U. `sorted` leaves adjoining holes, filled a block per column since 3.8.0; `random` leaves
scattered ones, filled an entity at a time, which is the copy `GOEXPERIMENT=simd` widens.

| Operation | Entity | Holes | 3.7.0 | 3.8.0 | 3.8.0, `GOEXPERIMENT=simd` |
| :--- | ---: | :--- | ---: | ---: | ---: |
| `Remover` | 256 B | sorted | 113.5 | 65.3 | 65.1 |
| `Remover` | 256 B | random | 111.1 | 97.3 | 88.3 |
| `Remover` | 512 B | sorted | 134.4 | 91.6 | 93.0 |
| `Remover` | 512 B | random | 132.5 | 120.1 | 111.3 |
| `Remover` | 1024 B | sorted | 181.2 | 146.5 | 147.7 |
| `Remover` | 1024 B | random | 174.3 | 166.8 | 157.5 |
| `Remover` | 2048 B | sorted | 387.2 | 362.4 | 361.2 |
| `Remover` | 2048 B | random | 282.7 | 271.2 | 251.9 |
| `Editor`, one of 8 removed | 256 B | sorted | 145.2 | 90.9 | 92.1 |
| `Editor`, one of 8 removed | 256 B | random | 173.3 | 157.2 | 147.9 |
| `Editor`, one of 8 removed | 512 B | sorted | 212.3 | 159.7 | 158.1 |
| `Editor`, one of 8 removed | 512 B | random | 251.7 | 229.8 | 223.0 |
| `Editor`, one of 8 removed | 1024 B | sorted | 323.5 | 277.3 | 278.7 |
| `Editor`, one of 8 removed | 1024 B | random | 367.5 | 352.9 | 345.6 |
| `Editor`, one of 8 removed | 2048 B | sorted | 688.0 | 636.7 | 641.5 |
| `Editor`, one of 8 removed | 2048 B | random | 648.0 | 631.6 | 606.5 |

Copies in blocks gain nothing from the flag: the runtime's `memmove` is vectorized already. Nor do
components under 32 bytes, which the kernel leaves alone.

### Components holding strings

The same with eight `string` components. Since 3.8.0 they are copied and cleared through the GC's
write barriers, without which the GC could free a value while its entity moved; components without
pointers do not pay for it.

| Operation | Holes | 3.7.0 (unsafe) | 3.8.0 |
| :--- | :--- | ---: | ---: |
| `Remover` | sorted | 106.0 | 114.1 |
| `Remover` | random | 102.0 | 148.9 |
| `Editor`, one of 8 removed | sorted | 108.3 | 136.3 |
| `Editor`, one of 8 removed | random | 132.4 | 213.9 |

### Key Technical Takeaways
* **Migration cost scales with archetype width, not edit size.** `Del` (from a 10-component archetype) is consistently more expensive than `Add` (from a 1-component anchor) for a comparable number of changed components — vacating the source row touches every column the source tracks, regardless of how many are being changed. See [`internal/ent/editor.go`](internal/ent/editor.go).
* **Migrating the whole population (`subset=1,024`) is cheaper per entity than migrating half (`subset=512`).** A full-population pass never has to skip over surviving entities during compaction; a partial subset does. Where the holes adjoin (`sorted`) the tail's entities fill them a block per column; scattered holes (`random`) are filled an entity at a time.
* **Sorted vs random access:** `Pick`/`Seek`/`SeekH` show modest, consistent overhead for randomly-sampled entity order versus sequential — real, but the hot path stays dominated by direct record lookup and pointer arithmetic rather than access locality.
* **Zero allocations on every query path.** `Query.All`/`Pick`/`Seek`/`SeekH` report 0 B/op and 0 allocs/op across every component count — including with `Optional[T]()` columns tracked, whether or not the matched archetype actually carries them.
* **Read-only columns cost a few percent.** Reading through `CompRO` instead of `Comp` is ~7% slower in a tight All loop — the price of `RunParallel` knowing the column is only read.

## Benchmark Comparison with Other ECS Libraries

Cross-framework benchmarks are maintained in a dedicated projects:

- **[go-ecs-benchmarks](https://github.com/mlange-42/go-ecs-benchmarks)** by [@mlange-42](https://github.com/mlange-42).
- **[kjkrol/go-ecs-benchmarks](https://github.com/kjkrol/go-ecs-benchmarks)** by [@kjkrol](https://github.com/kjkrol) (should contains latest GOKe results)

These projects compares GOKe against other Go ECS implementations (Arche, Donburi, Ento, etc.) on a unified workload, eliminating bias from differently-shaped local benchmarks.

> ⚠️ **Check the compared versions.** The results published in go-ecs-benchmarks may lag behind GOKe's main branch. Before drawing conclusions, verify which GOKe version (tag) is used in the comparison and re-run the suite against the version you care about.

## How to benchmark
```bash
go test -bench=. ./... -benchmem
make bench-simd   # the suite built with GOEXPERIMENT=simd
```

For `Factory_Create` specifically, the default time-based calibration (`-benchtime=1s`) picks a different iteration count on every run — and since that benchmark never frees what it allocates, its per-op cost actually depends on how many iterations were run. For comparable, reproducible numbers (e.g. across machines or commits), pin the iteration count explicitly and discard the first (cold-start) repeat:

```bash
go test -bench='^Benchmark_Factory_Create$' -benchmem -benchtime=50000x -count=5 ./bench/...
```
