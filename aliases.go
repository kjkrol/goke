package goke

import (
	"github.com/kjkrol/goke/v3/internal/bulk"
	"github.com/kjkrol/goke/v3/internal/comp"
	"github.com/kjkrol/goke/v3/internal/ent"
	"github.com/kjkrol/goke/v3/internal/orch"
	"github.com/kjkrol/goke/v3/internal/persist"
	"github.com/kjkrol/goke/v3/internal/reg"
	"github.com/kjkrol/goke/v3/iter"
)

type (
	// Cursor holds the per-chunk or per-entity state populated by Query.Next(),
	// Query.Seek(), and Factory.Next(). Pass query.Cursor or factory.Cursor
	// to Comp[T].Slice and Comp[T].At.
	Cursor = iter.Cursor

	// CompID is the unique integer identifier for a registered component type.
	CompID = comp.ID

	// Config holds initialization parameters for the ECS.
	Config = reg.Config

	// RunCtx provides methods to schedule systems sequentially or in parallel within a Plan.
	RunCtx = orch.RunCtx

	// Plan defines the execution order and concurrency of systems each tick.
	Plan = orch.Plan

	// Opt configures component access for a Query (Track / Include / Exclude).
	// It grants value access (read or write) within an entity's existing structure —
	// it never adds or removes components.
	Opt = comp.AccessOpt

	// PaceRule says how often a paced query goes over the blocks carrying a component (Every,
	// Never).
	PaceRule = comp.PaceRuleOpt

	// Factory bulk-spawns entities for a single archetype using a chunk-based iterator.
	// Call Create to set the count, then loop with Next; access entities via Entity and
	// components via col.Slice(&factory.Cursor).
	Factory = ent.Factory

	// Editor applies a fixed set of structural changes to a batch of entities
	// sharing the same source archetype. Create once via NewEditorBuilder;
	// call via cb.Migrate inside a system to defer bulk migration to Sync.
	Editor = ent.Editor

	// ValueEditor is Editor's value-carrying counterpart: it adds exactly
	// one component and lets the caller write a per-entity value for it,
	// computed at enqueue time and applied at Sync alongside the migration.
	// Create once via NewValueEditorBuilder; call via CmdBuf.AddCompValue.
	ValueEditor = ent.ValueEditor

	// EditOpt configures a structural change — Add or Remove a component —
	// used when building an Editor or ValueEditor. (Opt, by contrast, only
	// accesses components within an entity's existing structure.)
	EditOpt = comp.EditOpt

	// ChunkSnapshot is a point-in-time capture of a single table chunk.
	// Obtained from Query.ChunkSnapshot() during Query.All() iteration; passed
	// to cb.Migrate so the Editor can skip per-entity addr.Book lookups.
	ChunkSnapshot = bulk.ChunkSnapshot

	// Remover removes whole entities matched by a Query, in bulk, at Sync.
	// Construct once via SysInit.Remover; apply via MigrateBuf.Commit.
	Remover = ent.Remover

	// Runnable is an opaque handle returned by RegSys — pass it to
	// RunCtx.Run/RunParallel inside a Plan. It is not meant to be called
	// directly; Update is driven by the scheduler.
	Runnable = orch.Runnable

	// CompToken is a component-type token for Load, produced by LoadComp[T]().
	// Load matches tokens against the save file's component directory by name,
	// not by position — pass them to Load in any order.
	CompToken = reg.CompToken

	// CompProvider is implemented by systems or modules that register their
	// own components, exposing them for callers assembling an ECS.Load call
	// without needing to know a module's internal component types by name.
	// Optional — not part of the System interface, so a system with no
	// components of its own implements nothing extra. See [ProvidedComps].
	CompProvider = reg.CompProvider

	// FormatError is Load's refusal of a save of another format than this build's: the save's
	// Version and the Supported one. A save written before saves carried their components'
	// layouts is one.
	FormatError = persist.FormatError

	// LayoutError is Load's refusal of a save holding a component in another layout than its
	// type has now: the Component, the first Field that differs by its path, and what the save
	// (Saved) and the type (Now) hold there.
	LayoutError = persist.LayoutError
)
