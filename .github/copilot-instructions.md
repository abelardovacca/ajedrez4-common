<!-- SPECKIT START -->
## Implementation Plan: Programmatic Chess Library

**Active Feature**: `001-create-chess-library` (v1.0.0)  
**Spec Status**: Complete  
**Plan Status**: Phase 1 Design (research.md, data-model.md, contracts/, quickstart.md generated)

**Key Context**:
- Language: Go 1.23+ (Constitution requirement)
- Architecture: Clean Architecture (domain → application → adapters → infrastructure)
- API Pattern: Immutable state transitions (input + command → new state)
- Move Notation: UCI coordinate notation (e.g., `e2e4`, `e7e8q`)
- State Format: FEN for export/import (deterministic round-trip)
- Draw Model: Claim-based for threefold repetition and 50-move rule
- Concurrency: Thread-safe via immutable snapshots (no internal locks)
- Dependencies: None (pure domain library)

**Design Artifacts**:
- [specs/001-create-chess-library/plan.md](specs/001-create-chess-library/plan.md) - Implementation plan with technical context and project structure
- [specs/001-create-chess-library/research.md](specs/001-create-chess-library/research.md) - Phase 0 research (all clarifications resolved)
- [specs/001-create-chess-library/data-model.md](specs/001-create-chess-library/data-model.md) - Entity definitions and aggregates
- [specs/001-create-chess-library/contracts/game.md](specs/001-create-chess-library/contracts/game.md) - Public API contract
- [specs/001-create-chess-library/quickstart.md](specs/001-create-chess-library/quickstart.md) - Usage examples and patterns

**Next Step**: Run `/speckit.tasks` to generate phase 2 implementation tasks
<!-- SPECKIT END -->
