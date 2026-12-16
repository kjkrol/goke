# GOKe

<p align="center">
  <img src=".github/docs/img/logo.png" alt="GOKe Logo" width="300">
  <br>
  <a href="https://go.dev">
    <img src="https://img.shields.io/badge/Go-1.27.5+-00ADD8?style=flat-square&logo=go" alt="Go Version">
  </a>
  <a href="https://pkg.go.dev/github.com/kjkrol/goke/v3">
    <img src="https://img.shields.io/badge/GoDoc-Reference-007d9c?style=flat-square&logo=go" alt="GoDoc">
  </a>
  <a href="https://opensource.org/licenses/MIT">
    <img src="https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square" alt="License">
  </a>
  <a href="https://app.codecov.io/gh/kjkrol/goke">
    <img src="https://img.shields.io/codecov/c/github/kjkrol/goke?style=flat-square&logo=codecov" alt="Codecov Coverage">
  </a>
  <a href="https://github.com/kjkrol/goke/actions">
    <img src="https://github.com/kjkrol/goke/actions/workflows/go.yml/badge.svg" alt="Go Quality Check">
  </a>
  <a href="https://github.com/avelino/awesome-go">
    <img src="https://awesome.re/mentioned-badge-flat.svg" alt="Mentioned in Awesome Go">
  </a>
</p>

