// Package goke provides a high-performance Entity Component System (ECS) engine
// designed for data-oriented programming and mechanical sympathy.
//
// # Core Philosophy
//
// The engine is built on an Archetype-based storage model using Structure of Arrays (SoA).
// By storing components of the same type in contiguous memory columns, the engine
// ensures that entities live "densely" in memory. This layout allows the CPU to
// leverage hardware prefetching and linear cache access, drastically reducing
// cache misses compared to traditional Object-Oriented patterns.
//
// # Key Concepts
//
//  1. Entities & Generation-based Recycling:
//     Entities are 64-bit identifiers consisting of an Index (32-bit) and a
//     Generation (32-bit). When an entity is removed, its index returns to a pool
//     and its generation is incremented. This ensures that stale references to
//     deleted entities (ABA problem) are easily detected, while allowing the
//     internal storage to reuse memory slots for dense packing and high cache hit rates.
//
//  2. Components as Data Columns:
//     Components are user-defined structs registered within the Registry.
//     The engine treats them as contiguous blocks of memory. By registering a
//     component type, the engine gains metadata (Size and reflect.Type) used to
//     build Archetype Columns. This registry-based approach enables zero-allocation
//     component access and ensures that data of the same type is perfectly aligned
//     for SIMD-like processing speeds.
//
//  3. Systems & Execution Plans:
//     Logic is decoupled into Systems (System interface) — [SystemFn] is a
//     lightweight System, set as a composite literal instead of a named type.
//     Query, Editor, ValueEditor, and Factory can only be constructed inside
//     a System's Init (via [SysInit]) or a one-time [ECS.Setup] — never
//     directly on ECS — so every read and structural change flows through a
//     system. The order and concurrency of execution are defined via a Plan.
//
//  4. Thread Safety & Parallelism:
//     The engine allows for synchronous or parallel system execution. RunParallel
//     panics if one of its systems writes a component another reads or writes
//     through the queries they built in Init: a [Comp], [OptComp], [Column] or
//     [OptColumn] counts as written, a [CompRO], [OptCompRO] or a column of
//     [NewColumnRO] or [NewOptColumnRO] as read, and Include/Exclude filters as
//     neither. Values queued on a CmdBuf land
//     at Sync, after the systems run, so they count as neither too. What the check
//     cannot see — state outside queries, a Factory used in Update — stays the
//     developer's to keep apart.
//
//  5. Deferred Commands:
//     To maintain state consistency during system updates, modifications to the
//     world (like adding components or removing entities) are buffered via
//     the CmdBuf and applied during explicit synchronization points (Sync).
//     Structural changes can also be applied in bulk: an [Editor] (built via
//     [Query.NewEditorBuilder]) migrates whole chunks captured during
//     Query.All iteration — [Query.ChunkSnapshot] plus CmdBuf.Migrate
//     queue the batch, and Sync executes it with block column copies and
//     deferred compaction instead of per-entity moves.
//
//  6. Type-Safe Queries & Cache-Optimized Iteration:
//     Data retrieval is handled through [Query] obtained via [SysInit.NewQueryBuilder].
//     Component columns are declared with [Comp][T] and accessed via
//     [Comp.Slice] (bulk) or [Comp.At] (per-entity). Bulk iteration via
//     Query.All yields SoA chunks (Go slices over native memory), while
//     subset queries via Query.Pick or single-entity access via Query.Seek
//     yield per-entity component pointers resolved via the entity-to-storage
//     index. All access is zero-allocation and reflection-free.
//
//  7. Paced Queries:
//     A query built [QueryBuilder.With] a [PacedBy] goes over the blocks carrying
//     a ruled component as its rules say: [Every] n-th run over a step n times as
//     long, [Never]. Query.Paced walks the blocks whose turn it is, [Query.Dt]
//     their step; Query.All still walks every one, [Query.Due] telling which
//     have their turn. The period of a block is worked out once, as its
//     archetype is matched.
//
// # Hardware Constraints & Limits
//
// To maintain extreme performance, the engine operates with certain fixed limits:
//
//   - Component Types: The engine supports up to 512 unique component types per registry.
//     This is determined by the Mask (8x64-bit fields), ensuring that
//     archetype matching remains a fast, constant-time bitwise operation; a
//     component ID is 16 bits.
//
//   - Memory Pre-allocation: Archetypes and internal structures are initialized
//     with predefined capacities (configurable via ECSOption). This reduces
//     early memory fragmentation and minimizes GC pressure during the initial
//     entity burst.
//
//   - Entity Indexing: Entities are 64-bit identifiers, allowing for a virtually
//     unlimited number of entities, constrained only by the available system RAM.
//
//   - Number of Queries: A world builds as many queries as it needs. Their matchers
//     live in blocks (64 by default, [WithMatcherCap]); a full block is followed by a
//     new one and no matcher ever moves, so a [Query] keeps its matcher for good. A
//     matcher is a few hundred bytes; every new archetype is announced to each of them.
//
//   - Query Complexity: A single [Query] can track any number of component columns
//     declared via [Comp][T]. Additional types can be used as filter-only
//     constraints via Include/Exclude opts without occupying tracked columns,
//     or as optionally-tracked columns declared via [OptComp][T] and the
//     Optional builder method — readable when present, never required to match.
//
// # SIMD
//
// Built with GOEXPERIMENT=simd on amd64 and run on a CPU with AVX2, an entity moved on its own —
// a hole filled among scattered ones — has its components of 32 bytes and more copied a vector at
// a time. The results are the same; [SIMD] reports whether it does.
//
// # Internal Package Dependencies
//
// The internal packages form a strict acyclic dependency graph. Each layer
// may only import packages from layers below it:
//
//	Layer 0   iter      — column-access primitives: Cursor, ArrayRef[T], OptArrayRef[T]
//	Layer 1   comp      — shared primitives: ID, Def, Mask, AccessSpec, DefIndex  (→ iter)
//	Layer 2   chunk     — cache-aligned chunked memory layout      (→ comp)
//	Layer 3   colstore  — column-oriented storage                  (→ comp, chunk, iter)
//	Layer 4   arch      — archetype ID, Mask, graph                (→ comp, colstore)
//	Layer 5   addr      — entity address book: Entry, Index, Book  (→ arch, colstore)
//	          bulk      — bulk-operation contract: ChunkSnapshot, Migrator  (→ arch, colstore)
//	Layer 6   ent       — entity lifecycle & bulk migration: Manager, Factory,
//	                      Editor, Remover, ValueEditor  (→ addr, arch, bulk, colstore, comp, iter)
//	          persist   — world snapshot encoding: Save, Load             (→ addr, arch, colstore, comp, iter)
//	Layer 7   query     — query layer, matcher baking              (→ addr, arch, bulk, colstore, comp, iter)
//	Layer 8   orch      — scheduler, plans, command buffers        (→ bulk, comp)
//	          reg       — top-level Registry                       (→ bulk, ent, arch, comp, query, persist)
//
// Expressed as a directed graph (arrow = "is imported by"; addr and bulk
// both feed ent and query, converging at the ├ marks below rather than
// being drawn twice):
//
//	iter ──► comp ──► chunk ──► colstore ──► arch ──┬─► addr ─┐
//	                                                │         ├─► persist ───┐
//	                                                │         └──┐           │
//	                                                │            ├─► ent ────┤
//	                                                │            ├─► query ──┼─► reg
//	                                                │         ┌──┘           │
//	                                                └─► bulk ─┼──────────────┘
//	                                                          └─► orch
//
// [github.com/kjkrol/uid] is an external module used across the stack for
// 64-bit generational entity identifiers.
//
// orch and reg are fully independent of each other. The top-level goke
// package is the only place that wires them together, passing a pointer to
// the embedded reg.Registry to orch.NewScheduler as an orch.Mutator.
package goke