**GOKe** is a type-safe, archetype-based [Entity Component System](https://en.wikipedia.org/wiki/Entity_component_system) (ECS) for [Go](https://go.dev/). It uses a **Structure of Arrays (SoA)** storage model and Data-Oriented Design principles to enable cache-friendly iteration and efficient processing of large numbers of entities.

<p align="center">
    <a href="#features">Features</a>
    &nbsp;&bull;&nbsp;
    <a href="#installation">Installation</a> 
    &nbsp;&bull;&nbsp;
    <a href="BENCHMARKS.md">Benchmarks</a>
    &nbsp;&bull;&nbsp;
    <a href="#performance">Performance</a>
    &nbsp;&bull;&nbsp; 
    <a href="#example">Example</a>
    &nbsp;&bull;&nbsp; 
    <a href="#architecture">Architecture</a>
    &nbsp;&bull;&nbsp; 
    <a href="#roadmap">Roadmap</a>
    &nbsp;&bull;&nbsp; 
    <a href="#documentation">Documentation</a>
</p>

# Design Goals

GOKe is primarily an ECS for game development, but its archetype-based
SoA architecture also makes it well suited for simulations, AI agents,
real-time analytics, and other performance-critical workloads.

The project is built around a few core principles:

- Abstractions that reflect ideas, not implementation details
- Predictable performance with no hidden costs
- Cache-friendly data layouts
- Zero-allocation hot paths
- Inlining-friendly hot paths
- Type-safe APIs without reflection
- Native Go development without CGO dependencies

While native C and Rust ECS frameworks may achieve higher peak throughput,
GOKe is designed to maximize performance within the Go ecosystem. For many
projects, **avoiding CGO boundaries**, external dependencies, and cross-language
integration costs can outweigh the gains of a faster foreign implementation.

<a id="installation"></a>
# 📦 Installation

GOKe requires **Go 1.27.5** or newer.

```bash
go get github.com/kjkrol/goke/v3
```

Optionally, build with `GOEXPERIMENT=simd`: on amd64 with AVX2, an entity moved on its own then has
its components of 32 bytes and more copied a vector at a time, with the same results (see
[Performance](#performance)); `goke.SIMD()` reports whether it does. Without the flag, on another
architecture or on a CPU without AVX2, goke copies plainly. The SIMD build is to become the default
after Go 1.28, where `simd` needs no flag ([#64](https://github.com/kjkrol/goke/issues/64)).

```bash
GOEXPERIMENT=simd go build ./...
```

<a id="features"></a>

# ✨ Key Features

| Capability | How |
|:---|:---|
| **Zero-allocation hot paths** | Iterating and reading or writing components allocates nothing, so a running simulation gives the garbage collector no new work. Chunks are ordinary Go heap memory the GC knows about — not off-heap (see [Memory Model](#memory-model)) |
| **Predictable iteration speed** | Linear SoA memory access — cache-friendly, branch-free inner loops; sub-nanosecond per entity at scale |
| **Predictable iteration cost** | Per-entity overhead stays constant regardless of how much logic runs in the loop body |
| **O(1) component lookup** | Entity-to-storage is a direct array index, not a hash map — constant time at any world size |
| **Safe entity recycling** | 64-bit generational IDs detect stale references after deletion, preventing ABA bugs |
| **Cache-friendly storage** | Contiguous SoA chunks; growth appends new chunks, removal uses swap-and-pop — no fragmentation |
| **Batch entity creation** | `Factory` writes components directly into chunk-shaped batches — no per-entity allocation |
| **Type-safe component API** | Fully generic — reading and writing components involves no reflection, no interface boxing, no runtime type assertions. Reflection stays off that path: it describes a component type on first use, allocates storage and drives persistence |
| **Built-in scheduler** | Declarative `Plan` wires systems into an execution graph — a full ECS runtime, not just a component store |
| **Command Buffer** | Structural changes during iteration are queued and flushed at explicit `Sync()` points — enables safe `RunParallel` |
| **Read-only components** | `CompRO[T]`/`OptCompRO[T]` track a column a query only reads — values come out as copies (`SliceRO[T].At`, `Get`); `RunParallel` panics if one of its systems writes a component another reads or writes through its queries |
| **Bulk operations** | `Editor`/`ValueEditor`/`Remover`, staged via `Query.BeginMigrate`/`Add`/`Commit`, batch add/remove-component and remove-entity changes for entities matched by a `Query` — one block memory copy per contiguous run instead of a move per entity |
| **Query forks** | `Query.Fork` is another walk over what a query matches, with a cursor of its own over the same baked tables: queries walk and seek on several goroutines at once, as long as none writes a component another reads or writes |
| **Single-entity operations** | `CmdBuf.AddOne`/`RemoveOne`/`RemoveCompOne` edit or remove one entity reached without iterating a `Query` (an external event, a saved id) — the complement to bulk operations, not a substitute for them inside a `Query` loop |
| **World persistence** | Save the whole world's state to a file and restore it exactly: every registered component type, the archetypes entities are grouped into, and each entity's own identity. A save carries each component type's field layout: one whose layout differs from the type's now is refused by the component's and the field's name (`LayoutError`), never loaded wrong, and a save of another format is refused too (`FormatError`) |
| **Module composition** | Package a coherent set of components and systems as one self-contained `Module` — a game wires it up without knowing its internals, and can plug it into its own one-time `Setup` (world seeding) or per-tick `Plan` (simulation) |

> 💡 **See the Performance & Scalability section below for benchmark results validated from 2¹⁰ to 2²⁰ entities.**

<a id="performance"></a>
# ⏱️ Performance & Scalability
GOKe is designed for predictable performance at scale. By utilizing a **Centralized Record System** (dense array lookup) instead of traditional hash maps, structural operations and query execution remain effectively independent of the total entity count ($N$).

## 📊 Cross-framework comparison
Benchmarks against other Go ECS libraries (Ark, Donburi, Ento, etc.) are maintained in a dedicated projects:
- **[go-ecs-benchmarks](https://github.com/mlange-42/go-ecs-benchmarks)** by [@mlange-42](https://github.com/mlange-42).
- **[kjkrol/go-ecs-benchmarks](https://github.com/kjkrol/go-ecs-benchmarks)** by [@kjkrol](https://github.com/kjkrol) (should contains latest GOKe results)
  </br>
⚠️ Before drawing conclusions, verify which GOKe version (tag) is used in the comparison, as published results may lag behind the latest release.

## Scalability Validation
Benchmarked at a population of **1,024** entities (**100,000** for `Remove Entity`) on an **Intel i5-8265U** (see [BENCHMARKS.md](./BENCHMARKS.md#environment)). Structural operations (`Editor`/`ValueEditor`/`Remover`) stay in the tens-of-ns/entity range regardless of how many components an edit touches; query paths (`Query.All`/`Pick`/`Seek`/`SeekH`) report zero allocations across every component count tested.

| Category | Operation | Observed Cost | Allocs | Technical Mechanism |
| :--- | :--- | :--- | :--- | :--- |
| **Throughput** | **Iteration (Query.All)** | **0.39 - 4.12 ns/ent** | **0** | Linear SoA (0-10 components) |
| **Throughput** | **Iteration, read-only columns (CompRO)** | **1.59 ns/ent** (vs 1.48 via Comp) | **0** | Values copied out of the column (1 written + 2 read) |
| **Subset Query** | **Pick (per-entity)** | **5.3 - 17.1 ns/ent** | **0** | Per-entity record lookup + pointer math |
| **Direct Access** | **Seek (single entity)** | **3.8 - 17.7 ns/ent** | **0** | Index lookup, independent of include/exclude mask |
| **Direct Access** | **SeekH (homogeneous, cached archetype)** | **2.5 - 14.6 ns/ent** | **0** | Inlined; finds live entities of the last Seek's archetype |
| **Structural** | **Batch Create** | **8.0 - 18.8 ns/ent** | 0-1 | Factory-based chunk writes |
| **Structural** | **Add Component** | **5.3 - 27.9 ns/ent** | 0 (grows past N=8) | Archetype migration (1 → 1+N components) |
| **Structural** | **Add Tag** | **5.3 - 5.5 ns/ent** | **0** | Archetype migration (zero-size component) |
| **Structural** | **Remove Component** | **21.1 - 30.1 ns/ent** | 0 (grows at N=1) | Archetype migration (10 → 10-N components) |
| **Structural** | **Add Component + Value (ValueEditor)** | **5.3 - 37.5 ns/ent** | **0** | Archetype migration + per-entity value write |
| **Structural** | **Bulk Remove (Remover)** | **20.1 - 70.0 ns/ent** | **0** | `CmdBuf`-batched migration, one `Sync` per chunk |
| **Structural** | **Remove Entity** | **99.8 ns/op** (population 100,000) | **0** | Swap-and-pop + index recycling |

Built with `GOEXPERIMENT=simd` on a CPU with AVX2, removing or migrating scattered entities of 256 B
to 2 KB takes 2–9% less; small components and entities in contiguous runs measure alike
in both builds ([numbers](./BENCHMARKS.md#wide-entities-and-the-simd-build)).

> **Deep Dive**: For the full per-component-count breakdown, methodology, and reproduction instructions, see [**BENCHMARKS.md**](./BENCHMARKS.md).

### Reproducing Results

Run the benchmark suite on your own hardware:

```bash
make bench
make bench-simd   # the same, built with GOEXPERIMENT=simd
make test-simd    # every test, built with GOEXPERIMENT=simd
```

# Real-World Example

The following demo showcases a simple collision simulation built with GOKe and Ebitengine, via
the [**gram**](https://github.com/kjkrol/gram) companion repository (formerly gokebiten).

It simulates thousands of moving AABBs while maintaining a fixed 120 TPS update loop using archetype-based storage, cache-friendly iteration, and parallel systems.

<table>
  <thead>
    <tr>
      <th style="text-align: left; vertical-align: top; width: 400px;">
        <video src="https://github.com/user-attachments/assets/2b921500-eb3e-49bf-98ee-ac741746e64d" width="400" autoplay loop muted playsinline></video>
        <br>
          <sub><strong>Stats:</strong> 2306 colliding AABBs | 120 TPS | 50 collisions/tick</sub>
      </th>
      <th style="text-align: left; vertical-align: top; width: 400px;">
        <video src="https://github.com/user-attachments/assets/50695c5a-4f77-4352-87da-1fa13168415b" width="400" autoplay loop muted playsinline></video>
        <br>
        <sub><strong>Stats:</strong> 524 colliding AABBs | 120 TPS | 15 collisions/tick</sub>
      </th>
    </tr>
  </thead>
</table>

> Source code: [gram/examples/collision-demo](https://github.com/kjkrol/gram/tree/main/examples/collision-demo)

<a id="example"></a>
# Example
> **New to ECS?** Check out the [**Getting Started with GOKe**](https://github.com/kjkrol/goke/wiki/Getting-Started-with-GOKe) guide for a step-by-step deep dive into building your first simulation.

```go
package main

import (
	"fmt"
	"time"

	"github.com/kjkrol/goke/v3"
	"github.com/kjkrol/uid"
)

type Pos struct{ X, Y float32 }
type Vel struct{ X, Y float32 }
type Acc struct{ X, Y float32 }

func main() {
	// Initialize the ECS world.
	ecs := goke.New()

	// Comp[T] gives typed read/write access to a component: pass &comp
	// directly, no wrapping. One may serve a factory, an editor and queries
	// as long as it stands at the same position in each; at another one,
	// building panics, so declare a second Comp[T].
	var pos goke.Comp[Pos]
	var vel goke.Comp[Vel]
	var acc goke.Comp[Acc]
	var entityID uid.UID64

	// Query/Editor/Factory can only be constructed inside a System's Init —
	// ecs.Setup runs one-off systems for world seeding, exactly once.
	ecs.Setup(goke.SystemFn{
		OnInit: func(si *goke.SysInit) {
			factory := si.NewFactory(&pos, &vel, &acc)
			cursor := &factory.Cursor

			factory.Create(1)
			factory.Next()
			entityID = factory.IDs[0]
			pos.Slice(cursor)[0] = Pos{X: 0, Y: 0}
			vel.Slice(cursor)[0] = Vel{X: 1, Y: 1}
			acc.Slice(cursor)[0] = Acc{X: 0.1, Y: 0.1}
		},
	})

	// Register the movement system: builds its own Query in Init, iterates in Update.
	var query *goke.Query
	movementSystem := ecs.RegSys(goke.SystemFn{
		OnInit: func(si *goke.SysInit) {
			query = si.NewQueryBuilder(&pos, &vel, &acc).Build()
		},
		OnUpdate: func(_ *goke.CmdBuf, _ time.Duration) {
			// SoA layout: Query.All advances chunk by chunk — the inner loop
			// iterates over contiguous memory for cache-friendly access.
			cursor := query.Cursor()
			query.All()
			for query.Next() {
				posSlice := pos.Slice(cursor)
				velSlice := vel.Slice(cursor)
				accSlice := acc.Slice(cursor)
				for i := range cursor.IDs {
					velSlice[i].X += accSlice[i].X
					velSlice[i].Y += accSlice[i].Y
					posSlice[i].X += velSlice[i].X
					posSlice[i].Y += velSlice[i].Y
				}
			}
		},
	})

	// Register the report system: reads and prints, same pattern as
	// movementSystem — reads flow through systems too, not raw lookups
	// pulled out of the ECS.
	// CompRO[T] is Comp[T] for a component the system only reads: Get hands
	// out a copy, and RunParallel counts it as read, not written.
	var posRead goke.CompRO[Pos]
	var reportQuery *goke.Query
	reportSystem := ecs.RegSys(goke.SystemFn{
		OnInit: func(si *goke.SysInit) {
			reportQuery = si.NewQueryBuilder(&posRead).Build()
		},
		OnUpdate: func(_ *goke.CmdBuf, _ time.Duration) {
			if reportQuery.Seek(entityID) {
				p := posRead.Get(reportQuery.Cursor())
				fmt.Printf("Final Position: {X: %.2f, Y: %.2f}\n", p.X, p.Y)
			}
		},
	})

	// Configure the execution plan and synchronization points.
	ecs.SetPlan(func(ctx goke.RunCtx, d time.Duration) {
		ctx.Run(movementSystem, d)
		ctx.Sync()
		ctx.Run(reportSystem, d)
	})

	// Execute a single simulation step (120 TPS).
	ecs.Tick(time.Second / 120)
}
```

Check the [**examples/**](./examples) directory for complete, ready-to-run projects.

<a id="architecture"></a>
# Architecture

GOKe is an archetype-based ECS built around data-oriented design principles. The internal packages each own a single, well-defined responsibility:

| Package | Responsibility |
|:---|:---|
| [`github.com/kjkrol/uid`](https://pkg.go.dev/github.com/kjkrol/uid) | 64-bit generational entity identifiers — safe index recycling, ABA prevention |
| [`iter`](iter/doc.go) | Lowest-level column-access primitives — `Cursor` (current iteration position) and `ArrayRef[T]` (typed pointer arithmetic into a Cursor, zero-allocation `Slice`/`At`); the public `Comp[T]` wraps this |
| [`internal/comp`](internal/comp/doc.go) | Shared component primitives used across all internal packages — type registration, metadata, and blueprint definitions |
| [`internal/chunk`](internal/chunk/doc.go) | Cache-aligned chunked memory layout — L1-cache-sized fixed slabs, field offset calculation, slot tracking within a growing slab collection; keeps one spare slab on shrink so repeated grow/shrink cycles stay allocation-free |
| [`internal/colstore`](internal/colstore/doc.go) | Column-oriented storage for a single archetype — manages component columns over `chunk.Pack` chunks, resolves component IDs to memory locations in O(1) |
| [`internal/arch`](internal/arch/doc.go) | Archetype identity, archetype graph, and SoA table storage — creates archetypes on demand and caches structural transitions as graph edges |
| [`internal/addr`](internal/addr/doc.go) | Entity address book — manages entity ID lifecycle (uid pool) and maps each ID to its current storage address (`Entry`) via a flat index in O(1); generation check guards against stale references |
| [`internal/bulk`](internal/bulk/doc.go) | Bulk-operation contract — `ChunkSnapshot` (point-in-time chunk address, guarded by the source table's structural version) and the `Migrator`/`ValueMigrator` interfaces; the shared vocabulary of chunk-level batch commands |
| [`internal/ent`](internal/ent/doc.go) | Entity lifecycle — delegates ID allocation and address tracking to `addr.Book`, manages batch entity creation via `Factory`, and bulk archetype migration via `Editor` (add/remove component spec), `Remover` (bulk unlink), and `ValueEditor` (add one component and write a caller-supplied per-entity value into it) |
| [`internal/query`](internal/query/doc.go) | Query layer: `Matcher` bakes the archetypes a query matches into precomputed per-column offsets and a `Walker` walks them with a cursor of its own: zero-allocation bulk iteration (`All`), per-entity subset iteration (`Pick`), and O(1) single-entity access (`Seek`); `Query.Fork` is another Walker over the same Matcher |
| [`internal/persist`](internal/persist/doc.go) | World snapshot encoding — `Save`/`Load` a gzip-wrapped file format covering component definitions with each type's field layout, archetype layout, entity data, and the entity ID pool state; `Load` refuses a component whose layout differs from its type's |
| [`internal/orch`](internal/orch/doc.go) | Plan-based task orchestrator: sequential/parallel execution — `RunParallel` refusing systems whose component access conflicts — and deferred mutations via command buffers |
| [`internal/reg`](internal/reg/doc.go) | Top-level world registry — wires together all subsystems and exposes the unified API for entity and component management |
| [`goke`](doc.go) (public) | The package you import. `ECS` wires `reg.Registry` + `orch.Scheduler`; `Comp[T]` gives typed access to a component, `CompRO[T]` read-only access. Construction is gated through systems: `SysInit` (available in a `System`'s `Init`, or via `ecs.Setup` for one-off world seeding) is the only way to get a `Query` or `Factory`; `Editor`/`ValueEditor` are then built from that `Query`. `System`/`SystemFn`/`CmdBuf` round out the scheduling API |

<a id="roadmap"></a>
# 🗺️ Roadmap
Current development focus and planned improvements:

* **Entity Relations via Tags:** Extend the Tag system to model relationships between entities (parent-child, links, ownership, ...) — adding relational semantics on top of the existing archetype-mask machinery, without sacrificing the zero-allocation hot loop.

> **Live Feature Tracker**
> We manage our long-term goals through GitHub Issues. View all planned core engine expansions and functional capabilities here:
> [**Explore all Pending Features ↗**](https://github.com/kjkrol/goke/issues?q=state%3Aopen%20label%3Afeature)

<a id="memory-model"></a>
# Memory Model

"Zero-allocation" describes what the hot paths do, not where the memory lives.

* **Chunks are ordinary Go heap memory.** No off-heap allocation, no `mmap`, no CGO. Memory is allocated when a chunk is created, not while iterating.
* **The GC sees every pointer stored in a chunk.** An archetype whose components are all pointer-free is allocated as a plain byte block, which the GC never scans. An archetype with a component that holds a pointer (a `string`, a `time.Time`) is allocated through a Go type generated for its layout, so the GC has its exact pointer bitmap. When an entity moves or goes, such components are copied and cleared through the GC's write barriers.
* **Component access stays inside one allocation.** A component's address is `unsafe.Add` from the chunk's base, with no `uintptr` round trip. The test suite runs with `-race`, which enables `checkptr`.
* **Component types are checked on first use.** A component may be built, recursively, from bools, numeric types, strings, structs with exported fields and fixed-size arrays. Pointers, `uintptr`, slices, maps, interfaces, channels, funcs and unexported fields panic with the offending field's path. A type implementing both `encoding.BinaryMarshaler` and `encoding.BinaryUnmarshaler` is accepted as opaque, whatever it holds — the rule exists so that every component can be saved.
* **A pointer-backed field costs a jump.** A string's bytes live outside the chunk, so reading them leaves the contiguous column. GOKe logs this once per component type; keep such fields out of components iterated in hot loops.

# When NOT to Use GOKe
GOKe is optimized for large-scale, data-oriented workloads. It may not be the best fit for every project.

* **Small Data Sets** — For a few hundred objects, plain Go structs and slices are often simpler and sufficiently fast.
* **Deep Hierarchies** — ECS excels at flat data layouts. Tree-oriented domains such as UI systems or DOM-like structures may be better served by traditional object graphs.
* **High Structural Churn** — Archetype migration is efficient, but workloads that continuously add and remove components from large numbers of entities every frame may reduce the benefits of archetype-based storage.
* **Behavior-Centric Designs** — If your application is primarily organized around objects and methods rather than data transformations, an ECS may introduce unnecessary complexity.

# Limitations

* **Maximum component types: 512 by default.** The archetype system uses a fixed-size bitmask (`[8]uint64`) for fast component membership checks, and a component ID is 16 bits. Projects requiring more component types can increase this limit by modifying `MaskSize` in `internal/comp` (e.g. `MaskSize = 16` gives 1,024 component types) and recompiling GOKe — `MaxComponents` is derived automatically as `64 * MaskSize`. This is a compile-time configuration, not a runtime setting. A wider mask leaves iteration, Seek and migrations as they are; announcing a new archetype to the queries grows with it (see [BENCHMARKS.md](./BENCHMARKS.md#many-queries-benchmany_queries_testgo-internalquerycatalog_bench_testgo)).
* **Maximum archetypes: 4,095.** Every distinct combination of components and tags entities carry is an archetype; a world holds at most 4,095 (`arch.MaxID` 4096 in `internal/arch`, ID 0 unused), fixed at compile time. Asking for one more panics with the limit and the combination asked for.

* **`RunParallel` sees only what queries do.** A system's access is what the queries built in its `Init` track; a query another system walks still counts to the one that built it, and state outside queries (shared Go values, a `Factory` used in `Update`) is not checked.

# License
GOKe is licensed under the MIT License. See the LICENSE [file](./LICENSE) for more details.

<a id="documentation"></a>
# 📖 Documentation
* **API Reference**: Detailed documentation and examples are available on [**pkg.go.dev**](https://pkg.go.dev/github.com/kjkrol/goke/v3).
* **Wiki & Guides**: For a step-by-step deep dive into building your first simulation, check the [**Getting Started with GOKe**](https://github.com/kjkrol/goke/wiki/Getting-Started-with-GOKe) guide.
* **Internal Mechanics**: For a technical breakdown of the engine's core, check the `doc.go` files within the `internal` packages.
